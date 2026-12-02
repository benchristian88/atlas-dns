# Roadmap

This roadmap records direction after the stable 1.0 baseline. It is not a
release promise. Completed chronology belongs in
[CHANGELOG.md](../../CHANGELOG.md), and historical plans remain in the
[pre-1.0 archive](../archive/pre-1.0/README.md).

## Current focus

- Maintain the supported 1.x upgrade, migration, backup, and configuration
  contracts.
- Expand real-world compatibility evidence without overstating untested
  AdGuard Home, browser, operating-system, or deployment combinations.
- Address security, reliability, accessibility, and performance defects found
  by operators.
- Keep installation artifacts reproducible and independent of build toolchains
  on production hosts.

## Deferred maintenance after 1.1.2

These are maintenance candidates. Scheduling and release scope remain open.

- Evaluate the client-only Debian 13 Trixie controller runtime for 1.1.3,
  including the backup and restore tools against the official database service.
  [Container trial results](../engineering/release-1.1.2-qualification.md#historical-container-trials)
- Plan a PostgreSQL Bookworm-to-Trixie transition. Check glibc and ICU
  collation versions and persistent-volume compatibility, and rehearse logical
  restore and rollback with a retained Bookworm volume.
  [Volume compatibility evidence](../security/1.1.2-remediation.md#postgresql-service-and-volume-compatibility)
- Investigate the intermittent General Settings keyboard interaction test
  observed in hosted pull request CI.
  [General Settings frontend tests](../../web/src/features/general/GeneralSettingsPage.test.tsx)
- Continue monitoring official upstream container security updates and
  reassess the recorded findings when upstream images are refreshed.
  [Upstream risk disposition](../security/1.1.2-remediation.md#maintainer-risk-acceptance-for-bookworm)

## Evidence-triggered work

### Optional local Query Log forwarder

Native AdGuard Home API polling remains the standard collection path. A local
forwarder will be considered only if measured production evidence shows
unacceptable loss from node-local retention, polling latency, or event identity
ambiguity and the operational/security cost is justified. Any implementation
requires a new ADR, threat model, credentials/spool/upgrade design,
compatibility plan, and explicit opt-in migration. No release is assigned.

## Uncommitted topics

- OIDC and finer-grained roles.
- Controller high availability.
- More deployment strategies and maintenance scheduling.
- Automatic backup destinations and signed release artifacts.
- Broader platform packaging and compatibility ranges.

Prioritisation requires operator evidence, security analysis, and an explicit
scope decision. The [feature catalogue](../reference/features.md) is the
authority for what exists today.
