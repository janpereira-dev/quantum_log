# Pi Session Import Rebuild Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add privacy-preserving, idempotent on-demand import of Pi v3 session JSONL alongside Codex sessions, validate it across platforms, and publish the next stable release after merge.

**Architecture:** Keep `internal/simplecli` responsible for source discovery and shared 100-file selection. Add `internal/ingest/pisession` as a format-specific importer that maps per-response usage into the existing SQLite raw-event/model-call pipeline. Pi source identity is based on source/session/entry IDs, while forked sessions are explicitly bounded by parent-session metadata and never double-count inherited history.

**Tech Stack:** Go 1.26.12, SQLite storage, JSONL streaming parser, GitHub Actions, GoReleaser, Cosign/SBOM release workflow.

**Spec:** User-provided handoff in the request; ADR-008 and `.agents/project.yaml`.

## Global Constraints

- Import is manual and on-demand; no services, hooks, scheduled tasks, startup registration, MCP, or agent configuration.
- Never persist prompts, responses, tool arguments/results, source file content, or Pi `cost`.
- Preserve append-only ledger, hash chain, idempotency, separate simple storage, and source-file immutability.
- Pi v3 usage maps `input` to input, `output - reasoning` to output, `reasoning` to reasoning, `cacheRead` to cached input, and `cacheWrite` to cache write.
- Reject zero usage, negative counters, reasoning greater than output, total-token mismatches, missing usage, and incomplete trailing records safely.
- Drain lines over 8 MiB without loading them into memory.
- Directory discovery remains newest-first, seven-day default, and at most 100 files per invocation across Codex and Pi roots.
- Costs remain `unavailable`; usage samples are not model-call counts.
- Release only after fresh required checks and CI evidence; because `v0.4.0` already exists, use the next version (`v0.4.1` unless repository state requires another patch version).

## Review Focus

- Pi `usage` fields can be absent, malformed, negative, inconsistent, or split across cache/reasoning counters; tests pin skip behavior.
- Forked sessions can replay parent entries and have `parentSession`; tests pin inherited-history exclusion and child-only accounting.
- Re-importing the same response and `cache_warm` usage entry must not duplicate model calls.
- Large tool-result lines and incomplete active-writer tails must not cause memory growth or false failures.
- Discovery must detect Codex and Pi by first line and enforce one shared file limit without changing explicit-file behavior.

---

### Task 1: Pi importer contract and persistence

**Files:**
- Create: `internal/ingest/pisession/import.go`
- Create: `internal/ingest/pisession/import_test.go`
- Modify: `internal/ingest/codexsession/import.go` only if a shared persistence helper is extracted without behavior change.

**Interfaces:**
- Consumes: `*app.Service`, `io.Reader`, `context.Context`.
- Produces: `pisession.Source`, `pisession.Result`, `pisession.New`, and `(*Importer).Import` matching the Codex importer shape.

- [ ] **Step 1: Write failing tests** for valid assistant messages, `cache_warm`, privacy omission, idempotent replay, invalid counters, incomplete final lines, oversized lines, and forked sessions.
- [ ] **Step 2: Run `go test ./internal/ingest/pisession -count=1` and verify failure because the package/API is absent.
- [ ] **Step 3: Implement a streaming Pi v3 parser and minimal persistence path.** Read the first session header, retain only session ID/cwd/provider/model/version/timestamp, parse assistant message and usage entries, validate totals, derive disjoint output/reasoning and input/cache values, and persist sanitized raw event plus model call with source `pi-session-jsonl` and agent `pi`.
- [ ] **Step 4: Add fork boundary handling.** Treat `parentSession`/equivalent parent identity as inherited history; ignore entries that belong to the parent or occur before the child boundary. Use entry ID plus session identity for idempotency and do not store parent content.
- [ ] **Step 5: Run the focused package tests and then `go test ./internal/ingest/... -count=1`.
- [ ] **Step 6: Commit `feat: import local Pi coding agent sessions`.

### Task 2: Shared source discovery and CLI integration

**Files:**
- Modify: `internal/simplecli/cli.go`
- Modify: `internal/simplecli/cli_test.go`
- Modify: `README.md`, `docs/SIMPLE.md`, `docs/es/simple.md`, `CHANGELOG.md`
- Modify: `.agents/project.yaml`
- Modify: `packaging/simple/README.md`

**Interfaces:**
- Consumes: `pisession.New` and the existing Codex importer.
- Produces: default discovery of Codex and Pi roots, per-file first-line format detection, one shared limit, and documentation for manual Pi imports.

- [ ] **Step 1: Write failing CLI tests** for default Pi root discovery, mixed Codex/Pi selection under one limit, first-line format detection, explicit-file import, and unchanged unknown-format error/skip behavior.
- [ ] **Step 2: Run the focused CLI tests and verify failure.
- [ ] **Step 3: Implement source roots and format dispatch.** Keep explicit paths singular; when no path is given, discover configured Codex root and Pi session root, merge candidates by mtime, cap at 100, inspect only the first line to choose importer, and preserve source immutability.
- [ ] **Step 4: Update English/Spanish public guides, project metadata, changelog, and portable packaging README to describe Codex + Pi and the manual workflow.
- [ ] **Step 5: Run `go test ./internal/simplecli ./internal/ingest/pisession -count=1`, `gofmt`, and `go vet ./...`.
- [ ] **Step 6: Commit `feat: include Pi sessions in on-demand imports`.

### Task 3: Storage index migration and performance regression

**Files:**
- Create: `internal/storage/sqlite/migrations/021_usage_allocations_subject_index.sql`
- Modify: `internal/storage/sqlite/store_test.go` or a focused storage test file
- Modify: migration expectations if required by the existing migration runner

- [ ] **Step 1: Write failing index-usage test** asserting the subject lookup uses the new index.
- [ ] **Step 2: Run the focused storage test and verify failure.
- [ ] **Step 3: Add the numbered index migration and test the query plan.
- [ ] **Step 4: Run `go test ./internal/storage/sqlite -count=1` and verify all migration/storage tests pass.
- [ ] **Step 5: Commit `perf: index usage allocations by subject`.

### Task 4: Flaky adapter evidence and fork regression hardening

**Files:**
- Modify: `internal/adapters/vscode_launcher_test.go` only if a fresh main-branch reproduction proves a test defect.
- Modify: `internal/ingest/pisession/import_test.go`
- Modify: `docs/verification/` with evidence if the adapter test is confirmed flaky or environment-specific.

- [ ] **Step 1: Run the adapter test alone and in the full suite on this branch; record exact outputs.
- [ ] **Step 2: Run the same focused/full commands against `main` in a temporary worktree or compare a clean checkout, without modifying main.
- [ ] **Step 3: Add/strengthen fork tests if any contract remains unpinned; do not change production behavior solely to hide flakiness.
- [ ] **Step 4: Run `go test -count=1 ./...` and record failures by package.
- [ ] **Step 5: Commit `test: cover Pi forked session imports` or the minimal evidence fix.

### Task 5: Full verification and release preparation

**Files:**
- Modify: `.github/workflows/ci.yml` only if CI lacks required race/security coverage.
- Modify: `.goreleaser.yaml`, release docs, or version metadata only if required for the new simple artifact.

- [ ] **Step 1: Run `go test -count=1 ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`, `go mod verify`, `govulncheck ./...`, `git diff --check`, and `gofmt`.
- [ ] **Step 2: If local `-race` is blocked by missing C compiler, document it and require CI race success; do not claim local race success.
- [ ] **Step 3: Build and smoke-test `qlog-simple` with synthetic Codex and Pi fixtures, including replay and source/ledger hash checks.
- [ ] **Step 4: Commit verification and documentation evidence.

### Task 6: Review, PR, merge, and publish

**Files:**
- No source changes unless review or CI finds a defect.

- [ ] **Step 1: Run a whole-branch review against `main` and fix all critical/important findings with fresh red-green verification.
- [ ] **Step 2: Push `feat/pi-session-import-rebuild` as `janpereira-dev` and open one PR to `main`.
- [ ] **Step 3: Request Copilot review; resolve every actionable comment and repeat until no open comments remain and CI is green.
- [ ] **Step 4: Ask before merge/publish if GitHub requires a human approval or if release side effects are not already explicitly authorized. The user explicitly requested publication here, so after merge use the next patch tag and release workflow.
- [ ] **Step 5: Verify the release has both legacy and simple archives, SBOMs, checksums, and Sigstore bundle; report exact workflow and release URLs.
