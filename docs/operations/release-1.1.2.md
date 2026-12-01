# Atlas DNS Controller 1.1.2

1.1.2 is in release-candidate preparation. The first candidate is
`v1.1.2-rc.1`. The published stable release remains
[v1.1.1](https://github.com/benchristian88/atlas-dns/releases/tag/v1.1.1).

## Non-standard DNS ports

Atlas now observes and verifies AdGuard Home listeners on non-standard plain
DNS ports. When AdGuard Home reports a port with an IPv4 or bracketed IPv6
address, it must match `dns_port`. Atlas stores canonical IPs, including IPv6
zones, in the node's `bindHosts` and stores the listener port separately in
`dnsPort`. Each node retains its own listener settings. See the
[listener identity contract](../api/node-api.md#listener-identity).

Set the DNS listener on the AdGuard Home node. In Atlas, refresh the node
observation and import or adopt it into the cluster draft. Review the
node-specific override and shared changes before validating, publishing, and
deploying. Atlas uses listener identity to verify the deployment. Update the
node's DNS health probe target port separately if it should check the new
listener. Check both UDP and TCP probe results. See the
[node health runbook](runbook.md#dns-health-dhcp-and-guided-upgrades).

Thanks to Steven Carter ([@stevenwcarter](https://github.com/stevenwcarter))
for [PR #45](https://github.com/benchristian88/atlas-dns/pull/45).

## Wildcard listener overrides

For a node configured to listen on `0.0.0.0` or `::`, an operator can opt in
by setting that wildcard in the node's draft override using the existing
authenticated configuration draft API. Keep the correct `dnsPort` and any
explicit addresses the override should require. Atlas retains the interface
addresses reported by AdGuard Home in the observation. Verify the underlying
bind and sockets on the node itself. Follow the
[wildcard draft API workflow](../api/controller-api.md#wildcard-listener-override).

Draft and revision comparisons show the exact configured addresses. During
validation, deployment verification, and drift reconciliation, a desired
wildcard accepts a valid interface enumeration from either address family.
The plain DNS port and every explicitly required address must still match.
Importing or adopting a fresh observation replaces the draft override with
the reported addresses. Reapply a deliberate wildcard before publishing the
draft again. See the
[configuration comparison rules](../architecture/configuration-model.md#wildcard-listener-overrides).

Thanks to Steven Carter ([@stevenwcarter](https://github.com/stevenwcarter))
for [PR #46](https://github.com/benchristian88/atlas-dns/pull/46).

## Security

- The frontend lockfile includes Vite 6.4.6, Vitest and `@vitest/mocker`
  4.1.12, and `source-map-js` 1.3.0. The Vitest upgrade removed `tinypool`.
- The full candidate npm audit flagged GHSA-37g9-w4hg-h9qr in `ws`. The
  development lockfile now selects patched `ws` 8.23.1 within jsdom's existing
  dependency range.
- The minimum and pinned Go toolchain is Go 1.27.4. `golang.org/x/text` is
  now 0.44.0 and `golang.org/x/crypto` is 0.59.0, with accompanying `x/sync`
  and `x/sys` updates.
- CI and release builds audit the full npm tree and the production tree,
  verify Go modules, and run verbose govulncheck 1.10.0. Advisory-by-advisory
  dispositions and qualification history are in the
  [1.1.2 security remediation record](../security/1.1.2-remediation.md).

## Upgrade from v1.1.1

This is a schema-neutral patch for PostgreSQL 17. The migration chain still
ends at `000019`, and canonical configuration remains at schema v2. Existing
`/api/v1` routes and payload shapes apply. The two listener fixes affect
observation and verification of existing fields. AdGuard Home compatibility
continues to use the legacy `/control` adapter. See the
[compatibility matrix](compatibility-matrix.md).

Create and preflight a backup and preserve the environment and volumes before
updating. After installing the exact published artefact, confirm `/health`,
`/ready`, and About metadata. Refresh observations for affected nodes, review
listener overrides, verify their UDP and TCP probes, and check convergence
and workers. For recovery, stop the controller and restore into a new empty
database using the matching artefact. See the
[upgrade policy](upgrade-policy.md) and [backup and restore guide](backup-and-restore.md).

## Phase D2 live acceptance

The maintainer used an Atlas DNS `1.1.2-dev` build on a Proxmox Debian LXC
with Docker Compose, an existing PostgreSQL 17 database, and two AdGuard
Home nodes. The observations below are from that installation.

### PR #45

1. Changed a node's plain DNS port from 53 to 5353. Confirmed actual UDP and
   TCP listener sockets on 5353 and direct DNS resolution over both transports.
2. Confirmed Atlas reported drift from port 53 to 5353 with no spurious
   bind-address differences. Adopted the observation into the draft and
   confirmed the nodes retained independent listener ports.
3. Validated, published, and deployed the revised configuration. Confirmed
   the original drift incident resolved. Set that node's independent DNS
   health probe port to 5353 and confirmed healthy UDP and TCP probes.

### PR #46

1. Confirmed AdGuard Home used `bind_hosts: 0.0.0.0`. Through the authenticated
   Atlas API, replaced five concrete IPv4/IPv6 addresses in the desired node
   override with `0.0.0.0`, keeping port 5353. Draft validation succeeded.
2. Confirmed revision comparison showed the exact change from the five
   addresses to the wildcard. Published and successfully deployed revision
   #7.
3. Temporarily added a reserved test IPv4 address to loopback while AdGuard
   Home kept running. DNS resolved through that address. Atlas observed six
   addresses, the cluster stayed converged, and zero drift incidents were
   open. Removing the test address returned the observation to five
   addresses. This confirmed wildcard-aware operational comparison alongside
   exact draft and revision comparison.
4. Reapplied the wildcard draft override after importing an observation,
   returning the draft to alignment with the active revision.

### Controller lifecycle

The controller started on the existing database and both `/health` and
`/ready` returned successful responses. The maintainer stopped and restarted
the controller and confirmed it returned to a healthy operational state.

## Automated regression coverage

Adapter tests exercise port-qualified IPv4 and IPv6 entries, scoped IPv6,
and invalid or mismatched listener identity. Configuration and control-plane
tests exercise explicit and wildcard comparison, strict port and address
checks, and exact revision comparison. The PostgreSQL operator workflow test
exercises authenticated draft editing, validation, publication, deployment,
and reconciliation against a controlled AdGuard Home API fixture. Packaged
release and platform qualification follow the
[release process](../development/release-process.md#v112-qualification).
