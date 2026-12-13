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

## Portable smoke

A locally built `qlog-simple.exe` imported the synthetic Codex fixture (150
reported tokens), imported a synthetic Pi fixture (3 tokens), replayed the Pi
file with one duplicate, and reported 153 total tokens without changing the
source files.

## Limits

This PC has `CGO_ENABLED=0`, so `go test -race ./...` stopped before running;
CI remains the authoritative race gate for the PR. The installed local Go is
1.27.4 while the repository release toolchain is Go 1.26.12, so local
`govulncheck` was not accepted as evidence because its `go list` version
mismatched the source toolchain. CI uses the pinned 1.26.12 toolchain.
