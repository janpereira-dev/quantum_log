# Quantum Log Product Finalization Design

**Status:** Approved
**Date:** 2026-12-13

## Goal

Leave the current `cmd/qlog` on-demand local Codex usage ledger operational and release-ready without reactivating the historical collector, services, hooks, agent configuration, MCP server, or realtime capture.

## Scope

- Audit and harden `import`, `report`, `export`, and explicit `migrate`.
- Preserve append-only evidence, idempotency, hash-chain integrity, privacy filtering, safe permissions, cooperative locks, and separate simple storage.
- Add focused regression coverage for defects found during the audit.
- Repair the retained historical test failure that currently blocks `go test ./...`, without expanding the historical product scope.
- Validate build, tests, race checks where available, vet, smoke behavior, package metadata, and bilingual documentation.
- Emit a traceable GO/NO-GO report with evidence and explicitly unverified claims.

## Non-goals

- Reintroducing services, startup registration, hooks, agent configuration, MCP, or realtime capture into `cmd/qlog`.
- Automatically migrating or rewriting existing user ledgers.
- Capturing prompts, responses, tool arguments/results, secrets, source paths in exports, or source file contents.
- Claiming complete agent coverage or production performance without current evidence.

## Acceptance criteria

1. The simple CLI builds and its focused tests pass.
2. Repeated import does not duplicate cumulative usage evidence.
3. Source session files remain byte-for-byte unchanged.
4. Report and export open the ledger read-only and do not mutate it.
5. Privacy and storage-isolation tests remain green.
6. The retained historical launcher regression is fixed and `go test ./...` has no known failures.
7. `go vet ./...`, formatting, diff checks, and available race checks are recorded.
8. English and Spanish current-product guides match behavior.
9. Release/package verification distinguishes fixture evidence, native-session evidence, and unavailable external evidence.
10. A final GO/NO-GO report names residual risks and unrun checks.
