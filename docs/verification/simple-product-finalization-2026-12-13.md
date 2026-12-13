# Simple Product Finalization Verification

Date: 2026-12-13
Branch: `product-finalization-2026-12-13`
Decision: **GO for current local CLI behavior; NO-GO for full cross-platform release certification**

## Scope

Validated the current `cmd/qlog` product only: on-demand local Codex session import, reporting, aggregate CSV export, explicit storage behavior, and preservation of the historical runtime boundary.

No services, hooks, startup registration, agent configuration, MCP server, realtime capture, or content capture were added.

## Changes

- `internal/adapters/vscode_launcher_test.go`: changed the Windows test stub to capture child environment values through PowerShell UTF-8 instead of `cmd.exe` code-page output. The exact Unicode certificate-path assertion and all trust-boundary assertions remain unchanged.
- `docs/superpowers/specs/2026-12-13-product-finalization-design.md`: recorded the approved scope and acceptance criteria.
- `docs/superpowers/plans/2026-12-13-product-finalization.md`: recorded the implementation and verification plan.

No current-product production code or database schema was changed.

## Automated checks

| Check | Result |
|---|---|
| Focused simple CLI/importer tests | PASS |
| Adapter/config security tests | PASS |
| Current-product integration packages | PASS |
| `go test -count=1 ./...` | PASS |
| `go vet ./...` | PASS |
| `git diff --check` | PASS |
| `go test -race ./...` | NOT RUN: host reports `CGO_ENABLED=0`; command exits before tests |

Toolchain observed: `go1.27.4 windows/amd64`; repository declares Go `1.26.0` and toolchain `1.26.10`. This verification does not claim exact pinned-toolchain certification.

## Smoke evidence

Fresh Windows/amd64 source build of `./cmd/qlog`:

- Binary size: 13,286,400 bytes.
- Fixture first import: 2 samples, 150 tokens.
- Fixture replay: 0 new samples, 2 duplicates.
- Report: 2 usage samples, 150 tokens, project `unattributed`, cost quality `unavailable`.
- CSV: aggregate-only row with provider `openai`, model `demo-model`, 150 tokens, quality `agent_reported`, cost quality `unavailable`.
- Source fixture SHA-256 before/after: `f13912f7c03fb70d9e2088e215c1f2dafe0fa3ab91c63d6ad8614dafb0b3c757` / identical.
- Ledger SHA-256 before report/export and after: `f229bb5a11feeac8b77031f95296bcacb05a6c5274c9e422cd67d7903aacedfe` / identical.
- Generated ledger and binary artifacts were removed after verification.

## Regression finding

The only initial full-suite failure was `TestVSCodePowerShellLauncherScopesTrustAndFailsClosedWithoutCA`. Investigation showed the launcher generated the correct path, but the test's `.cmd` stub emitted `á` through a legacy code page as `\xA0`. Capturing the child environment with PowerShell UTF-8 fixed the false failure without changing production launcher behavior or weakening TLS/token assertions.

## Packaging review

`.goreleaser.yaml` still packages:

- legacy `qlog` from `./cmd/qlog-legacy` for existing installer compatibility;
- separate portable `qlog-simple` from `./cmd/qlog`.

The simple binary does not replace the legacy installer channel.

## Residual limitations

- Race testing requires a CGo-enabled toolchain and supported C compiler; it was unavailable in this environment.
- Linux and macOS runtime smoke tests were not run here.
- No fresh native personal Codex session was used; only the synthetic fixture was executed.
- Resource budgets and published-release signing/SBOM validation were not re-certified by this run.

The current local CLI contract is verified for this environment. Full release publication remains gated on pinned-toolchain, race, cross-platform runtime, native-session, and packaging-signing evidence.
