# Implementation Plan: SPDX License CLI

**Branch**: `001-spdx-license-cli` | **Date**: 2026-02-21 | **Spec**: `/specs/001-spdx-license-cli/spec.md`
**Input**: Feature specification from `/specs/001-spdx-license-cli/spec.md`

## Summary

Implement a minimal Go CLI named `ligma` with commands `ls`, `get <ID>`, `write <ID> [path]`, and `help` that uses SPDX upstream JSON as the runtime source of truth on every invocation. The design prioritizes deterministic output, fixed exit-code semantics, and plain-standard-library implementation with straightforward unit tests above 90% coverage.

## Technical Context

**Language/Version**: Go 1.24.x  
**Primary Dependencies**: Go standard library only (`flag`, `fmt`, `os`, `path/filepath`, `net/http`, `context`, `time`, `encoding/json`, `strings`, `io`)  
**Storage**: N/A (stateless runtime); optional file output to user-selected directory for `write`  
**Testing**: Unit tests with `go test ./...`; coverage gate via `go test ./... -coverprofile=coverage.out` with required total >90%  
**Target Platform**: Cross-platform CLI environments (macOS/Linux/Windows) with outbound HTTPS access to GitHub raw content  
**Project Type**: CLI application  
**Performance Goals**: Command parser overhead sub-100ms locally; networked commands respect 10s timeout + 1 retry and fail with exit code `3` after retry exhaustion  
**Constraints**: Live upstream fetch for `ls/get/write` on each invocation; no local snapshot/cache for results; path argument is directory-only; no directory creation; fixed exit codes (`0-4`); deterministic output for fixed upstream state; no interactive prompts  
**Scale/Scope**: Single binary with 4 user commands, one SPDX index retrieval flow, and per-license retrieval/write flow

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- **Simplicity Gate**: Design and implementation use the simplest viable approach; reject
  unnecessary abstraction or verbose syntax.
- **Testing Gate**: All planned behavior is unit-testable with straightforward test logic;
  any intentionally excluded convoluted scenario is explicitly listed with rationale.
- **Coverage Gate**: The plan defines how `go test` coverage will remain above 90% at commit time.
- **Go Stack Gate**: Implementation uses plain Go and standard library by default; any
  third-party dependency is justified in writing.
- **Task Lifecycle Gate**: Work tracking maps to GitHub issues managed through `gh`
  against the `origin` repository.
- **Commit Gate**: Stable-state commit criteria include passing tests, coverage >90%, and
  Go formatting/style compliance.
- **Commit Message Gate**: Commit messages follow Conventional Commits without scope
  (`type: description`, never `type(scope): description`).
- **Agent Execution Gate**: When workflow requires a commit, the agent performs `git add`
  and `git commit` autonomously instead of only proposing a message.

Gate assessment (pre-Phase 0): PASS
- Simplicity: single-package-domain split with standard library only.
- Testing: all command flows and error classes are unit-testable using HTTP test servers and temp dirs.
- Coverage: explicit >90% coverage command included.
- Go stack: no third-party dependency required.
- Task lifecycle: implementation tasks will map to GitHub issues managed with `gh`.
- Commit discipline: commit criteria explicitly include `gofmt`, tests, and coverage gate.

Gate assessment (post-Phase 1 design): PASS
- `research.md` resolves implementation decisions without adding unnecessary complexity.
- `data-model.md` entities map directly to spec requirements and fixed exit-code semantics.
- `contracts/cli-contract.md` documents command interface and deterministic error handling.
- `quickstart.md` includes test, coverage, and formatting commands needed for commit readiness.

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/speckit.plan command output)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created by /speckit.plan)
```

### Source Code (repository root)

```text
cmd/
└── ligma/
    └── main.go

internal/
├── cli/
│   ├── dispatch.go
│   └── help.go
├── exitcode/
│   └── codes.go
├── spdx/
│   ├── client.go
│   ├── model.go
│   └── normalize.go
└── writeout/
    └── file_writer.go
```

**Structure Decision**: Use a single-project Go CLI layout with `cmd/ligma` entrypoint and focused `internal` packages for command dispatch, SPDX retrieval/parsing, exit-code policy, and file output. This keeps code simple, testable, and aligned with constitution constraints.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None | N/A | N/A |
