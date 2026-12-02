package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/benchristian88/atlas-dns/internal/adguard"
	controllerapi "github.com/benchristian88/atlas-dns/internal/api"
	"github.com/benchristian88/atlas-dns/internal/auth"
	"github.com/benchristian88/atlas-dns/internal/configuration"
	"github.com/benchristian88/atlas-dns/internal/controlplane"
	"github.com/benchristian88/atlas-dns/internal/domain"
	"github.com/benchristian88/atlas-dns/internal/inventory"
)

func TestRelease112WildcardListenerOperatorWorkflow(t *testing.T) {
	store := integrationStore(t)
	ctx := context.Background()
	cipher, err := auth.NewCredentialCipher(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.NewTokenManager(bytes.Repeat([]byte{8}, 32))
	if err != nil {
		t.Fatal(err)
	}
	authService, err := auth.NewService(store, tokens, time.Hour, cipher)
	if err != nil {
		t.Fatal(err)
	}
	probe := adguard.NewProbe(2 * time.Second)
	adapter := adguard.NewConfigurationReader(probe)
	management := domain.NewManagementService(store, cipher, probe)
	inventoryService := inventory.NewService(store, cipher, adapter)
	service := controlplane.NewService(store, inventoryService)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	controller := httptest.NewServer(controllerapi.NewServer(authService, management, inventoryService, store, store,
		logger, false, "http://controller.example.test", time.Minute, t.TempDir(), service).Handler())
	t.Cleanup(controller.Close)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	setup := doJSON(t, client, http.MethodPost, controller.URL+"/api/v1/setup",
		`{"email":"wildcard-admin@example.test","displayName":"Administrator","password":"correct horse battery staple"}`, "")
	if setup.StatusCode != http.StatusCreated {
		t.Fatalf("setup status = %d, body = %s", setup.StatusCode, readBody(t, setup))
	}
	_ = readBody(t, setup)
	csrf := cookieValue(jar.Cookies(setup.Request.URL), "atlas_dns_csrf")
	request := func(method, path, body string, status int, result any) {
		t.Helper()
		response := doJSON(t, client, method, controller.URL+"/api/v1"+path, body, csrf)
		if response.StatusCode != status {
			t.Fatalf("%s %s status = %d, want %d; body = %s", method, path, response.StatusCode, status, readBody(t, response))
		}
		if result == nil {
			_ = readBody(t, response)
			return
		}
		decodeBody(t, response, result)
	}

	const port = 5353
	dynamic := &adGuardState{statusJSON: wildcardTestStatus(port, "192.0.2.10", "2001:0db8:0:0::10")}
	static := &adGuardState{statusJSON: wildcardTestStatus(53, "192.0.2.11")}
	for _, state := range []*adGuardState{dynamic, static} {
		state.upstreamDNS = []string{"192.0.2.53"}
		state.userRules = []string{"||example.test^"}
	}
	var mutations atomic.Int32
	var portAtReadBack atomic.Int32
	dynamicNode := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			mutations.Add(1)
		}
		dynamic.handler(w, r)
		if r.URL.Path == "/control/dns_config" {
			if replacementPort := portAtReadBack.Swap(0); replacementPort != 0 {
				dynamic.mu.Lock()
				dynamic.statusJSON = wildcardTestStatus(int(replacementPort), "192.0.2.30", "fe80::30%eth0")
				dynamic.mu.Unlock()
			}
		}
	}))
	t.Cleanup(dynamicNode.Close)
	staticNode := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			mutations.Add(1)
		}
		static.handler(w, r)
	}))
	t.Cleanup(staticNode.Close)
	setStatus := func(port int, hosts ...string) {
		dynamic.mu.Lock()
		defer dynamic.mu.Unlock()
		dynamic.statusJSON = wildcardTestStatus(port, hosts...)
	}

	var cluster domain.Cluster
	request(http.MethodPost, "/clusters", `{"name":"Wildcard listeners","reconciliationPolicy":"enforce"}`, http.StatusCreated, &cluster)
	clusterPath := "/clusters/" + cluster.ID
	draftPath := clusterPath + "/configuration-draft"
	revisionsPath := clusterPath + "/configuration-revisions"
	var initial inventory.Snapshot
	var draft inventory.Draft
	nodes := make([]domain.Node, 0, 2)
	for _, nodeServer := range []*httptest.Server{dynamicNode, staticNode} {
		var node domain.Node
		body := fmt.Sprintf(`{"name":"Node %d","baseUrl":%q,"certificatePolicy":"insecure_http","enabled":true,"credentials":{"username":"admin","password":"secret"}}`, len(nodes)+1, nodeServer.URL)
		request(http.MethodPost, clusterPath+"/nodes", body, http.StatusCreated, &node)
		nodes = append(nodes, node)
		var snapshot inventory.Snapshot
		request(http.MethodPost, "/nodes/"+node.ID+"/observations", `{}`, http.StatusCreated, &snapshot)
		request(http.MethodPost, draftPath+"/import", fmt.Sprintf(`{"snapshotId":%q,"expectedVersion":%d,"confirmed":true}`, snapshot.ID, draft.Version), http.StatusOK, &draft)
		if nodeServer == dynamicNode {
			initial = snapshot
		}
	}
	publish := func(version int) controlplane.Revision {
		var revision controlplane.Revision
		request(http.MethodPost, revisionsPath, fmt.Sprintf(`{"expectedVersion":%d,"summary":"Update listener intent"}`, version), http.StatusCreated, &revision)
		return revision
	}
	explicit := publish(draft.Version)
	nodeID := nodes[0].ID
	if listener := explicit.Document.NodeOverrides[nodeID]; listener.DNSPort != port ||
		!slices.Equal(listener.BindHosts, []string{"192.0.2.10", "2001:db8::10"}) {
		t.Fatalf("imported listener = %+v", listener)
	}

	setStatus(port, "192.0.2.20", "2001:db8::20")
	var changed inventory.Snapshot
	request(http.MethodPost, "/nodes/"+nodeID+"/observations", `{}`, http.StatusCreated, &changed)
	validate := func(want bool) {
		t.Helper()
		var preview controlplane.Preview
		request(http.MethodPost, draftPath+"/validate", `{}`, http.StatusOK, &preview)
		if preview.Valid != want {
			t.Fatalf("validation = %+v, want valid=%t", preview, want)
		}
	}
	validate(false)

	var current struct{ Draft inventory.Draft }
	request(http.MethodGet, clusterPath+"/configuration-inventory", "", http.StatusOK, &current)
	override := current.Draft.Document.NodeOverrides[nodeID]
	override.BindHosts = []string{"::"}
	current.Draft.Document.NodeOverrides[nodeID] = override
	body, err := json.Marshal(struct {
		ExpectedVersion int                           `json:"expectedVersion"`
		Document        configuration.DesiredDocument `json:"document"`
	}{current.Draft.Version, current.Draft.Document})
	if err != nil {
		t.Fatal(err)
	}
	var updated struct {
		Draft  inventory.Draft
		Issues []configuration.ValidationIssue
	}
	request(http.MethodPut, draftPath, string(body), http.StatusOK, &updated)
	if len(updated.Issues) != 0 || updated.Draft.Version <= current.Draft.Version {
		t.Fatalf("draft update = %+v", updated)
	}
	request(http.MethodPut, draftPath, string(body), http.StatusConflict, nil)
	validate(true)
	wildcard := publish(updated.Draft.Version)
	assertBindHostDifference := func(path string) {
		t.Helper()
		var comparison struct {
			Equal       bool
			Differences []configuration.Difference
		}
		request(http.MethodGet, path, "", http.StatusOK, &comparison)
		if comparison.Equal || len(comparison.Differences) != 1 || comparison.Differences[0].Field != "Bind hosts" {
			t.Fatalf("expected only an exact bind-host difference from %s, got %+v", path, comparison)
		}
	}
	assertBindHostDifference("/configuration-revision-comparisons?leftRevisionId=" + explicit.ID + "&rightRevisionId=" + wildcard.ID)
	assertBindHostDifference("/configuration-comparisons?leftSnapshotId=" + initial.ID + "&rightSnapshotId=" + changed.ID)

	queueManual := func() controlplane.Deployment {
		var deployment controlplane.Deployment
		request(http.MethodPost, revisionsPath+"/"+wildcard.ID+"/deployments", `{}`, http.StatusAccepted, &deployment)
		return deployment
	}
	executor := controlplane.NewExecutor(store, cipher, adapter, inventoryService)
	runDeployment := func() {
		t.Helper()
		if worked, err := executor.RunOnce(ctx); !worked || err != nil {
			t.Fatalf("deployment worked = %t, error = %v", worked, err)
		}
	}
	failed := queueManual()
	setStatus(5354, "192.0.2.20")
	runDeployment()
	failed, err = service.Deployment(ctx, failed.ID)
	if err != nil || failed.Status != "failed" || failed.ErrorCode != "LISTENER_MUTATION_UNSUPPORTED" || mutations.Load() != 0 {
		t.Fatalf("port mismatch preflight = %+v, mutations = %d, error = %v", failed, mutations.Load(), err)
	}
	for _, node := range failed.Nodes {
		if node.Status != "skipped" || node.AttemptCount != 0 {
			t.Fatalf("preflight did not skip node %s: %+v", node.NodeID, node)
		}
	}
	setStatus(port, "192.0.2.20", "2001:db8::20")
	request(http.MethodPost, "/nodes/"+nodeID+"/observations", `{}`, http.StatusCreated, nil)
	manual := queueManual()
	portAtReadBack.Store(port)
	runDeployment()
	completed := assertDeploymentSucceeded(t, service, manual.ID, len(nodes))
	for _, node := range completed.Nodes {
		if node.NodeID != nodeID {
			continue
		}
		verified, err := store.SnapshotByID(ctx, *node.VerificationSnapshotID)
		if err != nil || verified.Document == nil || verified.Document.NodeSpecific.DNSPort != port ||
			!slices.Equal(verified.Document.NodeSpecific.BindHosts, []string{"192.0.2.30", "fe80::30%eth0"}) {
			t.Fatalf("read-back snapshot = %+v, error = %v", verified, err)
		}
	}

	failedReadBack := queueManual()
	portAtReadBack.Store(5354)
	runDeployment()
	failedReadBack, err = service.Deployment(ctx, failedReadBack.ID)
	if err != nil || (failedReadBack.Status != "failed" && failedReadBack.Status != "partially_succeeded") ||
		failedReadBack.ErrorCode != string(domain.ErrorVerification) {
		t.Fatalf("port mismatch read-back = %+v, error = %v", failedReadBack, err)
	}
	for _, node := range failedReadBack.Nodes {
		if node.NodeID == nodeID && (node.Status != "failed" || node.VerificationSnapshotID != nil) {
			t.Fatalf("port mismatch read-back task = %+v", node)
		}
	}

	reconciler := controlplane.NewReconciler(store, service, inventoryService, logger)
	reconcile := func(status string) []controlplane.DriftEvent {
		t.Helper()
		if err := reconciler.RunOnce(ctx); err != nil {
			t.Fatal(err)
		}
		drift, err := service.ListDrift(ctx, cluster.ID)
		if err != nil || (status == "" && len(drift) != 0) || (status != "" && (len(drift) != 1 || drift[0].Status != status)) {
			t.Fatalf("drift = %+v, want status %q, error = %v", drift, status, err)
		}
		return drift
	}
	setStatus(port, "2001:db8::40")
	reconcile("")
	dynamic.mu.Lock()
	dynamic.upstreamDNS = []string{"192.0.2.54"}
	dynamic.mu.Unlock()
	drift := reconcile("open")[0]
	if drift.NodeID != nodeID || drift.RelatedDeploymentID == nil || len(drift.Differences) != 1 ||
		drift.Differences[0].Scope != configuration.SharedManaged || drift.Differences[0].Field != "Upstream DNS" {
		t.Fatalf("expected targeted reconciliation of shared drift, got %+v", drift)
	}
	runDeployment()
	reconciled := assertDeploymentSucceeded(t, service, *drift.RelatedDeploymentID, 1)
	if reconciled.Origin != "reconciliation" || reconciled.RevisionID != wildcard.ID {
		t.Fatalf("reconciliation deployment = %+v", reconciled)
	}
	reconcile("resolved")
}

func wildcardTestStatus(port int, hosts ...string) string {
	addresses := []string{"https://dns.example/dns-query", "tls://dns.example:853", "quic://dns.example:853"}
	for _, host := range hosts {
		if port != 53 {
			host = net.JoinHostPort(host, strconv.Itoa(port))
		}
		addresses = append(addresses, host)
	}
	body, _ := json.Marshal(addresses)
	return fmt.Sprintf(`{"version":"v0.107.79","running":true,"dns_port":%d,"dns_addresses":%s,"protection_enabled":true,"protection_disabled_duration":0}`, port, body)
}
