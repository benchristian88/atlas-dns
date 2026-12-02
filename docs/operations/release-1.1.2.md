# Atlas DNS Controller 1.1.2

1.1.2 is unreleased. The upgrade baseline is `v1.1.1`.
[Published v1.1.1 release](https://github.com/benchristian88/atlas-dns/releases/tag/v1.1.1)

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

Thanks to Steven Carter (`@stevenwcarter`) for this fix.
[PR #45](https://github.com/benchristian88/atlas-dns/pull/45)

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

Thanks to Steven Carter (`@stevenwcarter`) for this fix.
[PR #46](https://github.com/benchristian88/atlas-dns/pull/46)

## Security

- The frontend lockfile includes Vite 6.4.6, Vitest and `@vitest/mocker`
  4.1.12, and `source-map-js` 1.3.0. The Vitest upgrade removed `tinypool`.
- The full candidate npm audit flagged GHSA-37g9-w4hg-h9qr in `ws`. The
  development lockfile now selects patched `ws` 8.23.1 within jsdom's existing
  dependency range.
- The minimum and pinned Go toolchain is Go 1.27.4. `golang.org/x/text` is
  now 0.44.0 and `golang.org/x/crypto` is 0.59.0, with accompanying `x/sync`
  and `x/sys` updates.
- The Atlas frontend builder, Go builder, and runtime use Debian 13 Trixie
  with refreshed Debian packages. The runtime retains PostgreSQL 17 backup
  clients and includes the fixes for CVE-2025-6020 (PAM), CVE-2026-124851
  (zstd), and CVE-2026-85091 (zlib).
- CI and release builds audit the full npm tree and the production tree,
  verify Go modules, and run verbose govulncheck 1.10.0. Advisory-by-advisory
  dispositions and qualification history are in the
  [1.1.2 security remediation record](../security/1.1.2-remediation.md).

## Backup recovery and release publishing

After a Standard or Full restore, the first enabled controller update check
recreates the transient release cache. The restored system setting still
controls whether Atlas makes GitHub requests.

A manual Release run binds the tag to the same commit as its native archives
and image. A tag that points to a different commit blocks publication. See the
[release workflow](../development/release-process.md#github-actions).

## Upgrade from v1.1.1

This is a schema-neutral patch for PostgreSQL 17. The migration chain still
ends at `000019`, and canonical configuration remains at schema v2. Existing
`/api/v1` routes and payload shapes apply. The two listener fixes affect
observation and verification of existing fields. AdGuard Home compatibility
continues to use the legacy `/control` adapter. See the
[compatibility matrix](compatibility-matrix.md).

Compose and Portainer use the official `postgres:17-bookworm` database image.
Keep the existing Compose project and `postgres-data` volume. Keep the database
port private and restrict database access to trusted clients. Follow the
[Bookworm advisory disposition and operator guidance](../security/1.1.2-remediation.md#maintainer-risk-acceptance-for-bookworm).

Create and preflight a backup and preserve the environment and volumes before
updating. After installing the exact published artefact, confirm `/health`,
`/ready`, and About metadata. Refresh observations for affected nodes, review
listener overrides, verify their UDP and TCP probes, and check convergence
and workers. For recovery, stop the controller and restore into a new empty
database using the matching artefact. See the
[upgrade policy](upgrade-policy.md) and [backup and restore guide](backup-and-restore.md).

## Validation

The maintainer verified the non-standard port, IPv4 wildcard, and controller
restart workflows on a development build. Automated tests cover the listener
contract and deployment and drift workflows.
[Live acceptance and regression evidence](../engineering/release-1.1.2-qualification.md#phase-d2-live-acceptance)
