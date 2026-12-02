# Atlas DNS Controller 1.x Upgrade and Migration Policy

Release 1.0.0 is the clean stable baseline. There is no supported in-place
upgrade or backup-restore guarantee from the pre-1.0 product.

## Database migrations

- The immutable `000001`–`000014` chain shipped in v1.0.0 is the physical clean
  bootstrap and checksum ledger for the supported baseline. It is retained even
  though its filenames describe pre-1.0 development milestones.
- Released migrations are immutable and append-only.
- The embedded runner applies pending migrations in numeric order inside the
  migration's defined transaction boundary and records name, checksum, and UTC
  application time.
- Startup fails readiness rather than serving a partially migrated schema.
- A migration checksum mismatch fails closed.
- Schema downgrade is not generally supported. A down migration in source is a
  development aid unless release notes explicitly authorize it for rollback.
- Schema-neutral patch releases do not add empty migrations. Release 1.0.1 uses
  the v1.0.0 schema unchanged; Release 1.0.2 appends `000015` for notification
  delivery diagnostics and history indexing. Release 1.1 appends the complete
  `000016` through `000019` set:
  - `000016_release_1_1_onboarding` adds canonical onboarding acknowledgement
    and completion state, persisted runtime monitoring fields for the one-time
    legacy environment seed, and explicit notification category subscriptions.
  - `000017_release_1_1_runtime_policy_history` completes the typed runtime
    settings, exact-event notification policy, and Operational History
    retention model.
  - `000018_release_1_1_audit_keyset` adds the
    `(created_at DESC, id DESC)` index used for stable Audit Log keyset/cursor
    pagination without rewriting audit rows.
  - `000019_release_1_1_totp_mfa` adds encrypted per-user TOTP state, hashed
    one-time recovery codes, and short-lived server-side MFA challenges;
    existing users remain unchanged until they enable MFA.

The supported direct release handoff is `v1.0.2 → v1.1.0`. This does not
redefine the historical physical database baseline: a fresh v1.1.0 installation
replays the full embedded `000001` through `000019` chain, while a supported
v1.0.2 database retains its verified `000001` through `000015` ledger and
applies only pending migrations `000016` through `000019`. Existing migration
names and checksums remain authoritative; migrations must not be edited,
squashed, deleted, or renumbered.

The `v1.1.0 → v1.1.1` and `v1.1.1 → v1.1.2` upgrades retain the `000019`
ledger, canonical configuration schema v2, and backup format v1. Create and
preflight a backup and preserve runtime settings for each update. See the
[1.1.1 release notes](release-1.1.1.md) and
[1.1.2 release notes](release-1.1.2.md).

## Supported 1.x upgrade flow

```text
review release notes
→ create and preflight compatible backup
→ preserve runtime environment
→ install/pull exact new artefact
→ apply ordered migrations
→ verify readiness, version, nodes and workers
```

Release notes identify database, configuration, environment, API, and backup
compatibility changes. Operators must not skip a required intermediate version
when release notes specify one.

## Configuration and API stability

Documented bootstrap variables and `/api/v1` are stable 1.x interfaces. Normal
runtime product settings moved to PostgreSQL in 1.1 after a one-time legacy
environment seed. A rename
or removal normally receives a documented replacement and at least one
minor-release deprecation window where practical. Secrets never gain insecure
compatibility aliases. Database identifiers and undocumented browser-local
state are not public interfaces.

## Backup compatibility

Atlas backup format v1 is accepted only when its Atlas application identity,
format, application version, and database schema are compatible with the target.
A later 1.x release must either restore a supported earlier 1.x backup or state
the required intermediate recovery path before release. Future application or
schema backups fail closed on older targets.

Rollback after a migration normally means restoring the pre-upgrade backup into
a new empty database and reinstalling the matching exact artefact. Replacing
only the binary/image against a newer schema is unsupported.
