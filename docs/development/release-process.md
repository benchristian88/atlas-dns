# Release Process

This is the repeatable process for stable 1.x releases. Feature work stops
before release preparation; only blocker fixes, compatibility work,
documentation, and release engineering enter the candidate.

## Version identities

Release tags include the `v` prefix, while build versions and release output
directories do not. The reusable forms are `vX.Y.Z-rc.N` / `X.Y.Z-rc.N` for a
release candidate and `vX.Y.Z` / `X.Y.Z` for a final release. For the current
release, development builds report `1.1.2-dev`. The next candidate uses
`v1.1.2-rc.2` for the tag and `1.1.2-rc.2` for artefacts. The final tag is
`v1.1.2` after qualification.

Go 1.27.4 is the minimum build version and the compiler/runtime pinned in CI,
the release workflow, and the Docker builder. Native scripts use the same
minimum through module-aware toolchain selection. Check `go version` and
`go version -m` on release binaries during qualification.

## Candidate gate

1. Select a semantic candidate version such as `X.Y.Z-rc.1` and freeze scope.
2. Update the changelog, compatibility matrix, support policy, upgrade notes,
   and any schema/API documentation affected by the release.
3. Run formatting, lint, full Go tests and race tests, frontend unit/Axe/assets/
   type/lint/build checks, integration tests, full and production-only npm
   audits, Go module verification, verbose `govulncheck`, and documentation
   link/identity checks. Record advisory dispositions in the
   [security release gate](../security/security-release-gate.md).
4. Review migrations as append-only, replay the full chain into a clean empty
   database, and exercise every supported prior-release upgrade baseline.
5. Create and preflight a branded backup, restore it offline into a new empty
   database, and verify the recovery checklist.
6. Exercise authentication, CSRF, authorization, last-admin protection, secrets,
   webhook/lifecycle operations, audit, error/log redaction, and update
   boundaries.
7. Validate desktop/mobile Light/Dark/System behavior, keyboard/focus/dialog
   access, representative supported browsers, and PWA/iOS install metadata.
8. Generate the candidate artifacts and install them on clean Docker and Debian
   targets without Go, Node.js, npm, or a source checkout.
9. Record real AdGuard Home compatibility, database/runtime versions,
   performance observations, known limitations, and all unavailable external
   gates without reporting them as passes.

## Local artifact assembly

Use an unused versioned output directory:

```bash
ATLAS_DNS_VERSION=X.Y.Z-rc.1 scripts/release-artifacts.sh
```

The script produces self-contained Linux amd64 and arm64 archives, production
Compose and environment inputs, the native installer, BUSL-1.1 terms, and
`checksums.txt`. The packaged environment sample pins the exact build version.
Each native archive contains all four commands, the exact
frontend assets, systemd unit, README, and license. If `syft` is available, an
SPDX JSON SBOM is added. Existing output is never overwritten.

## GitHub Actions

`.github/workflows/release.yml` accepts `v*` tags and manual version builds. A
tag supplies the version and always publishes; a manual run uses its version
input and explicit publish choice. The workflow removes an optional leading
`v`, validates the version, and injects that resolved version, the Git commit,
and the UTC build time into native binaries and the OCI image. It reruns its
required repository gates, assembles and uploads native archives and checksums,
and builds the same `linux/amd64` and `linux/arm64` image. A publish-enabled run
uses the repository `GITHUB_TOKEN` to create `vX.Y.Z` or `vX.Y.Z-rc.N` as the
GitHub Release and publish the linked GHCR package; no personal access token is
required.

Before building a publish-enabled image, the workflow verifies that an
existing remote tag resolves to the checked-out commit, including annotated
tags. It checks again before creating the GitHub Release. A branch dispatch
creates a missing tag at that exact commit with the Git references API. A
tag-triggered run requires the existing remote tag. The image build pulls
fresh base images and reruns package upgrades in each Trixie stage.
The builders run on the build host's architecture. Go cross-compiles for
each target, and each runtime installs packages for its own architecture.

Stable `vX.Y.Z` publishes image tags `X.Y.Z`, `X.Y`, `X`, and `latest`.
Prereleases such as `vX.Y.Z-rc.N` publish only their exact version tag and never
move `latest`. The workflow refuses to replace an existing exact GitHub Release
or image tag. Operators should pin exact versions.

Third-party actions are pinned to commit SHAs. Workflow permissions are
read-only by default and elevated only in the publishing job to `contents: write`
and `packages: write`. Buildx provenance and SBOM attestations are enabled for
published images.

## External release validation

Before final `vX.Y.Z`, publish and install at least one `vX.Y.Z-rc.N` release
candidate. Verify:

- both native archive checksums and runtime contents;
- anonymous pulls and the amd64/arm64 manifest from GHCR;
- production `compose.yaml` pulls instead of builds;
- Docker Compose and Portainer Stack health/persistence/redeploy behavior;
- the Debian/systemd installer downloads and verifies the archive;
- version/build metadata and update awareness;
- clean install, restart, backup, restore, and supported upgrade behavior.

GitHub may require the repository owner to make the first GHCR package public
and confirm its repository association. That one-time setting is an explicit
external gate; anonymous pull must be retested afterwards.

## v1.1.2 qualification

Use the [1.1.2 release notes](../operations/release-1.1.2.md) for product
changes, the [remediation record](../security/1.1.2-remediation.md) for advisory
dispositions, and the
[qualification record](../engineering/release-1.1.2-qualification.md) for
Phase D2 live acceptance and Phase E1 results. Record further results against
the exact commit, build version, and platform under test.

### Maintainer checklist

- [ ] Review the RC2 tip and obtain green hosted CI on that exact commit.
  Run the Release workflow with `version=1.1.2-rc.2` and
  `publish=false` for a build rehearsal. Check both Linux archives, checksum
  entries, and Go 1.27.4 build metadata for all four commands in each archive.
  Verify the controller version, commit and build time. Confirm the
  multi-platform controller build. Record the official Bookworm digest used
  in Compose qualification and check it against the
  [maintainer risk acceptance](../security/1.1.2-remediation.md#maintainer-risk-acceptance-for-bookworm).
- [ ] Tag the reviewed commit `v1.1.2-rc.2` and push that tag to trigger
  Release. Verify the GitHub prerelease, notes, and downloads. Confirm the
  exact GHCR prerelease tag pulls anonymously and its manifest contains
  `linux/amd64` and `linux/arm64`. Review SBOM and provenance attestations
  against the published image digest. Check the stable image tags still
  resolve to their prior digests.
- [ ] Install the published candidate in clean Docker Compose, Portainer,
  and Debian 13/systemd environments. Set `ATLAS_DNS_VERSION=1.1.2-rc.2`
  and select `v1.1.2-rc.2` in Portainer Git mode. Verify pull-only Compose,
  installer download and checksum enforcement, service health, metadata,
  persistence, restart, and redeploy. Use packaged artefacts on amd64 and
  arm64 without installing build tools.
- [ ] Exercise the supported upgrade baselines and the packaged `v1.1.1 →
  v1.1.2-rc.2` upgrade with existing state. Back up and preflight before
  updating, verify the `000019` ledger and schema v2, and restore a verified
  backup offline into a new empty database. Complete the
  [recovery checks](../operations/backup-and-restore.md#post-restore-verification).
- [ ] Complete the remaining security, real AdGuard Home version and listener,
  browser/PWA, worker, and performance checks from the candidate gate. Verify
  non-standard port and wildcard behaviour on the installed candidate against
  the recorded Phase D2 results.
- [ ] After all required gates pass, promote the reviewed candidate commit
  with the `v1.1.2` tag. Qualify a new candidate if release-blocking fixes
  change the commit. Recheck stable assets, checksums, docs, anonymous GHCR
  pulls, architecture manifest, attestations, stable tags, Compose, installer,
  and update awareness after publication. Confirm security fixes are on the
  repository default branch and verify Dependabot alerts #1–#6 close after
  GitHub rescans. Check the disposition of any alert for GHSA-37g9-w4hg-h9qr
  and investigate any release-related alert that remains open.

## v1.1.1 qualification

The v1.1.1 candidate inherits the v1.1 database/runtime and security boundaries.
The `v1.1.0 → v1.1.1` update adds no migrations and keeps canonical schema v2.
Run the standard repository gates and verify plain/encrypted listener observation
and import, v1 prerelease/stable compatibility, Query Log and exact Statistics,
invalid-response rejection, and unknown future-major failure. Live v0.107.79
encrypted-DNS observation/import and simultaneous HTTPS/IP-managed node
operation are validated. Real AdGuard v1 beta/stable nodes and packaged/container
installations remain external release gates.
See [v1.1.1 release notes](../operations/release-1.1.1.md).

## v1.1.0 qualification baseline

Before final `v1.1.0`, the candidate evidence must include repository regression
and PostgreSQL-backed integration; a fresh database migration through `000019`;
the supported `v1.0.2 → v1.1.0` upgrade applying pending migrations
`000016` through `000019`; encrypted backup/preflight/empty-database restore;
security, authentication, and MFA regression; and native archive, checksum,
version metadata, and image validation. Retained schema-1 records must remain a
read-only, non-deployable conversion boundary; all authoring and deployment
remain schema v2.

Manual qualification remains required on the supported LXC/device or
production-like host paths, including real AdGuard Home v0.107.78 and v0.107.79
nodes, representative browser/PWA devices, webhook delivery, and relevant
failure/outage behavior. Record unavailable external gates as unavailable, not
as passes.

## Final release

Promote the reviewed candidate commit without additional feature changes.
Create the final tag only when every required automated and external gate is
recorded. After publication, verify the GitHub Release assets and checksums,
public GHCR visibility/manifest/tags, production Compose pull, installer
download, source/docs links, and update-awareness response.

Database migrations are forward-only. A binary-only downgrade after migration
is unsupported unless that release's notes explicitly prove otherwise. Always
create and preflight a backup before updating; recovery restores into a new
empty database.

Post-release work is issue triage, regression/security fixes, and documented
patch guidance. Support scope is defined by the current compatibility and
support policies, with no implied SLA.
