# Atlas DNS 1.1.2 Qualification

**Closed on 2 December 2026.** RC2 was accepted for promotion and Atlas DNS
Controller 1.1.2 was published as stable. The release uses the Debian 13 Trixie
controller image and official `postgres:17-bookworm`.
[Final RC2 acceptance](#final-rc2-acceptance) ·
[Stable release closeout](#stable-release-closeout) ·
[Maintainer risk acceptance](../security/1.1.2-remediation.md#maintainer-risk-acceptance-for-bookworm)

Both published `v1.1.2-rc.1` controller architectures had the Debian
findings, and RC1 controller update checks failed after a clean-database restore.
The [published candidate qualification](#published-candidate-qualification) records
the checks against commit `12cb97a41ab14a609b38426c9b334a4b3a9a1020`.

## Baseline and scope

The clean `release/1.1.2` branch started at `09b1a6191467277efebf4e079d7f0ba14e31417a`,
the local `dev` and `origin/dev` tip at the start of qualification. Both
original contributor commits (`b5c79d2`, `82e0aee`) and the frontend, Go,
and gate-remediation commits (`877118e`, `25b7877`, `09b1a61`) are in its
ancestry.

At that starting point, the diff from `v1.1.1` contained two AdGuard Home
listener fixes, their regression tests, and dependency and audit remediation.
The operational comparator accepts wildcard listener intent within the
existing configuration document shape and schema version. The starting tip's
`internal/api`, `internal/database`, and `migrations/` matched `v1.1.1`. The
PostgreSQL ledger ends at `000019`, canonical configuration uses schema v2,
and the controller is outside the DNS path.

Reviewed hosted CI run `46610030502` and its logs. The test job checked out
`09b1a619` on `dev` and passed formatting, lint, PostgreSQL-backed regression
and race tests, both npm audits, verbose govulncheck, build, Compose validation,
and the production container smoke test on Linux amd64. It used Go 1.27.4,
Node.js 22.23.5, and PostgreSQL 17.12. This run preceded the published candidates.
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

## Local findings and handoff

- Release assembly began emitting the exact build version in the packaged
  Compose sample. At that stage the checked-in sample and install examples
  used the then-current stable `1.1.1`.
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
- At the end of local qualification, the external gates included hosted CI and
  the multi-platform Release build on the reviewed branch tip, published RC
  assets and anonymous GHCR pulls,
  image scan and attestations, packaged amd64 runtime, Docker Compose upgrade,
  Portainer, published installer delivery, real-node and browser/device
  checks, and the full production-like recovery checklist.
  [Maintainer checklist](../development/release-process.md#maintainer-checklist)

## Published candidate qualification

Qualification on 2 December 2026 used the prerelease `v1.1.2-rc.1` at commit
`12cb97a41ab14a609b38426c9b334a4b3a9a1020`. The release build time was
`2026-12-01T21:30:15Z`. The changes from the locally qualified build commit
`71d7bdf16b9ea161e8d71590155e89bd6ac2a1e5` through the published commit are
documentation only. The local repository, migration, browser and prior-baseline
upgrade evidence above continues to apply within its recorded scope.
The findings and follow-up below reflect the state at RC1.

### Published delivery and binary metadata

| Gate | Result |
| --- | --- |
| Hosted workflows | **Pass.** Hosted CI and the published Release workflow succeeded at the exact commit. The earlier successful manual Release run built both platforms and skipped publication steps. [CI](https://github.com/benchristian88/atlas-dns/actions/runs/46749465098) · [Published Release run](https://github.com/benchristian88/atlas-dns/actions/runs/46749464944) · [Build rehearsal](https://github.com/benchristian88/atlas-dns/actions/runs/46743808442) |
| Release, downloads and registry access | **Pass.** Reused the maintainer's tagged-prerelease, anonymous pull, existing test LXC Compose install and six published checksum verifications. The exact GHCR prerelease index carries both Linux manifests and their attestation manifests. The `1`, `1.1`, `latest` and `1.1.1` tags still resolve to `sha256:9c1a89ed65a96548c0f68eb7634ba7a6647b4e64ed4f6fb45f55ba79b2d80b9a`, the image index digest in the prior stable release log. [Published prerelease](https://github.com/benchristian88/atlas-dns/releases/tag/v1.1.2-rc.1) · [v1.1.1 Release log](https://github.com/benchristian88/atlas-dns/actions/runs/37079258348/job/111075943332) |
| Published native archives | **Pass.** Both archive hashes matched `checksums.txt`. The four executables in each archive are statically linked Linux ELF binaries for the declared architecture. `go version -m` reported Go 1.27.4, `CGO_ENABLED=0`, the full candidate VCS revision and `vcs.modified=false` for all eight. The controller and backup binaries contain the exact RC build time. The two archives include identical frontend files, the systemd unit, README and licence. The published Compose sample pins the RC. |

### Published SBOM and provenance

The GHCR index is
`sha256:c0c3f812d4afaa682b52f655bba67fc21bb3535637e6c4a02006f572cdbe7a46`.
Retrieved each platform manifest, config and attestation by digest and checked
the SHA-256 of the raw responses. Each SPDX and SLSA statement names the
corresponding platform image digest. [BuildKit attestation storage](https://docs.docker.com/build/metadata/attestations/attestation-storage/)

| Platform | Image manifest SHA-256 | Attestation manifest SHA-256 | SPDX package entries |
| --- | --- | --- | --- |
| `linux/amd64` | `dce6f36c66a97d52d9a00ee68bb084097b8df7f782f9248f368e98d4ca225bb0` | `cdacbbf6093960041d9c6317ab40b69f9008f8a55d32ffee8c80875c973bf8f4` | 206 |
| `linux/arm64` | `0091524b29bd3d73f58d73d6e21e38675221d369465227f4e0e74a25df28865e` | `7ab41b3b55920cba43c5a57b927a26f7b495e6289a8fdcc7a86a78b9bf923909` | 203 |

Both OCI configurations identify the candidate version, commit and build time,
and run as `10001:10001`. SLSA v1 provenance identifies the tag, release
workflow, run `46749464944` attempt 1, Dockerfile, and the same three build
arguments. It records the Dockerfile frontend, Syft scanner, Go, Node and
PostgreSQL material digests. The review verified content integrity and
consistency with GitHub Actions. The attached BuildKit statements provide
unsigned provenance. [Release run](https://github.com/benchristian88/atlas-dns/actions/runs/46749464944) · [BuildKit provenance](https://docs.docker.com/build/metadata/attestations/slsa-provenance/)

The SPDX 2.3 inventories were produced by Syft 1.57.2 and BuildKit 0.35.1.
Both list PostgreSQL 17.12, the Debian runtime, `curl`, Atlas's Go 1.27.4
standard library and the expected `x/crypto` 0.59.0 and `x/text` 0.44.0 modules.
They also identify an older Go 1.24.6 standard library in the base helper
`gosu`. The image inventory covers the final runtime filesystem. Frontend
dependency evidence comes from the hosted npm audits for the reviewed lockfile.
The published native asset list contains `checksums.txt` and the six artifacts
it covers. The native Syft SBOM is optional and was absent.

### Image security gate

**Fail.** Trivy 0.77.0 scanned both platform manifests directly from GHCR for
OS and application dependency vulnerabilities with no severity or fix-status
filter. The vulnerability database was updated at `2026-12-01T19:01:25Z`.
Each platform yielded the same counts by package/advisory. The three Atlas Go
binaries had zero findings. The published scan ran against the hosted
workflow's exact image outputs from the qualification machine. The Release
workflow itself runs dependency audits and has no image scan step.
[Trivy release](https://github.com/aquasecurity/trivy/releases/tag/v0.77.0)

| Scan target, per platform | Critical | High | Medium | Low | Unknown |
| --- | ---: | ---: | ---: | ---: | ---: |
| RC Debian 12.15 packages | 3 | 126 | 247 | 245 | 20 |
| RC base helper `gosu` | 1 | 25 | 31 | 3 | 1 |
| RC Atlas Go binaries | 0 | 0 | 0 | 0 | 0 |
| **Published RC total** | **4** | **151** | **278** | **248** | **21** |
| Exact PostgreSQL base, including `gosu` | 4 | 141 | 255 | 204 | 21 |

The base comparison used the provenance material `postgres:17-bookworm` at
`sha256:1eff563f6c868b9b433566e9f3cf6e5c79fbd3b95bf70ec7277d376cdbfc50d7`.
The PostgreSQL service in the Compose fixture also used this index. All
Critical rows and 141 High rows matched the base. The ten additional High
rows are five advisories reported for both `curl` and `libcurl4`
`7.88.1-10+deb12u15`. The advisory IDs are CVE-2026-12064, CVE-2026-6276,
CVE-2026-8286, CVE-2026-8458 and CVE-2026-8927. Trivy reported no Bookworm fix
for those rows.
The documented Compose health check uses `curl` for a fixed loopback request.
That use constrains exposure. The extra package findings remain open pending
review of any other runtime paths. [Debian curl example advisory](https://security-tracker.debian.org/tracker/CVE-2026-6276)

| Finding | Evidence and disposition |
| --- | --- |
| High `CVE-2025-6020` | Four PAM packages at `1.5.2-6+deb12u2`. Debian confirms `1.5.2-6+deb12u3` is fixed. The vulnerable module requires local PAM use. The affected runtime packages remain in both published images. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2025-6020) |
| High `CVE-2026-124851` | `libzstd1` and `zstd` at `1.5.4+dfsg2-5`. Debian fixes this in `1.5.4+dfsg2-5+deb12u1`. The packaged PostgreSQL server links `libzstd`. Reachability of the affected decompression path remains open. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-124851) |
| High `CVE-2026-85091` | `zlib1g` at `1:1.2.13.dfsg-1`. Debian fixes this in `1:1.2.13.dfsg-1+deb12u1`. The packaged PostgreSQL server links `libz`. Reachability of the affected gzip write path remains open. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-85091) |
| Critical `CVE-2023-45853` | Trivy matched the Debian source package for `zlib1g`. Debian records that this Bookworm build omits the affected MiniZip component. Both image SBOMs lack MiniZip. Disposition is a source-package match for an absent component. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2023-45853) |
| Critical `CVE-2025-7458` | `libsqlite3-0` at `3.40.1-2+deb12u2`. Debian marks Bookworm affected and the flaw requires arbitrary SQLite SQL. Atlas uses PostgreSQL. Reachability through other packaged programs remains unverified. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2025-7458) |
| Critical `CVE-2026-6653` | `libxml2` at `2.9.14+dfsg-1.3~deb12u6`. Debian marks Bookworm affected and defers the fix. The packaged PostgreSQL server links `libxml2`. Reachability of the affected XML parser path remains open. [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-6653) |
| Critical `CVE-2025-68121` and 25 High Go rows for `gosu` | These are version matches against the helper's Go 1.24.6 standard library. `govulncheck -mode=binary -show verbose` on both shipped helper binaries found zero affected symbols, three package-level and 56 module-level advisories. The Critical TLS advisory was a module-level match. `gosu` changes process identity and Atlas starts directly as UID 10001. The helper remains in the base used by the Compose PostgreSQL service. [Go advisory](https://github.com/golang/go/issues/77113) · [`gosu` upstream](https://github.com/tianon/gosu) |

The three High advisories with Bookworm fixes account for seven package rows
per platform and block promotion. The hosted npm and Go audits cover the
application dependencies. The remaining image findings need a recorded
disposition under the [security release gate](../security/security-release-gate.md).

### Published installs and deployment

The maintainer's LXC install remains valid. Additional runtime checks used
disposable Debian 13 guests with PostgreSQL 17.12 and systemd 257. The arm64
Docker guest used Engine 26.1.5 and Compose 2.26.1. The fixtures used synthetic
databases, credentials and DNS traffic with official AdGuard Home images.

| Gate | Result |
| --- | --- |
| Published native installer, arm64 | **Pass.** Downloaded and verified the installer from GitHub inside a clean Debian guest. The unmodified installer selected and downloaded the arm64 archive over HTTPS and verified its published checksum before installation. Readiness, an enabled service running as `atlas-dns`, the root-owned `0600` environment file, ledger `000019`, login, MFA, About and restart passed with no build toolchain. The earlier controlled bad-checksum rejection remains the negative-path evidence. [Native install guide](../getting-started/native-systemd.md) |
| Published native installer and upgrade, amd64 | **Pass under CPU emulation.** Booted an amd64 Debian 13 guest with systemd and PostgreSQL 17.12. Installed published `1.1.1`, created and preflighted a 136,275-byte Standard backup, and then ran the verified published RC installer. Each installer downloaded and checked the corresponding amd64 archive from GitHub. The RC accepted the original backup, kept the protected environment byte-for-byte, preserved the 19-entry ledger, and passed readiness, restart, login and About with the original cluster. |
| Docker Compose upgrade, arm64 | **Pass.** Upgraded the published `1.1.1` stack to `1.1.2-rc.1` using the release Compose files, `--no-build` and the exact GHCR versions. Preflight accepted the 175,187-byte Standard backup before and after the upgrade. Both services became healthy. The two volume identities, administrator, disabled account, cluster, and 19-entry migration ledger persisted. The RC controller ran as `10001:10001`. |
| Packaged container, amd64 | **Pass under CPU emulation.** Ran the published amd64 platform digest in a disposable Compose project. Both services were healthy. Docker reported `linux/amd64` and `10001:10001`, and initial setup, login, About, and update awareness passed. |
| Portainer Git stack | **Pass.** Portainer CE 2.45.4 used `refs/tags/v1.1.2-rc.1`, `compose.yaml`, an explicit RC image version and stack environment variables on Docker Standalone. Both containers became healthy. Git redeploy with image re-pull kept both named-volume identities, login and persisted data. The tests exercised Portainer's stack API. [Portainer stack guide](../getting-started/portainer.md) |
| Published RC update awareness before restore | **Pass.** Clean native and Docker projects reported `1.1.2-rc.1`, the exact full build identity, and stable `1.1.1` as the latest stable release. The application classified the prerelease as `development` and required a backup for updates. |
| Real AdGuard Home supported baseline | **Pass.** The installed RC observed official `v0.107.78` and `v0.107.79` images on independent plain DNS ports 5353 and 5354. A wildcard override passed validation, exact revision comparison still showed the bind-address change, and deployment succeeded with a verification snapshot for each node. An extra interface appeared in the wildcard node's observation without open drift. Atlas-triggered and direct UDP/TCP probes passed. Both nodes kept answering DNS with the controller stopped. |
| Real AdGuard Home v1 status and inventory | **Pass for the exercised capabilities.** Official `v1.0.0` and `v1.1.0-b.1` images authenticated on the legacy control API, identified their running versions, and produced schema-v2 observations with their configured plain DNS ports. [v1.0.0](https://github.com/AdguardTeam/AdGuardHome/releases/tag/v1.0.0) · [v1.1.0-b.1](https://github.com/AdguardTeam/AdGuardHome/releases/tag/v1.1.0-b.1) |

### Offline recovery

**Partial pass with a release blocker.** The published arm64 native candidate
created and preflighted a 167,508-byte Full backup. With the controller stopped,
its shipped backup command restored the archive into a new database with zero
public tables. The source database and verified archive were retained. The
recovered key had mode `0600`, and the migration ledger still contained all 19
entries. The fixture reached readiness in two seconds from service stop, with
the same candidate version and schema v2 configuration.

The restored administrator logged in with TOTP and had ten recovery codes
remaining. The disabled account persisted, and the pre-restore session was
rejected. The restored controller decrypted both node credentials and obtained
fresh observations. Manual reconciliation, the draft, active and archived
revisions, deployment and per-node verification results, lifecycle settings,
onboarding, runtime settings and audit records persisted. The HTTPS webhook
retained its masked destination and categories and delivered a new test event.

The restored Full backup contained all 18 Statistics snapshots, 24 Query Log
events, six DNS probe results, eight HA events and three webhook deliveries
counted at backup time. After restart, Statistics poll records increased from
18 to 24 and Query Log records from 24 to 96. Session, MFA challenge and
release-cache data are excluded by the backup format. Guided-upgrade history
and production-volume recovery timing were unavailable in this fixture.
[Post-restore verification](../operations/backup-and-restore.md#post-restore-verification)

**Update awareness fails after restore.** Authenticated `GET /api/v1/system/update`
and `POST /api/v1/system/update/check` both returned HTTP 500 with
`INTERNAL_ERROR`. The unchanged source database contained one
`controller_release_cache` row. The restored database contained zero.
`pg_dump` excludes cache data, migration `000013` seeds the singleton, and
the restored migration ledger prevents that migration from running again.
The refresh uses `UPDATE ... WHERE singleton`, which affects zero rows, then
reads the missing row. Restoring a usable cache and covering both endpoints in
the offline restore test remain required before promotion.
[Backup exclusions](../../internal/backup/archive.go) · [Cache migration](../../migrations/000013_release_0_9_productisation.up.sql) · [Cache storage](../../internal/database/controller_updates.go) · [Refresh flow](../../internal/updates/service.go)

### Browser and device coverage

Reused the Phase E1 packaged Chromium evidence. Firefox ESR 153.8.0 passed
administrator setup, login over the fixture HTTPS origin, Secure and HttpOnly
session attributes, exact About metadata, Light/Dark/System preferences,
narrow-viewport drawer Escape and focus restoration, and the standalone
manifest and Apple icon link checks on the published candidate.

Safari browser behavior was unavailable because Safari WebDriver was disabled
on the host. Physical Android and iOS installation checks were unavailable
without configured test devices. The recovery results and worker observations
cover the two-node fixture. Sustained production-load performance, recovery at
production data volumes and production reverse-proxy HSTS remain unverified.

## RC2 local remediation qualification

Qualification on 2 December 2026 used source commit
`f302de236583000b2331dad3df60094cd6b6acc5` and build time
`2026-12-01T23:03:22Z`. The fresh runtime builds used Node.js 22, Go
1.27.4, and PostgreSQL 17 on Trixie. The Go and frontend builders ran natively
in a disposable arm64 Linux VM. The amd64 runtime package layer and smoke
tests ran under emulation.

| Platform | Local image configuration digest | Original three CVEs |
| --- | --- | --- |
| `linux/amd64` | `sha256:27f90f409153e300dab6e0ffc639f2fa537fc105debe9c33879970976cc50ca5` | Zero matches |
| `linux/arm64` | `sha256:772c79e7d1a1743f66ad31f699a58a4240b73818898e96ec70c916d738259c47` | Zero matches |

The installed versions of all seven affected packages meet Debian's Trixie
fixes. Both images passed checks of OCI source metadata, UID/GID `10001:10001`,
PostgreSQL 17.12 backup tools, frontend serving, and controller health with a
read-only root filesystem. The unfiltered scan results and the separate
Bookworm database review are in the
[security remediation record](../security/1.1.2-remediation.md#rc2-container-remediation).

### Offline release-cache recovery

Migration `000013` creates the cache table and initially seeds its singleton.
The offline backup deliberately omits the cache data, so the restore carries
the migration ledger and leaves the table empty. The repository now treats
`pgx.ErrNoRows` as a cache miss and uses one `INSERT ... ON CONFLICT` statement
to populate or refresh the singleton. Database failures propagate through the
existing internal error response. Upstream GitHub failures retain their status
codes and 15-minute freshness window. A successful check keeps the six-hour
window. Version 1 of the backup format and the `000019` migration ledger apply.

| Backup profile | Offline verification through the packaged CLI |
| --- | --- |
| Standard | The published RC1 arm64 backup executable created the archive after the source controller stopped. RC2 arm64 preflighted and restored it into an empty PostgreSQL 17.12 Bookworm database. Authenticated GET then POST both returned HTTP 200 and stable version `1.1.1`. |
| Full | The RC2 arm64 backup executable created the archive offline. RC2 amd64 preflighted and restored it into a different empty PostgreSQL 17.12 Bookworm database. Authenticated POST then GET both returned HTTP 200 and stable version `1.1.1`. |

Both restores kept the administrator and all 19 migration entries, omitted
sessions and release-cache data, wrote a matching key with mode `0600`, and
recorded a restore audit event. The first enabled check recreated exactly one
row. The source cache retained its row. Automated PostgreSQL regressions also
covered a cold cache with GitHub unavailable or rate-limited, successful
repopulation, the fresh cache and forced refresh paths, and restored disabled
checks. Eight concurrent cache writes converged on the singleton. Service
tests cover propagation of database read, settings, and write failures.

### Release publication integrity

The previous manual workflow called `gh release create` without a target. For
a missing tag, GitHub CLI uses the default branch, so the tag could identify a
different commit from the artifacts. The workflow now validates the checked-out
commit and resolves existing remote tags to their commit, including annotated
tags. For a manual run with a missing tag, a create-only Git references call
binds the tag to the build commit. Release creation requires the verified tag.
[GitHub CLI tag behavior](https://cli.github.com/manual/gh_release_create)

The local workflow rehearsal passed 18 cases with mocked GitHub and registry
commands. These included non-default branch dispatch, mismatches and lookup
failures, a tag-creation conflict, the tagged path, exact GitHub Release and
image protections, and stable versus prerelease image tags. A read-only
remote check resolved the published RC1 annotated tag to
`12cb97a41ab14a609b38426c9b334a4b3a9a1020`.

### Regression and release gates

- Formatting, documentation validation, lint, backend regressions, and all
  23 PostgreSQL integration tests passed. The frontend suite passed 310
  tests across 54 files. Type checking and the production build passed.
- The full PostgreSQL-backed race suite passed on the final source commit.
  The 3 GiB guest exhausted memory during earlier attempts. The successful
  rerun used a 4.5 GiB guest and serial package execution.
- Production and full npm audits and verbose govulncheck 1.10.0 reported
  zero findings for the audited frontend and Linux amd64 and arm64 Atlas
  code. `go mod verify` and `go mod tidy -diff` passed.
- Both native archives passed all six release checksum checks. All eight
  binaries were static Linux builds for their declared architecture and
  reported Go 1.27.4, the exact source revision, and `vcs.modified=false`.
  The two archives contained identical frontend files. The packaged Compose
  sample pinned the exact build version. Production and development Compose
  validation, workflow lint, and shell syntax checks passed.
- PR #45 and #46 acceptance still applies. Both original contributor
  commits, `b5c79d2` and `82e0aee`, are in the candidate ancestry. The
  non-default port tests, wildcard comparator tests, and PostgreSQL-backed
  wildcard operator workflow passed again. The listener, backup, migration,
  frontend, and Compose implementation files match RC1.

### Raw qualification evidence

The RC2 evidence archive `atlas-dns-1.1.2-rc.2-qualification-evidence-f302de2.tar.gz`
contains the raw scan JSON, package inventories, build metadata, and validation
logs. Its SHA-256 is
`12fae7b9d65946e1ab63e0478066d599699711ca4a247859fae97dd84450612f`.
The preserved RC1 scan archive `atlas-dns-1.1.2-rc.1-scan-evidence.tar.gz`
has SHA-256
`c48333c83fae9d0211b660127b5187195a44de57ef48593d27fda826fc53ff20`.

### RC2 local disposition

The local controller remediation met the RC2 candidate requirements. At that
stage, hosted CI, artefact checks, exact image security review, and published
operator qualification were still open. The official PostgreSQL service
retained the Bookworm volume contract. The maintainer accepted the assessed
residual findings under the [security release gate](../security/security-release-gate.md).

## Maintainer scope validation

The production and development Compose definitions and the CI and Release
workflows match the established RC2 baseline. The release builds and publishes
one Atlas controller image for both architectures. Compose and Portainer pull
that image at the selected Atlas release version and pull the official
`postgres:17-bookworm` image. The database volume still mounts at
`/var/lib/postgresql/data`, and the database port stays private.

On 2 December 2026, an arm64 Compose smoke test reused the qualified local
Trixie controller build with the assessed official Bookworm image. The
frontend, `/health` and `/ready` passed before and after restart, and a data
fixture persisted on the same volume. All 23 integration tests passed on a
fresh disposable official PostgreSQL 17.12 Bookworm service, including
offline restore and concurrent release-cache recovery.

Running the schema-isolated integration fixtures in the initialized smoke
database failed at migration `000010`. The fixtures' search path excluded
`public`, where the smoke deployment had installed `pg_trgm`. The smoke
deployment and the fresh-database integration suite were verified separately.

Workflow lint, shell syntax checks, and 22 simulated release cases passed.
The cases covered RC2 and stable metadata, prerelease image tags, commit
mismatches, annotated tags, create-only tag preparation, and existing-release
and image guards. Documentation validation passed. Previously recorded
multi-architecture builds, scans, and recovery evidence apply to the retained
code and image inputs within the scope recorded above. This review preceded
the hosted RC2 run.

## Historical container trials

The Bookworm derivative cleared the three Debian findings in the local trial.
The maintainer rejected it because maintaining the database image would expand
the project's infrastructure maintenance. The client-only Trixie controller
trial is a candidate for 1.1.3.

The trials on 2 December 2026 used controller source `ec8be56` and a trial
database Dockerfile from the working tree. The controller identified
itself as `1.1.2-rc.local`. Docker Desktop ran Linux arm64 natively and Linux
amd64 under emulation. Tests used fresh disposable Compose projects and
databases, with two cold-volume trials per controller variant.

| Local OCI image | Index digest |
| --- | --- |
| Evaluated Bookworm derivative | `sha256:44d948df5b5ed7a83eb901eb54c54d68510feb3da01cf9004d011c12b0da03c2` |
| Trixie controller | `sha256:d840a9ed1bcf14f79a1021c78794e6a7d540edd9a48e76130cccbd0bc7d5360b` |

| Platform | Database manifest digest | Controller manifest digest |
| --- | --- | --- |
| `linux/amd64` | `sha256:e5dd9a3b14bfbea24f2ff6653ec826ba5b6e8ff4ee92f1d32e17bb7aad5c30e9` | `sha256:c7c4e7026f1923b42bb59cc9684a847f04e2955e261524eda03cd910618d452e` |
| `linux/arm64` | `sha256:0b9ac58337373b3afad46d3bcfbff1f6ef6c265cde65114e85b66d4a571138e3` | `sha256:e05d808dfe4f1b8c6693af9f5a08c6317c3aa907287fe57e2dad9c0ccf32335f` |

Both exports contained SPDX SBOM and SLSA provenance attestations for each
platform. The local check verified the manifest and attestation digests, the
attestation subjects, the expected PostgreSQL base materials, and the match
between the scanned image configurations and the exported platform manifests.
The [security remediation record](../security/1.1.2-remediation.md#local-scan-comparison)
has the same-database scan comparison and advisory dispositions.

| Check | Result |
| --- | --- |
| Bookworm patch contents | The inventories show identical package sets with just the seven target packages upgraded on both architectures. Trivy 0.77.0 reported zero matches for all three blockers. An intentionally raised package version floor failed the build. |
| Cold-volume startup and rollback | Both copies of the PostgreSQL 17.12 volume started under the patched service at `/var/lib/postgresql/data`. Stored and actual default `en_US.utf8` collation versions matched at `2.36`. The named `en-US` ICU collation matched at `153.120`. Both indexes returned identical ordered text results. The prior digest restarted on each retained source volume. |
| Compose readiness and recovery | `/health`, `/ready`, frontend serving, and administrator login passed. The packaged CLI created, preflighted, and restored Standard and Full encrypted archives into separate empty databases on both architectures. Both kept 19 migrations, the administrator and cluster, the matching `0600` credential key, and the restore audit record. Full retained the HA history fixture and Standard excluded it. Sessions and release-cache rows were excluded from both restores. |
| Client-only trial | The same readiness, administrator login, preflight, Standard and Full recovery, and history checks passed on both architectures using Debian's PostgreSQL 17.12 clients. The trial cleared the two Critical rows in the controller and reduced High matches from 100 to 59. |
| Engineering regression | Backend tests, Go vet and module verification, the backend race suite, and all 23 integration tests against patched Bookworm passed. The frontend passed all 310 tests across 54 files, asset validation, lint, build, and both npm audits. |
| Trial release configuration | The experimental Compose files selected both version-matched images and built both services locally with the development overlay. Workflow lint and nine local cases for the trial workflow passed. |

The archive `atlas-dns-1.1.2-bookworm-local-evidence.tar.gz` includes raw scans,
Debian tracker dispositions, inventories, attestations, and validation logs.
Its SHA-256 is `3362f23c83de5b13bcb00596cb1107e4805fc59bc6312a8452bfd58513ce563f`.

## Final RC2 acceptance

RC2 was accepted for stable promotion on 2 December 2026. GitHub published
`v1.1.2-rc.2` as a prerelease and reported successful CI and Release runs for
that tag. The local RC2 qualification above records the listener
regressions, the recovery fix, and the container remediation that supported
promotion.
[RC2 GitHub Release](https://github.com/benchristian88/atlas-dns/releases/tag/v1.1.2-rc.2) ·
[RC2 CI](https://github.com/benchristian88/atlas-dns/actions/runs/46783420625) ·
[RC2 Release run](https://github.com/benchristian88/atlas-dns/actions/runs/46783420451)

The published RC2 and stable tags both resolve to
`9ba36a845094af40c5cf06bc2d5aea71e0fb168e`. PR #50 merged that commit into
`main` at `bc88b311d61574282e6a1829bf8c763fb56bab0f` with an identical
source tree. Local `dev` and `origin/dev` matched the tagged commit at the
start of closeout.
[Source commit](https://github.com/benchristian88/atlas-dns/commit/9ba36a845094af40c5cf06bc2d5aea71e0fb168e) ·
[PR #50](https://github.com/benchristian88/atlas-dns/pull/50)

## Stable release closeout

GitHub published stable `v1.1.2` at `2026-12-02T02:11:15Z`.
Hosted CI and Release succeeded on the stable tag.
[Stable GitHub Release](https://github.com/benchristian88/atlas-dns/releases/tag/v1.1.2) ·
[Stable CI](https://github.com/benchristian88/atlas-dns/actions/runs/46792394580) ·
[Stable Release run](https://github.com/benchristian88/atlas-dns/actions/runs/46792394459)

### Maintainer-confirmed acceptance

- The test Proxmox Docker LXC was upgraded to the published stable release
  and was operating correctly.
- The production native systemd installation was upgraded to the published
  stable release and was operating correctly.
- GitHub Dependabot finished its refresh and the outstanding repository
  security alerts cleared.
- Manual acceptance found no further application defects.

### Published artifact verification

- All seven downloads per release matched the SHA-256 digests in GitHub's
  release metadata. Each published checksum file verified all six entries
  covering both native archives, the Compose file, the environment sample,
  the systemd installer and the licence. Both release samples select their
  exact build version. Both Compose files use the official Bookworm database
  service with the existing `postgres-data` mount.
  [Stable checksums](https://github.com/benchristian88/atlas-dns/releases/download/v1.1.2/checksums.txt) ·
  [RC2 checksums](https://github.com/benchristian88/atlas-dns/releases/download/v1.1.2-rc.2/checksums.txt)
- Both releases bundle four statically linked Linux executables per
  architecture, matching frontend assets, the systemd unit, README and
  licence. All executables report Go 1.27.4, the tagged source commit and
  `vcs.modified=false`. The controller and backup binaries carry the
  release version and UTC build time. The stable build time is
  `2026-12-02T02:06:05Z`. The RC2 build time is `2026-12-02T00:59:15Z`.
- Anonymous GHCR requests verified the raw index, platform manifest, config,
  and attestation digests for `linux/amd64` and `linux/arm64` on both tags.
  The OCI configurations report the matching release version, commit and build
  time and specify user `10001:10001`. The unsigned SPDX SBOM and SLSA
  provenance statements name their respective platform manifest digests.
  Provenance build arguments match the release identities. The `1`, `1.1`,
  and `latest` aliases resolved to the stable index at closeout.
  [GHCR package](https://github.com/benchristian88/atlas-dns/pkgs/container/atlas-dns)

| GHCR reference | OCI index digest |
| --- | --- |
| `1.1.2` | `sha256:748bab6edd51925a533fef32f3af68a0272aec7f172bb8e1878fe9941b3d9141` |
| `1.1.2-rc.2` | `sha256:4b9e927bbdf46235164f2e3f91f13dd60c98d46e8c148598af38bb621584ea85` |

### Checks without final-build evidence

| Check | Recorded coverage and limits |
| --- | --- |
| Build-only rehearsal and pre-promotion alias state | The tagged RC2 CI and publishing runs succeeded. A separate hosted RC2 build-only rehearsal and the stable alias digests immediately after RC2 publication are unverified. The recorded rehearsal and historical alias check apply to RC1. |
| Image and dependency security | The published controller metadata and SBOMs were verified. Fresh vulnerability scans of the exact published controller images, full anonymous layer pulls, and the database digests in the accepted stable deployments are unverified. Individual Dependabot alert histories were unavailable to the public check. [Security closeout](../security/1.1.2-remediation.md#stable-release-closeout) |
| Clean install, restart, and redeploy | The published RC1 evidence covers the clean-host installer, Docker and Portainer, with emulated amd64 checks where recorded. The checksum-rejection test used a local RC. The two stable upgrades are maintainer-confirmed. Repeating those clean-install and redeploy checks on RC2 or stable is unverified. |
| Baseline upgrades, recovery, and update checks | Prior baseline upgrades and RC1 packaged recovery are recorded above. Local RC2 Standard and Full restore checks verified cache recovery, ledger `000019`, and schema v2. A separate exact-build replay of all baselines, full recovery, and manual update-awareness checks on RC2 or stable is unverified. |
| Node, browser, and workload coverage | Phase D2 and published RC1 record listener and real-node results. Historical browser checks cover Chromium and Firefox ESR. Separate final-build checks of those workflows, Safari, physical Android/iOS installation, and sustained production-load and recovery timing remain unverified. |
