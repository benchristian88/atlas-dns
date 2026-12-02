# Security Release Gate

Run this gate for every Atlas DNS Controller release. Block publication when an
automated gate fails, required evidence is missing, or a release-blocking
security property remains unresolved. Confirmed, materially exploitable
Critical or High vulnerabilities affecting supported Atlas deployments block
publication regardless of where the vulnerability originates.

## Finding dispositions

Assess material exploitability using the affected component, how Atlas and its
services use it, the access an attacker needs, and the resulting impact. Apply
the documented deployment assumptions. Exposure on a trusted local network
still includes compromised clients and local access.

1. **Atlas application code and direct dependencies.** Remediate actionable
   findings in source or through the normal dependency build. Verify the fix in
   the candidate and retain the application and dependency audit results.
2. **Atlas-maintained runtime image.** Review the installed package and binary
   versions and the production paths that use them. Apply available fixes for
   actionable findings and verify the resulting controller image.
3. **Official upstream infrastructure images.** Record the upstream image
   digest, affected package, supported deployment exposure, and vendor patch
   status. Scanner severity or a vendor fix awaiting an official image rebuild
   is insufficient on its own to block publication. Track the official refresh
   and evaluate material impact on Atlas deployments.
4. **Confirmed non-applicability and scanner false positives.** Record the
   evidence for each affected image, architecture and package. Use source scope,
   inventory, linkage, or the verified execution path to support the decision.
   Retain the unfiltered scanner output.
5. **Residual upstream risk.** Obtain explicit maintainer acceptance for the
   assessed findings and deployment context. Record the advisory IDs, package
   versions and image digests, assumptions, remaining exposure, patch status,
   and operator actions. Reopen the disposition when a finding, image digest,
   deployment assumption, or reachability assessment changes.

## Automated release gates

- [x] Go formatting and documentation links are valid.
  Evidence: `make fmt-check`, `make docs-check`.
- [x] Backend, migration, frontend, and race tests pass.
  Evidence: `make test`, `make test-race`, and `make test-integration` with a
  disposable PostgreSQL database.
- [x] Go code and dependency graph pass static/vulnerability checks.
  Evidence: `go vet ./...`, `go mod verify`, and
  `govulncheck -show verbose ./...` with the `v1.10.0` scanner pinned in CI and
  release workflows.
- [x] Production frontend dependencies have no known npm vulnerability.
  Evidence: `npm audit --omit=dev` in CI and release workflows.
- [x] The complete frontend dependency tree, including development packages,
  passes `npm audit --include=dev` in CI and release workflows.
- [x] Every protected API route rejects an unauthenticated direct HTTP request.
  Evidence: `TestProtectedRouteInventoryRequiresAuthentication`.
- [x] Missing, tampered, and expired sessions are rejected.
  Evidence: `TestSessionBoundaryRejectsMissingTamperedAndExpiredTokens`.
- [x] Protected mutations require CSRF and reject privileged over-posting.
  Evidence: `TestMutationBoundaryRejectsCSRFAndMassAssignment` and feature HTTP
  handler suites.
- [x] Administrator-only endpoints use server-derived roles.
  Evidence: `TestUserAdministrationRequiresServerSideAdministratorAndCSRF` and
  `TestControlPlaneLifecycleRoutesRequireAdministratorAndCSRF`.
- [x] Self-service password change uses authenticated identity and current
  session, verifies the current credential, and never accepts a target user ID.
  Evidence: `TestChangeOwnPasswordVerifiesCurrentCredentialAndKeepsCurrentSession`
  and `TestOwnPasswordChangeUsesAuthenticatedIdentityAndCurrentSession`.
- [x] Setup is one-time and credentials never appear in normal node/audit API
  responses or database ciphertext.
  Evidence: integration `TestRelease01OperatorWorkflow`,
  `TestCredentialCipherRoundTripAndNodeBinding`, and
  `TestProductisationRoutesRejectUnauthenticatedRequests`.
- [x] Node URLs are HTTP(S)-only, plaintext HTTP is explicit, TLS remains
  verified, redirects are refused, and status bodies are bounded.
  Evidence: `TestNormaliseNodeURL`, `TestProbeSeparatesAuthenticationAndTLSFailures`,
  `TestProbeSupportsCustomCA`, `TestProbeRejectsRedirects`, and
  `TestProbeRejectsOversizedStatusResponse`.
- [x] Published configuration and deployment use server-side revision/target
  state, validate all nodes before mutation, and activate only after read-back.
  Evidence: `TestExecutorValidatesEveryTargetBeforeMutation`,
  `TestExecutorDeploysSequentiallyAndActivatesAfterReadBack`, control-plane
  lifecycle tests, and integration `TestRelease03AuthoritativeConfigurationWorkflow`.
- [x] Drift adoption is explicit and deployment/operational actions retain
  actor, revision/target, per-node results, and safe audit evidence.
  Evidence: control-plane, reconciliation, operation, and integration suites.
- [x] Production frontend type-check, lint, test, and build pass.
  Evidence: `npm run typecheck`, `npm run lint`, `npm test`, `npm run build`.
- [x] The native controller, migration, backup, and admin commands build for
  Linux amd64 and arm64, and the release archives pass checksum verification.
  Evidence: release workflow `make release-artifacts` plus local cross-builds.

The checkboxes describe required controls, not permanent claims about a future
commit. Review the command output for the exact release candidate before signing
off.

The [1.1.2 remediation record](1.1.2-remediation.md) lists the dependency
changes, advisory dispositions, and local validation for Phase C.

## Manual release checks

- [ ] Review `git diff` and the final commit range for secrets, debug endpoints,
  disabled TLS verification, new public routes, broad permissions, or test-only
  settings in production.
- [ ] Confirm every GitHub Action still points to a reviewed immutable commit in
  its official repository and does not use a deprecated runner runtime.
- [ ] Confirm CI remains `contents: read`; release-only write permissions remain
  scoped to trusted tag/manual triggers and no pull-request secrets are exposed.
- [ ] Confirm current supported status for Go, Node, PostgreSQL, Debian images,
  npm dependencies, and container images using authoritative upstream sources.
- [ ] Review Go release notes between toolchain baselines and triage `npm
  outdated`; do not bundle unrelated major upgrades only for version currency.
- [ ] Review all remaining findings against the exact candidate. Record the
  advisory ID, affected version, reachability, and disposition for each
  finding, including the package and module results from verbose
  `govulncheck` and any lower-severity npm findings.
- [ ] Build and scan the production controller image in the hosted release
  environment. Review its SBOM and provenance and record the controller index
  and platform digests. Scan and record the official PostgreSQL image digest
  used for Compose qualification. Apply the finding dispositions to both
  images and check whether existing acceptance covers the exact upstream digest.
- [ ] Run integration tests against disposable PostgreSQL and fake/controlled
  AdGuard Home versions in the documented compatibility range. Never use live
  DNS infrastructure for adversarial tests.
- [ ] Verify `PUBLIC_BASE_URL` is HTTPS for production, cookies carry `Secure`,
  the trusted proxy sets HSTS where policy requires it, and CORS remains absent
  unless a reviewed same-origin policy changes.
- [ ] Verify a preflighted encrypted backup exists and its passphrase/key files
  have restricted ownership and permissions.
- [ ] Recheck migration checksums and confirm released migrations remain
  append-only.
- [ ] Confirm the release contains no unrelated feature work, especially webhook
  notification history or Operational History pagination in a security-only
  workstream.

## Recommended hardening

- Split migration ownership from a least-privilege runtime PostgreSQL role.
- Add optional operator-configured node/webhook egress CIDR and port policy.
- Add distributed/edge authentication throttling before controller HA.
- Sign native release artifacts and enforce hosted container scanning policy.
- Plan supported LTS/toolchain changes before, rather than at, upstream EOL.
- Periodically restore an encrypted backup into an isolated empty database and
  verify the recovered credential-key file remains protected.
