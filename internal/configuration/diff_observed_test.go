package configuration

import "testing"

func listenerFields(diffs []Difference) map[string]bool {
	fields := map[string]bool{}
	for _, difference := range diffs {
		if difference.Scope == NodeManaged {
			fields[difference.Field] = true
		}
	}
	return fields
}

func TestDiffObservedWildcardListenerAcceptsChangingInterfaceAddresses(t *testing.T) {
	for _, wildcard := range []string{"0.0.0.0", "0:0:0:0:0:0:0:0"} {
		t.Run(wildcard, func(t *testing.T) {
			desired := listenerDocument(5353, wildcard)
			for _, addresses := range [][]string{
				{"192.0.2.10", "2001:db8::1", "fe80::1%eth0"},
				{"192.0.2.20", "2001:db8::2", "fe80::2%eth0"},
				{"192.0.2.30"},
				{"2001:db8::3"},
			} {
				if diffs := DiffObserved(desired, listenerDocument(5353, addresses...)); len(diffs) != 0 {
					t.Fatalf("observed %v: unexpected differences %v", addresses, diffs)
				}
			}
		})
	}
}

func TestDiffObservedWildcardListenerStillComparesPort(t *testing.T) {
	desired := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"0.0.0.0"}, DNSPort: 5353}}
	observed := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"10.244.4.137"}, DNSPort: 53}}
	fields := listenerFields(DiffObserved(desired, observed))
	if !fields["DNS port"] || fields["Bind hosts"] {
		t.Fatalf("expected only a port difference, got %v", fields)
	}
}

func TestDiffObservedWildcardListenerRejectsEmptyObservedAddresses(t *testing.T) {
	desired := listenerDocument(5353, "0.0.0.0")
	for _, addresses := range [][]string{nil, {" "}, {"bad-ip"}, {"192.0.2.1", "bad-ip"}, {"192.0.2.1", ""}, {"::"}, {"0.0.0.0", "192.0.2.1"}} {
		if fields := listenerFields(DiffObserved(desired, listenerDocument(5353, addresses...))); !fields["Bind hosts"] {
			t.Errorf("observation %q: expected a bind-host difference, got %v", addresses, fields)
		}
	}
	if diffs := DiffObserved(desired, listenerDocument(5353, "0.0.0.0")); len(diffs) != 0 {
		t.Fatalf("identical literal wildcard produced differences: %v", diffs)
	}
	for _, invalidPort := range []int{0, 65536} {
		fields := listenerFields(DiffObserved(listenerDocument(invalidPort, "0.0.0.0"), listenerDocument(invalidPort, "192.0.2.1")))
		if !fields["DNS port"] {
			t.Errorf("observation on invalid port %d: expected a port difference, got %v", invalidPort, fields)
		}
	}
}

func TestDiffObservedMixedWildcardRequiresEveryExplicitHost(t *testing.T) {
	desired := listenerDocument(5353, "0.0.0.0", "192.0.2.10", "fe80:0:0:0::1%eth0")
	for _, test := range []struct {
		name      string
		addresses []string
		match     bool
	}{
		{"all required hosts", []string{"fe80::1%eth0", "2001:db8::1", "192.0.2.10", "192.0.2.20"}, true},
		{"missing IPv4", []string{"fe80::1%eth0", "192.0.2.20"}, false},
		{"missing IPv6", []string{"192.0.2.10", "192.0.2.20"}, false},
		{"wrong zone", []string{"192.0.2.10", "fe80::1%eth1"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			diffs := DiffObserved(desired, listenerDocument(5353, test.addresses...))
			if (len(diffs) == 0) != test.match {
				t.Fatalf("match = %t, want %t; differences %v", len(diffs) == 0, test.match, diffs)
			}
		})
	}
}

func TestDiffObservedExplicitListenerIsComparedExactly(t *testing.T) {
	desired := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"10.244.6.35", "127.0.0.1"}, DNSPort: 5353}}
	observed := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"10.244.4.137", "127.0.0.1"}, DNSPort: 5353}}
	if fields := listenerFields(DiffObserved(desired, observed)); !fields["Bind hosts"] {
		t.Fatalf("expected a bind-host difference for changed explicit addresses, got %v", fields)
	}
	desired = listenerDocument(5353, " FE80:0000:0:0:0:0:0:1%eth0 ", "192.0.2.10", "192.0.2.10")
	if diffs := DiffObserved(desired, listenerDocument(5353, "192.0.2.10", "fe80::1%eth0")); len(diffs) != 0 {
		t.Fatalf("equivalent canonical addresses produced differences: %v", diffs)
	}
	observed = listenerDocument(5353, "192.0.2.10", "fe80::1%eth0", "2001:db8::1")
	if fields := listenerFields(DiffObserved(desired, observed)); !fields["Bind hosts"] {
		t.Fatalf("expected a bind-host difference for an extra explicit address, got %v", fields)
	}
}

func TestDiffObservedWildcardOnObservedSideDoesNotMatchExplicitDesired(t *testing.T) {
	desired := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"192.0.2.10"}, DNSPort: 53}}
	observed := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"0.0.0.0"}, DNSPort: 53}}
	if fields := listenerFields(DiffObserved(desired, observed)); !fields["Bind hosts"] {
		t.Fatalf("expected a bind-host difference, got %v", fields)
	}
}

func TestDiffStillReportsWildcardListenerExactly(t *testing.T) {
	left := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"0.0.0.0"}, DNSPort: 53}}
	right := Document{NodeSpecific: NodeSpecific{BindHosts: []string{"192.0.2.10"}, DNSPort: 53}}
	if fields := listenerFields(Diff(left, right)); !fields["Bind hosts"] {
		t.Fatalf("Diff must stay exact for snapshot comparisons, got %v", fields)
	}
	revision := func(node NodeSpecific) DesiredDocument {
		return DesiredDocument{SchemaVersion: SchemaVersion, NodeOverrides: map[string]NodeSpecific{"node": node}}
	}
	if fields := listenerFields(DiffDesired(revision(left.NodeSpecific), revision(right.NodeSpecific))); !fields["Bind hosts"] {
		t.Fatalf("DiffDesired must stay exact for revision comparisons, got %v", fields)
	}
}

func TestDiffObservedWildcardPreservesSharedDrift(t *testing.T) {
	desired, observed := listenerDocument(53, "::"), listenerDocument(53, "192.0.2.1")
	desired.Shared.DNS.UpstreamDNS = []string{"192.0.2.53"}
	observed.Shared.DNS.UpstreamDNS = []string{"192.0.2.54"}
	diff := DiffObserved(desired, observed)
	if len(diff) != 1 || diff[0].Scope != SharedManaged || diff[0].Field != "Upstream DNS" {
		t.Fatalf("expected only shared upstream drift, got %v", diff)
	}
}

func listenerDocument(port int, hosts ...string) Document {
	return Document{SchemaVersion: SchemaVersion, NodeSpecific: NodeSpecific{DNSPort: port, BindHosts: hosts}}
}
