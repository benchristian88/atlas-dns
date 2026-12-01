package integration_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	controllerapi "github.com/benchristian88/atlas-dns/internal/api"
	"github.com/benchristian88/atlas-dns/internal/auth"
	"github.com/benchristian88/atlas-dns/internal/backup"
	"github.com/benchristian88/atlas-dns/internal/database"
	"github.com/benchristian88/atlas-dns/internal/domain"
	"github.com/benchristian88/atlas-dns/internal/updates"
	"github.com/benchristian88/atlas-dns/internal/version"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (transport updateTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestControllerUpdateAfterOfflineRestore(t *testing.T) {
	const passphrase = "restore integration fixture"
	const login = `{"email":"admin@example.test","password":"correct horse battery staple"}`
	const releaseURL = "https://github.com/benchristian88/atlas-dns/releases/tag/v9.0.0"
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := t.Context()
	admin, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	baseURL, err := url.Parse(databaseURL)
	if err != nil || baseURL.Host == "" {
		t.Fatal("offline restore tests require a PostgreSQL URL in TEST_DATABASE_URL")
	}
	newDatabase := func(t *testing.T) (string, *database.Store) {
		t.Helper()
		id, err := domain.NewID()
		if err != nil {
			t.Fatal(err)
		}
		name := "atlas_restore_" + strings.ReplaceAll(id, "-", "")
		identifier := pgx.Identifier{name}.Sanitize()
		if _, err := admin.Exec(t.Context(), "CREATE DATABASE "+identifier); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := admin.Exec(context.Background(), "DROP DATABASE "+identifier); err != nil {
				t.Error(err)
			}
		})
		target := *baseURL
		target.Path, target.RawPath = "/"+name, ""
		store, err := database.Open(t.Context(), target.String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(store.Close)
		return target.String(), store
	}

	sourceURL, source := newDatabase(t)
	if err := database.ApplyMigrations(ctx, source.Pool()); err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.NewTokenManager(bytes.Repeat([]byte{4}, 32))
	if err != nil {
		t.Fatal(err)
	}
	sourceAuth, err := auth.NewService(source, tokens, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sourceAuth.Setup(ctx, "admin@example.test", "Administrator", "correct horse battery staple", "restore-test", "127.0.0.1", "integration-test"); err != nil {
		t.Fatal(err)
	}
	if err := source.SaveControllerReleaseCache(ctx, updates.Cache{Version: "1.1.1", CheckedAt: time.Now(), ExpiresAt: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	backups := backup.NewService(sourceURL, bytes.Repeat([]byte{3}, 32), "", source)

	for _, test := range []struct {
		name         string
		backupType   backup.Type
		disabled     bool
		firstMethod  string
		upstreamHTTP int32
		wantCode     string
	}{
		{"standard_unavailable", backup.Standard, false, http.MethodGet, 0, "CONTROLLER_UPDATE_CHECK_UNAVAILABLE"},
		{"full_rate_limited", backup.Full, false, http.MethodPost, http.StatusTooManyRequests, "CONTROLLER_UPDATE_CHECK_RATE_LIMITED"},
		{"standard_disabled", backup.Standard, true, http.MethodGet, 0, "CONTROLLER_UPDATE_CHECKS_DISABLED"},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := t.Context()
			if test.disabled {
				if _, err := source.Pool().Exec(ctx, `UPDATE system_settings SET update_checks_enabled=false WHERE singleton`); err != nil {
					t.Fatal(err)
				}
			}
			archive, err := backups.Create(ctx, test.backupType, passphrase, domain.Actor{RequestID: "restore-test"})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { backup.Cleanup(archive) })
			targetURL, target := newDatabase(t)
			if _, err := backup.Restore(ctx, backup.RestoreOptions{
				ArchivePath: archive.Path, Passphrase: passphrase, TargetDatabaseURL: targetURL,
				CredentialKeyPath: filepath.Join(t.TempDir(), "credential.key"), TargetVersion: version.Current().Version,
				TargetSchema: database.LatestSchemaVersion(), Confirmation: backup.RestoreConfirmation,
			}); err != nil {
				t.Fatal(err)
			}
			if err := database.ApplyMigrations(ctx, target.Pool()); err != nil {
				t.Fatal(err)
			}
			assertControllerCacheRows(t, target, 0)
			if cache, err := target.ControllerReleaseCache(ctx); err != nil || cache != (updates.Cache{}) {
				t.Fatalf("restored release cache = %#v, err = %v", cache, err)
			}

			var upstreamHTTP, calls atomic.Int32
			upstreamHTTP.Store(test.upstreamHTTP)
			transport := updateTransport(func(*http.Request) (*http.Response, error) {
				calls.Add(1)
				status := upstreamHTTP.Load()
				if status == 0 {
					return nil, errors.New("GitHub unavailable")
				}
				return &http.Response{StatusCode: int(status), Body: io.NopCloser(strings.NewReader(
					`{"tag_name":"v9.0.0","html_url":"` + releaseURL + `","body":"Release notes"}`,
				))}, nil
			})
			authService, err := auth.NewService(target, tokens, time.Hour)
			if err != nil {
				t.Fatal(err)
			}
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			server := controllerapi.NewServer(authService, nil, nil, target, target, logger, false, "http://controller.example.test", time.Minute, t.TempDir())
			server.SetControllerUpdates(updates.NewService(target, "docker", transport))
			httpServer := httptest.NewServer(server.Handler())
			t.Cleanup(httpServer.Close)
			jar, err := cookiejar.New(nil)
			if err != nil {
				t.Fatal(err)
			}
			client := httpServer.Client()
			client.Jar, client.Timeout = jar, 5*time.Second
			loggedIn := doJSON(t, client, http.MethodPost, httpServer.URL+"/api/v1/auth/login", login, "")
			if body := readBody(t, loggedIn); loggedIn.StatusCode != http.StatusOK {
				t.Fatalf("restored login status = %d, body = %s", loggedIn.StatusCode, body)
			}
			serverURL, err := url.Parse(httpServer.URL)
			if err != nil {
				t.Fatal(err)
			}
			csrf := cookieValue(jar.Cookies(serverURL), "atlas_dns_csrf")
			check := func(method, wantCode, wantVersion string) {
				t.Helper()
				endpoint := httpServer.URL + "/api/v1/system/update"
				if method == http.MethodPost {
					endpoint += "/check"
				}
				response := doJSON(t, client, method, endpoint, "", csrf)
				if response.StatusCode != http.StatusOK {
					t.Fatalf("%s update status = %d, body = %s", method, response.StatusCode, readBody(t, response))
				}
				var status updates.Status
				decodeBody(t, response, &status)
				if status.ErrorCode != wantCode || status.LatestVersion != wantVersion {
					t.Fatalf("%s update status = %#v, want error %q and version %q", method, status, wantCode, wantVersion)
				}
			}
			check(test.firstMethod, test.wantCode, "")
			if test.disabled {
				check(http.MethodPost, test.wantCode, "")
				assertControllerCacheRows(t, target, 0)
				if n := calls.Load(); n != 0 {
					t.Fatalf("disabled checks made %d upstream requests", n)
				}
				return
			}
			assertControllerCacheRows(t, target, 1)
			failed, err := target.ControllerReleaseCache(ctx)
			if err != nil || failed.ErrorCode != test.wantCode || failed.ExpiresAt.Sub(failed.CheckedAt) != 15*time.Minute {
				t.Fatalf("failure cache = %#v, err = %v", failed, err)
			}
			upstreamHTTP.Store(http.StatusOK)
			check(http.MethodGet, test.wantCode, "")
			check(http.MethodPost, "", "9.0.0")
			check(http.MethodGet, "", "9.0.0")
			assertControllerCacheRows(t, target, 1)
			cached, err := target.ControllerReleaseCache(ctx)
			if err != nil || cached.Version != "9.0.0" || cached.ReleaseURL != releaseURL || cached.ReleaseNotes != "Release notes" ||
				cached.ErrorCode != "" || cached.ExpiresAt.Sub(cached.CheckedAt) != 6*time.Hour {
				t.Fatalf("repopulated cache = %#v, err = %v", cached, err)
			}
			if n := calls.Load(); n != 2 {
				t.Fatalf("made %d upstream requests, want 2", n)
			}
		})
	}
}

func TestControllerReleaseCacheConcurrentInsert(t *testing.T) {
	store := integrationStore(t)
	ctx := t.Context()
	if _, err := store.Pool().Exec(ctx, `DELETE FROM controller_release_cache`); err != nil {
		t.Fatal(err)
	}
	const writers = 8
	start := make(chan struct{})
	var group sync.WaitGroup
	now := time.Now().UTC().Truncate(time.Microsecond)
	value := updates.Cache{Version: "9.0.0", CheckedAt: now, ExpiresAt: now.Add(6 * time.Hour)}
	for range writers {
		group.Go(func() {
			<-start
			if err := store.SaveControllerReleaseCache(ctx, value); err != nil {
				t.Error(err)
			}
		})
	}
	close(start)
	group.Wait()
	assertControllerCacheRows(t, store, 1)
	if saved, err := store.ControllerReleaseCache(ctx); err != nil || saved.Version != value.Version ||
		!saved.CheckedAt.Equal(value.CheckedAt) || !saved.ExpiresAt.Equal(value.ExpiresAt) {
		t.Fatalf("concurrent cache writes saved %#v, err = %v", saved, err)
	}
}

func assertControllerCacheRows(t *testing.T, store *database.Store, want int) {
	t.Helper()
	var count int
	if err := store.Pool().QueryRow(t.Context(), `SELECT count(*) FROM controller_release_cache`).Scan(&count); err != nil || count != want {
		t.Fatalf("controller cache rows = %d, want %d, err = %v", count, want, err)
	}
}
