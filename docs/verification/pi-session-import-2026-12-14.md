# Pi session import verification — 2026-12-14

## Scope

The Pi v3 on-demand importer and shared Codex/Pi discovery were verified on the
local `feat/pi-session-import-rebuild` branch. The comparison checkout was
`main` at `76d97d7`.

## Adapter regression

- `go test -count=1 -run TestVSCodePowerShellLauncherScopesTrustAndFailsClosedWithoutCA -v ./internal/adapters`: passed on the feature branch.
- The same focused test: passed on `main`.
- `go test -count=1 ./...`: passed on the feature branch.
- The same full suite: passed on `main`.

The previously reported adapter failure did not reproduce in this environment;
it remains a historical/flaky report rather than a current regression.

## Pi contract covered

- Assistant response and `cache_warm` usage mapping.
- Negative, inconsistent, zero, and missing usage skipped.
- Incomplete trailing JSONL line safely ignored.
- Lines over 8 MiB drained and skipped.
- Source content is not persisted.
- Re-import is idempotent.
- Forked-session entries before the child boundary are skipped.
- Codex and Pi roots share one newest-first 100-file selection limit.

## Limits

This verification does not claim `go test -race ./...` passed locally until a
C compiler is available. CI remains the authoritative race gate for the PR.
