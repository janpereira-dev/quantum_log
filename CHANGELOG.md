# Changelog

## 0.4.1 — 2026-12-14

- Import Pi v3 session JSONL on demand alongside Codex, mapping reported usage
  without retaining prompts, responses, tool data, or Pi costs.
- Detect Codex and Pi files by their first line, share the 100-file discovery
  limit, and exclude inherited fork history while keeping replay idempotent.
- Add the subject index required for fast allocation lookups on larger ledgers.

## 0.4.0 — 2026-12-13

- Enforce legacy prompt policy before forwarding and across event types; remove
  prompt-derived fallback identities and restrict NDJSON to its metadata contract.
- Require per-installation collector authentication and regenerate authenticated
  settings for legacy adapters. Existing integrations must rerun legacy setup.
- Authenticate the legacy collector before sending its token with installation-
  pinned HTTPS, reject HTTP/foreign certificates/redirects, and invalidate old
  transport tokens without changing prompt hashes or ledger history. VS Code
  uses a private-home launcher and requires closing existing instances first.
- Keep Claude Code integration at lifecycle-only capture through qlog hooks:
  its native HTTP exporter does not accept the installation CA in the tested
  client, so managed setup disables native exporters and supplies no native token.
- Accept current native Codex usage logs without fabricated trace IDs, using
  the source event time and inclusive counter semantics while preserving the
  older traced schema and rejecting inconsistent or incomplete measurements.
- Respect the selected legacy home in direct adapter install/uninstall, keep
  durable hook commands, and preserve user-edited Codex OTel section ownership
  during uninstall. Scope every Copilot signal's CA and credentials to its child.
- Give trusted hook forwarding its existing two-second ingestion budget instead
  of aborting at 400 ms, while retaining cancellation and best-effort agent exits.
- Escape SQLite file URIs, refuse automatic recovery of previously misrouted
  databases, and create private Windows data directories while retaining unsafe
  existing files and permissions for explicit remediation.
- Reject conflicting imports, use recorded baselines for later parent/child
  fragments, guard token arithmetic and neutralize spreadsheet formulas in CSV.
- Authenticate release manifests before installer extraction/execution, require
  Cosign and the release bundle, and quote shell profile paths as data.
- Update `golang.org/x/net` to v0.62.0 and its required transitive versions.
- Preserve raw history and separate simple/legacy entrypoints. These source
  changes do not update existing published archives or installed integrations.

## 0.4.0-rc11 - 2026-10-25

- Add separate `qlog-simple` portable archives for the on-demand Codex workflow,
  with a bilingual quickstart and synthetic demo; keep legacy `qlog` installers unchanged.
- Require all 24 archive and SBOM entries in the signed release manifest when
  verifying the new portable releases; retain the older 12-entry verification mode.
- Build the Windows source package from paths containing brackets using a
  temporary drive, with allocation retry and cleanup on success or failure.
- Fix the legacy npm packaging regression so its version check follows the
  package version and its download dry run is isolated from local-artifact overrides.
- Pin builds and CI to Go 1.26.10, which includes the `crypto/x509` fix for
  [GO-2026-6809](https://pkg.go.dev/vuln/GO-2026-6809).
- Fail an import when automatic Git-project registration fails instead of
  silently recording its usage as unattributed; preserve a safe retry.
- Respect the `--` argument separator so a source filename beginning with
  `--home=` is not interpreted as a ledger-directory override.
- Document the current on-demand Codex import/report/CSV workflow in English
  and Spanish, with a synthetic first-use example.
- Route earlier collector, adapter, and MCP documentation through a historical
  index; update contributor and agent guidance for `cmd/qlog` and `internal/simplecli`.
- Distinguish the current simple executable from legacy `qlog` release assets
  and installers. Release publication and verification remain separate claims.

## 0.4.0-rc10 - 2026-09-01

- Published prerelease artifacts for tag `v0.4.0-rc10` at commit `35ae43bd0031b3aca2621c52ede74731ae136357`, including checksums, a Sigstore bundle, and per-archive SBOMs. Publication is not stable-release or external-E2E verification.
- Withdrew automatic `qlog uninstall --purge-data` deletion while its cross-release recovery protocol is audited. The command now fails closed with `data_purged: false`; it still reports adapter and collector cleanup accurately and never deletes a ledger.
- Retained compatibility with the published RC.9 in-home `qlog.db.purge.pending` sentinel. Cooperative database opens, snapshots, read-only access, checkpoints, and initialization reject a protected ledger rather than creating or modifying configuration.
- Updated the Copilot PowerShell launcher to retain non-terminating native failure semantics without spawning `cmd.exe` or terminating the caller.

## 0.4.0-rc9 - 2026-08-31

- Added `qlog uninstall` as the single teardown command for every qlog-owned adapter configuration, managed collector, and legacy Windows Startup fallback. Ledger data remains intact by default; RC.10 declines automatic deletion while the prior purge protocol is audited.
- Made the Windows binary uninstaller call the same teardown before removing `qlog.exe`, so an uninstall cannot silently leave a scheduled collector, Startup entry, or configured hooks behind.
- Reduced Copilot CLI from nine hooks to the three low-frequency prompt/session hooks, forwards them to the loopback collector, removes the `cmd.exe` PowerShell error path, and bounds unavailable-collector work to 500 ms.
- Marked the Windows scheduled task hidden and retained its single-instance policy. This remains a prerelease pending real-device validation that no visible consoles or orphaned qlog processes remain after setup, restart, and uninstall.
- Release candidates now use the GoReleaser-recognized `-rcN` tag format and cannot become GitHub's `latest` release.

## 0.4.0-rc.8 - 2026-08-31

- Removed the Windows current-user `Run`-key collector fallback. When Task Scheduler is unavailable by policy, setup leaves no detached collector or startup entry and reports that a foreground collector is required for the active OTLP session (#48).
- Guarded setup and recovery against replacing an installed collector with a different executable, ledger home, or listener, and against treating a foreground process as the managed collector.
- Validated the release candidate on Ubuntu, macOS, and Windows, including race detection, Windows collector lifecycle tests, installer dry runs, static analysis, and security checks.
- This remains a prerelease. It does not establish external end-to-end evidence for automatic capture in Codex, Copilot CLI, or VS Code, and it is not a stable `0.4.0` release.

## 0.4.0-rc.7 - 2026-08-19

- Fixed managed PowerShell Copilot launchers to resolve one `copilot` application while preserving `PATH` precedence, preventing multiple candidate paths from being invoked as one command (#45).
- Added Dependabot coverage for GitHub Actions, npm, pip, and Go modules, and updated CI to Go 1.26.6 (#35).
- Updated GitHub Actions used by CI and release automation: checkout to v7, setup-go to v7, GoReleaser action to v7, and golangci-lint action to v9 (#36, #37, #39, #40).
- Updated Go dependencies: `google.golang.org/protobuf` to 1.36.12, `github.com/pelletier/go-toml/v2` to 2.4.3, and `go.opentelemetry.io/proto/otlp` to 1.11.0 (#41, #42, #44).
- The unpublished npm thin distributor remains intentionally pinned to `0.3.2-rc.3`; it is a legacy local packaging-validation path and is not evidence of an rc.7 npm publication.

## 0.4.0-rc.6 - 2026-08-13

- Reconciled OTLP aggregate spans durably across requests and excluded only exact parent/child usage duplicates from consumption totals.

## 0.4.0-rc.5 - 2026-08-13

- Materialized privacy-safe canonical interaction roots from Copilot, Claude Code, and Codex telemetry traces when a prompt hook is unavailable.
- Included unallocated model calls in usage rows as `unattributed` instead of hiding their reported consumption.

## 0.4.0-rc.4 - 2026-08-13

- Fixed Copilot OTLP capture to derive one canonical interaction per telemetry trace when hook or root spans are absent.
- Linked Copilot model calls to the trace interaction and derived hook identities from documented prompt payloads without event IDs.

## 0.4.0-rc.3 - 2026-08-13

- Fixed `qlog setup --yes` when a running managed collector owns the ledger writer lock.
- Preserved the active collector's configured home and listener during setup recovery, including Windows scheduler-backed collectors.

## 0.4.0-rc.2 - 2026-08-12

- Fixed Windows PowerShell profile backups to use the same OneDrive-compatible writer as the profile update.

## 0.4.0-rc.1 - 2026-08-11

- Added canonical prompt interactions with source/session/upstream deduplication and linked model calls.
- Added prompt-capture modes (`off`, `hash`, and redacted local `full`) and prompt-aware native hooks.
- Added five-agent setup, embedded OpenCode plugin, interaction log commands, and interaction-based reports.
- Added managed loopback collector setup and cross-platform build targets.

## 0.3.2-rc.3 - 2026-08-06

### Release candidate

- Feature freeze for five-agent capture and reporting, acceptance-package preparation, and collector readiness.
- Pending external end-to-end acceptance.

## 0.3.2-rc.2 - 2026-08-05

### Release candidate

- Advanced local release-candidate metadata for the next validation cycle.

## 0.3.2-rc.1 - 2026-08-04

### Release candidate

- Aligned local release-candidate version metadata across binary defaults and distribution artifacts.

## 0.2.0 - 2026-07-20

### Historical M1 implementation claim (integrity and attribution)

This section preserves the 2026-07-20 release notes. The current acceptance matrix keeps M1 `BLOCKED`; these historical implementation and local-test claims are not current-candidate `VERIFIED` evidence.

- Fixed project resolver precedence: explicit -> QLOG_PROJECT -> CWD -> Git root -> registered path -> adapter -> unattributed.
- Fixed SQLite store location selection to use normalized matching paths instead of first-by-slug.
- Added cross-platform cooperative lock protocol (ADR-004): shared quiescence + exclusive writer locks.
- Added read-only `doctor` and `verify` that take an exclusive quiescence lock, block on active WAL, and warn on isolated SHM without mutation.
- Added `qlog maintenance status` and `qlog maintenance checkpoint`.
- Sanitized raw-event evidence before hashing; expanded the sensitive key list (cookie, token, bearer, apikey, private_key, credentials).
- Added external ledger anchors (`qlog anchor export` / `qlog anchor check --file`) with mismatch and truncation detection.
- Honest milestone status contract and 0.2.0 quickstart in README.

### Documentation

- Added [docs/DEVELOPER_GUIDE.md] — step-by-step idiot-proof developer guide.
- Updated README to 0.2.0 functional status with honest `IMPLEMENTED` vs `VERIFIED` markers.
- Versioned QUANTUM_LOG_MASTER_PROMPT to 1.3 (0.2.0).

### Build

- Default `qlog --version` now reports `0.2.0`.
- All tests pass with `go test -count=1 ./...`; vet clean.

## 0.1.0 - 2026-07-17

- Added Milestone 0 foundation and Milestone 1 core ledger scaffold.
- Added Milestones 2 through 5 reporting, capture, and distribution source assets.

## Unreleased

- Added canonical prompt interactions with durable upstream deduplication and model-call linkage.
- Added versioned embedded OpenCode plugin source and interaction log commands.
- Preserved historical model and tool rows as legacy-unlinked during SQLite migration.
