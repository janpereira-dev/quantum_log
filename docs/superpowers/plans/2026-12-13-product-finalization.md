# Quantum Log Product Finalization Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Leave the current `cmd/qlog` local usage ledger operational and release-ready while preserving the deliberately narrowed product scope.

**Architecture:** Keep `cmd/qlog` routed through `internal/simplecli`, `internal/ingest/codexsession`, `internal/app`, and `internal/storage/sqlite`. Treat the legacy collector/adapters as preserved source only; touch legacy code only to repair a test-proven regression that blocks repository verification. Use regression tests as the contract and finish with release evidence rather than inferred claims.

**Tech Stack:** Go 1.26.0 / toolchain 1.26.10, modernc.org/sqlite, PowerShell and POSIX smoke scripts, Go tests, vet, race detector when available.

**Spec:** `docs/superpowers/specs/2026-12-13-product-finalization-design.md`

## Global Constraints

- The default product is an on-demand local Codex usage ledger with `import`, `report`, `export`, and explicit `migrate` only.
- The ledger remains authoritative, append-only, local-first, offline-capable, privacy-by-default, telemetry-optional, and low-resource.
- Prompts, responses, tool arguments/results, secrets, source file content, and source paths in aggregate exports must not be retained.
- Usage samples are not actual model-call counts; unavailable costs remain unavailable.
- The simple ledger remains separate from the historical ledger; no automatic migration or reinterpretation is allowed.
- Existing source session files and existing user data must remain unchanged.
- No services, startup registration, hooks, agent configuration, MCP server, or realtime capture may be added to the current runtime.
- Changes to Go files must be formatted; focused regression tests and required repository checks must be run and reported.

## Review Focus

- A malformed, truncated, or oversized session line must fail or stop safely without corrupting committed evidence; pin this in `internal/ingest/codexsession/import_test.go`.
- A replay, counter reset, forked session, or overlapping snapshot must never inflate totals; pin this in the existing importer/checkpoint regression tests.
- A report/export on an existing ledger must not migrate or mutate it; pin this in `internal/simplecli/cli_test.go` and `internal/app/service_test.go`.
- A path containing spaces, non-ASCII characters, quotes, `#`, or `%` must not escape its intended trust/isolation boundary; pin this in the launcher and storage path tests.
- A legacy adapter test failure must be repaired without changing the current product boundary or weakening security assertions; pin this in `internal/adapters/vscode_launcher_test.go`.

---

### Task 1: Establish audit baseline and isolate the repository blocker

**Files:**
- Modify: `docs/superpowers/plans/2026-12-13-product-finalization.md` only if evidence changes the task boundaries.
- Test: existing current-product and full-suite packages.

**Interfaces:**
- Consumes: approved design in `docs/superpowers/specs/2026-12-13-product-finalization-design.md`.
- Produces: a concrete list of verified defects, unverified gates, and exact tests to change; no production behavior change.

- [ ] **Step 1: Run the focused baseline**

Run:
```bash
go test -count=1 ./internal/simplecli ./internal/ingest/codexsession
go vet ./...
```
Expected: focused product tests pass; vet exits 0.

- [ ] **Step 2: Reproduce the repository-wide failure**

Run:
```bash
go test -count=1 ./...
```
Expected: record the failing test name, package, platform assumptions, and exact assertion. Do not mask it with a skip or change the assertion before understanding the cause.

- [ ] **Step 3: Inspect the failing launcher contract**

Trace `TestVSCodePowerShellLauncherScopesTrustAndFailsClosedWithoutCA` through `internal/adapters/vscode_launcher_test.go`, `internal/adapters/vscode_launcher.go`, and path helpers. Determine whether the failure is implementation, platform/path quoting, or a stale test expectation. Record the evidence in the task notes before editing.

---

### Task 2: Repair the PowerShell launcher regression without weakening trust boundaries

**Files:**
- Modify: `internal/adapters/vscode_launcher.go` or the narrow path/helper file identified in Task 1.
- Test: `internal/adapters/vscode_launcher_test.go`.

**Interfaces:**
- Consumes: the existing `vscodeLauncherSource(paths, windows)` contract and the generated environment variable contract.
- Produces: a Windows launcher that preserves parent environment values, scopes qlog credentials/TLS settings to the child, handles the tested non-ASCII/quote path, and fails closed when the CA is missing.

- [ ] **Step 1: Add or sharpen one failing regression assertion**

Use the existing test and, if needed, add one minimal assertion for the exact path/value that is lost. The test must continue to assert all of these: qlog token headers, trace certificate path, loopback endpoint, `NODE_TLS_REJECT_UNAUTHORIZED=1`, parent environment restoration, and no child launch without the CA.

- [ ] **Step 2: Run the focused test and verify RED**

Run:
```bash
go test -count=1 -run TestVSCodePowerShellLauncherScopesTrustAndFailsClosedWithoutCA -v ./internal/adapters
```
Expected: failure reproduces at the intended launcher/path assertion.

- [ ] **Step 3: Implement the minimum launcher/path fix**

Preserve the current environment save/restore structure and fail-closed checks. Change only the quoting, path normalization, or child-environment assignment proven responsible by Task 1. Do not remove security assertions or broaden the launcher’s command resolution.

- [ ] **Step 4: Run the focused test and verify GREEN**

Run the same focused command. Expected: PASS on the available PowerShell environment, or a documented skip only when PowerShell is unavailable.

- [ ] **Step 5: Run adjacent adapter security tests**

Run:
```bash
go test -count=1 ./internal/adapters ./internal/config
```
Expected: PASS with no weakened trust, token, or environment-restoration assertions.

---

### Task 3: Close current-product contract gaps found by the audit

**Files:**
- Modify: only the narrow current-product files identified by Task 1 audit, likely `internal/simplecli/cli.go`, `internal/ingest/codexsession/import.go`, `internal/app/service.go`, or `internal/storage/sqlite/store.go`.
- Test: the owning existing test file, preferably `internal/simplecli/cli_test.go`, `internal/ingest/codexsession/import_test.go`, or a storage test.

**Interfaces:**
- Consumes: existing simple CLI and storage APIs; no new public dependency or runtime service.
- Produces: only behavior directly required by a failing or missing acceptance test; existing command/output contracts remain compatible unless documentation and tests are updated together.

- [ ] **Step 1: For each confirmed gap, write one minimal failing test**

Cover only a confirmed defect or missing acceptance gate. The test must assert observable behavior, use `t.TempDir()`, and prove source/ledger/privacy invariants where relevant.

- [ ] **Step 2: Run each new test and verify RED**

Run the exact test name with `go test -count=1 -run ...` and record the expected failure before production edits.

- [ ] **Step 3: Implement the smallest fix**

Keep the current module boundaries and avoid speculative abstractions, schema changes, or legacy feature restoration. If a schema change is genuinely required, stop and add a numbered migration plus storage tests before implementation.

- [ ] **Step 4: Run focused GREEN checks**

Run the owning package tests and confirm the new regression passes without changing unrelated output or privacy behavior.

- [ ] **Step 5: Run the current-product integration set**

Run:
```bash
go test -count=1 ./cmd/qlog ./internal/simplecli ./internal/ingest/codexsession ./internal/app ./internal/storage/sqlite
```
Expected: PASS.

---

### Task 4: Align current-product documentation and verification evidence

**Files:**
- Modify: `README.md`, `docs/SIMPLE.md`, `docs/es/simple.md`, and only the relevant verification document/script.
- Test/verify: `scripts/verify-simple.ps1` and command examples using the synthetic fixture.

**Interfaces:**
- Consumes: the final CLI behavior and exact output contracts from Tasks 2–3.
- Produces: synchronized English/Spanish instructions and evidence language that distinguishes local fixture validation, native-session validation, and unrun external/platform checks.

- [ ] **Step 1: Compare documentation against the final CLI**

Check every documented command, flag ordering rule, storage path, import limit, privacy statement, and release asset name against `internal/simplecli/cli.go` and tests.

- [ ] **Step 2: Add or update a documentation regression check if an executable contract changed**

Prefer an existing test or script assertion over prose-only changes when a command/output contract is involved.

- [ ] **Step 3: Update both language guides together**

Do not claim resource budgets, external agent coverage, release publication, or current native-session evidence unless a fresh run supplies it.

- [ ] **Step 4: Run synthetic smoke verification**

Build and run the isolated fixture flow:
```bash
go build -o qlog ./cmd/qlog
./qlog --home .qlog/demo import fixtures/demo-session.jsonl
./qlog --home .qlog/demo report
./qlog --home .qlog/demo export
```
Expected: 150 synthetic tokens, idempotent replay, `unattributed` project, unavailable cost, no personal-session access. Remove generated local artifacts after verification.

---

### Task 5: Execute the release-readiness gate and produce the final GO/NO-GO report

**Files:**
- Create or modify: `docs/verification/simple-product-finalization-2026-12-13.md`.
- Verify: repository checks and package/build commands; do not commit generated binaries, ledgers, keys, WAL/SHM files, or private logs.

**Interfaces:**
- Consumes: final code, tests, documentation, and evidence from Tasks 1–4.
- Produces: traceable release evidence with exact commands, exit status, skipped checks, residual risks, and GO/NO-GO decision.

- [ ] **Step 1: Format and inspect the diff**

Run:
```bash
gofmt -w <changed-go-files>
git diff --check
git status --short
git diff --stat
```
Expected: no formatting or whitespace errors; only intended files changed.

- [ ] **Step 2: Run the required automated checks**

Run:
```bash
go test -count=1 ./...
go test -race ./...
go vet ./...
```
Expected: all available checks pass. If race testing cannot run because the host lacks CGo/compiler support, record the exact limitation rather than claiming it passed.

- [ ] **Step 3: Build the current executable and verify command modes**

Run the source build plus isolated `import`, replay, `report`, JSON report, and CSV export. Confirm source hash and ledger hash invariants as appropriate.

- [ ] **Step 4: Review packaging scope**

Confirm `.goreleaser.yaml` still separates `qlog` legacy archives from `qlog-simple` archives and that the simple archive does not replace the legacy installer channel.

- [ ] **Step 5: Write the final evidence report**

Include: changed files, tests run and results, platform/toolchain, privacy findings, performance/resource evidence actually measured, skipped external checks, blocking findings, deferred debt, and GO/NO-GO.

- [ ] **Step 6: Re-read the acceptance criteria and report only verified claims**

Use the verification-before-completion gate: no completion claim without fresh command output and no “GO” if a blocking criterion remains unverified or failing.
