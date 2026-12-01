# Atlas DNS 1.1.2 Phase E1 Qualification

**CONDITIONAL PASS.** Local qualification on 2 December 2026 supports
proceeding to published release-candidate qualification. Hosted and published
artefact checks are outstanding. The candidate identity is `1.1.2-rc.1`.

## Baseline and scope

The clean `release/1.1.2` branch started at `09b1a6191467277efebf4e079d7f0ba14e31417a`,
also the local `dev` and `origin/dev` tip. Both original contributor commits
(`b5c79d2`, `82e0aee`) and the frontend, Go, and gate-remediation commits
(`877118e`, `25b7877`, `09b1a61`) are in its ancestry.

The diff from `v1.1.1` contains two AdGuard Home listener fixes, their regression
tests, dependency and audit remediation, and release preparation. The
configuration document shapes and schema version are unchanged. The
operational comparator accepts wildcard listener intent under the documented
verification rules. `internal/api`, `internal/database`, and `migrations/` have
no changes from `v1.1.1`. The PostgreSQL ledger ends at `000019`, canonical
configuration remains schema v2, and the controller is outside the DNS path.

Reviewed hosted CI run `46610030502` and its logs. The test job checked out
`09b1a619` on `dev` and passed formatting, lint, PostgreSQL-backed regression
and race tests, both npm audits, verbose govulncheck, build, Compose validation,
and the production container smoke test on Linux amd64. It used Go 1.27.4,
Node.js 22.23.5, and PostgreSQL 17.12. The RC tip requires its own hosted run.
[Hosted CI run](https://github.com/benchristian88/atlas-dns/actions/runs/46610030502)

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

## Automated listener coverage

Adapter tests exercise port-qualified IPv4 and IPv6 entries, scoped IPv6,
and invalid or mismatched listener identity. Configuration and control-plane
tests cover explicit and wildcard comparison, strict port and address checks,
and exact revision comparison. The PostgreSQL operator workflow test exercises
authenticated draft editing, validation, publication, deployment, and
reconciliation against a controlled AdGuard Home API fixture.

## Local engineering checks

The archives and production image used secured commit
`71d7bdf16b9ea161e8d71590155e89bd6ac2a1e5` and build time
`2026-12-01T20:08:06Z`. The subsequent commit records the results and updates
documentation. Builds used Go 1.27.4 and Node.js 22.23.5 with npm 10.9.9.
The disposable Linux environment was Debian 13.8 arm64, systemd 257,
PostgreSQL 17.12, Docker Engine 26.1.5, and Compose 2.26.1.

| Check | Evidence |
| --- | --- |
| Repository | `npm ci`, `make fmt-check`, `make lint` (includes `go vet`), `make test`, and `make test-race` passed. The frontend suite passed 310 tests in 54 files, including Axe checks. Type checks, brand assets, and production frontend build passed. |
| PostgreSQL | All 21 integration tests passed with zero skips on Linux arm64 against PostgreSQL 17.12, including a separate race run. The suite exercises the migration chain, controlled AdGuard Home fixtures, configuration and drift workflows, authentication and MFA, and operational history. |
| Dependency security | Full and production-only npm audits found zero vulnerabilities after the `ws` lockfile fix. `go mod verify` and `go mod tidy -diff` passed. Verbose govulncheck 1.10.0 found zero vulnerabilities for Darwin arm64, Linux amd64, and Linux arm64 against the 24 November 2026 advisory database. |
| Workflows and documentation | Shell syntax, workflow YAML parsing, documentation links and anchors, and product version identity checks passed. Each third-party action pin resolved to its upstream definition and uses the Node 24 action runtime. Workflow permissions and publication triggers were reviewed. |
| Native archives | Both Linux architectures built. All six SHA-256 entries verified. Each archive contained the controller, admin, backup, and migration commands, matching frontend, systemd unit, README, and licence. All eight executables reported Go 1.27.4 and the expected Linux architecture. Controller and backup executables embedded the RC version, commit, and UTC build time. The packaged Compose environment sample selected `1.1.2-rc.1`. |
| Production container | The arm64 production Dockerfile built and OCI identity matched the RC. The shipped Compose definition resolved the exact GHCR image with no build step. A local image override let a disposable stack exercise PostgreSQL and controller health, frontend serving, runtime UID 10001, About metadata, and redeploy with administrator persistence. |
| Debian/systemd | Clean arm64 RC installation, bad-checksum rejection, and the packaged upgrade sequence `1.0.0 → 1.0.1 → 1.0.2 → 1.1.0 → 1.1.1 → 1.1.2-rc.1` passed. The prior stable releases were downloaded and checksum-verified from GitHub. The unpublished RC's installer read the locally assembled archive and checksum in the VM. Tests verified readiness, login, the migration ledger, protected environment preservation, and a synthetic persisted cluster. |
| Backup and recovery | Created and preflighted a Standard `v1.1.1` backup before upgrade. The RC preflight accepted it and a new RC backup. With the controller stopped, restored the RC backup into a new empty database and verified the recovered key, ledger, login, preserved cluster, old-session invalidation, and restart. |
| Packaged browser | Headless Chromium 158 on the packaged RC passed login, desktop and mobile viewport checks, Light/Dark/System behavior, mobile drawer Escape and focus restoration, and PWA/Apple metadata checks. Device installation and other browsers stay on the external checklist. |

The toolchain and platform support review covered the pinned Go patch, the
Node.js 22 maintenance line, PostgreSQL 17, Debian 13, and Debian 12 LTS for
the Bookworm image stages. [Go releases](https://go.dev/doc/devel/release#go1.27.4) ·
[Node.js release schedule](https://github.com/nodejs/Release#release-schedule) ·
[PostgreSQL versioning policy](https://www.postgresql.org/support/versioning/) ·
[Debian releases](https://www.debian.org/releases/) ·
[Bookworm support](https://www.debian.org/releases/bookworm/)

## Findings and remaining gates

- Release assembly now emits the exact build version in the packaged Compose
  sample. The checked-in sample and stable install examples use `1.1.1`.
- The refreshed full npm audit exposed high-severity GHSA-37g9-w4hg-h9qr in
  development dependency `ws` 8.21.1. The lockfile now selects 8.23.1 within
  jsdom's existing range. Both audit gates passed on the secured commit.
  [Advisory and disposition record](../security/1.1.2-remediation.md#phase-e1-candidate-audit)
- A host-to-VM race run hit the documented webhook clock timing issue, and a
  concurrent Linux run hit fixture HTTP deadlines. The isolated Linux
  integration race run with PostgreSQL in the same VM passed all 21 tests
  using the existing assertions and timeouts.
- Vite still warned about the 598.29 kB main JavaScript chunk before gzip.
  Linux tar ignored macOS provenance headers in locally assembled archives
  and extracted the verified contents. The optional native SBOM was absent
  because `syft` was unavailable. These observations did not block the local
  qualification.
- The remaining gates include hosted CI and the multi-platform Release build
  on the reviewed branch tip, published RC assets and anonymous GHCR pulls,
  image scan and attestations, packaged amd64 runtime, Docker Compose upgrade,
  Portainer, published installer delivery, real-node and browser/device
  checks, and the full production-like recovery checklist. Track these before
  stable promotion. [Maintainer checklist](../development/release-process.md#maintainer-checklist)
