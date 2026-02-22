# Tasks: SPDX License CLI

**Input**: Design documents from `/specs/001-spdx-license-cli/`
**Prerequisites**: `plan.md`, `spec.md`, `research.md`, `data-model.md`, `contracts/cli-contract.md`, `quickstart.md`

**Tests**: Unit tests are required for in-scope behavior. Any excluded scenario must be documented with rationale.

**Organization**: Tasks are grouped by user story so each story can be implemented and tested independently.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Parallelizable (different files, no dependency on incomplete tasks)
- **[Story]**: User story label (`[US1]`, `[US2]`, ...)
- Every task includes an exact file path

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize CLI scaffold, module metadata, and execution entrypoint.

- [X] T001 Initialize Go module metadata for binary `ligma` in `go.mod`
- [X] T002 Create CLI entrypoint and process exit handling in `cmd/ligma/main.go`
- [X] T003 [P] Create package directories with package docs in `internal/cli/doc.go`
- [X] T004 [P] Add SPDX package docs and responsibilities in `internal/spdx/doc.go`
- [X] T005 [P] Add write output package docs in `internal/writeout/doc.go`
- [X] T006 Add feature task tracking note mapped to GitHub issues via `gh` in `specs/001-spdx-license-cli/tasks.md`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build shared contracts and primitives all stories depend on.

**⚠️ CRITICAL**: Complete this phase before starting user story implementation.

- [X] T007 Define fixed exit-code constants and lookup helpers in `internal/exitcode/codes.go`
- [X] T008 [P] Define SPDX index/detail payload models in `internal/spdx/model.go`
- [X] T009 [P] Implement ID normalization and case-insensitive comparison helpers in `internal/spdx/normalize.go`
- [X] T010 Implement HTTP SPDX client with 10s timeout and single retry in `internal/spdx/client.go`
- [X] T011 Implement shared command dispatcher skeleton and argument validation hooks in `internal/cli/dispatch.go`
- [X] T012 [P] Implement shared usage/help text template and command synopsis in `internal/cli/help.go`
- [X] T013 [P] Add unit tests for exit-code mapping semantics in `internal/exitcode/codes_test.go`
- [X] T014 [P] Add unit tests for SPDX model parsing and normalization in `internal/spdx/model_test.go`
- [X] T015 [P] Add unit tests for retry/timeout/source-failure behavior in `internal/spdx/client_test.go`
- [X] T016 Add baseline coverage gate test command documentation in `specs/001-spdx-license-cli/quickstart.md`

**Checkpoint**: Shared runtime contracts are ready; user stories can proceed.

---

## Phase 3: User Story 1 - Discover Available Licenses (Priority: P1) 🎯 MVP

**Goal**: Provide `ligma ls` to print canonical SPDX license IDs from live upstream data.

**Independent Test**: Run `ligma ls`; verify non-empty canonical ID list on stdout, deterministic ordering for fixed source state, and exit code `0`. Simulate source failure and verify exit code `3`.

### Tests for User Story 1

- [X] T017 [P] [US1] Add dispatcher tests for `ls` success and usage path in `internal/cli/dispatch_ls_test.go`
- [X] T018 [P] [US1] Add SPDX index fetch/parse tests for list command path in `internal/spdx/client_ls_test.go`

### Implementation for User Story 1

- [X] T019 [US1] Implement `ls` command handler using live SPDX index in `internal/cli/dispatch.go`
- [X] T020 [US1] Implement deterministic ID extraction/sort rendering for `ls` in `internal/cli/dispatch.go`
- [X] T021 [US1] Wire `ls` command output/exit-code handling in `cmd/ligma/main.go`

**Checkpoint**: `ligma ls` is independently functional and testable.

---

## Phase 4: User Story 2 - Display License Text by ID (Priority: P1)

**Goal**: Provide `ligma get <ID>` to resolve IDs case-insensitively and print full license text.

**Independent Test**: Run `ligma get MIT`; verify full license text to stdout and exit code `0`. Run `ligma get NOPE` -> exit code `2`. Run `ligma get` -> exit code `1` with usage guidance.

### Tests for User Story 2

- [X] T022 [P] [US2] Add dispatcher tests for `get` argument validation and usage errors in `internal/cli/dispatch_get_test.go`
- [X] T023 [P] [US2] Add ID resolution tests (case-insensitive input -> canonical ID) in `internal/spdx/normalize_get_test.go`
- [X] T024 [P] [US2] Add detail document fetch/render tests for `get` in `internal/spdx/client_get_test.go`

### Implementation for User Story 2

- [X] T025 [US2] Implement `get` command argument validation and usage messaging in `internal/cli/dispatch.go`
- [X] T026 [US2] Implement canonical ID resolution against SPDX index in `internal/spdx/client.go`
- [X] T027 [US2] Implement detail fetch and license text rendering for `get` in `internal/cli/dispatch.go`
- [X] T028 [US2] Wire unknown-ID and source-failure exit-code mapping for `get` in `cmd/ligma/main.go`

**Checkpoint**: `ligma get <ID>` is independently functional and testable.

---

## Phase 5: User Story 3 - Write License to File (Priority: P2)

**Goal**: Provide `ligma write <ID> [path]` writing `LICENSE` (no extension) to target directory (or cwd).

**Independent Test**: Run `ligma write MIT` and `ligma write MIT ./tmp`; verify created file content and filename. Verify missing/non-directory/non-writable path returns exit code `4`.

### Tests for User Story 3

- [X] T029 [P] [US3] Add output-target path resolution tests (default cwd and explicit directory) in `internal/writeout/file_writer_test.go`
- [X] T030 [P] [US3] Add write failure tests (missing dir, non-dir path, permission errors) in `internal/writeout/file_writer_errors_test.go`
- [X] T031 [P] [US3] Add dispatcher tests for `write` command validation and error codes in `internal/cli/dispatch_write_test.go`

### Implementation for User Story 3

- [X] T032 [US3] Implement output target validation and `LICENSE` (no extension) naming in `internal/writeout/file_writer.go`
- [X] T033 [US3] Implement deterministic overwrite write behavior in `internal/writeout/file_writer.go`
- [X] T034 [US3] Implement `write` command orchestration (resolve ID, fetch detail, persist file) in `internal/cli/dispatch.go`
- [X] T035 [US3] Wire file-write failure exit-code mapping in `cmd/ligma/main.go`

**Checkpoint**: `ligma write <ID> [path]` is independently functional and testable.

---

## Phase 6: User Story 4 - Discover Usage and Commands (Priority: P3)

**Goal**: Provide `ligma help` with commands, argument formats, and exit code semantics.

**Independent Test**: Run `ligma help`; verify command list (`ls`, `get`, `write`, `help`), argument expectations, and exit code descriptions; verify exit code `0`.

### Tests for User Story 4

- [X] T036 [P] [US4] Add help output contract tests for command list and usage examples in `internal/cli/help_test.go`
- [X] T037 [P] [US4] Add help exit-code description tests in `internal/cli/help_test.go`

### Implementation for User Story 4

- [X] T038 [US4] Implement finalized help text content for commands and args in `internal/cli/help.go`
- [X] T039 [US4] Implement `help` dispatch path and stdout behavior in `internal/cli/dispatch.go`
- [X] T040 [US4] Wire `help` command success exit handling in `cmd/ligma/main.go`

**Checkpoint**: `ligma help` is independently functional and testable.

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Validate quality gates and cross-story consistency.

- [X] T041 [P] Add integration-style CLI command flow tests (`ls/get/write/help`) in `cmd/ligma/main_test.go`
- [X] T042 [P] Add deterministic stderr message tests for error categories `1-4` in `internal/cli/dispatch_errors_test.go`
- [X] T043 Validate quickstart command examples against current implementation in `specs/001-spdx-license-cli/quickstart.md`
- [X] T044 Run formatting and commit-quality checks (`gofmt`, `go test`, coverage >90%) and record results in `specs/001-spdx-license-cli/quickstart.md`

---

## Dependencies & Execution Order

### Phase Dependencies

- Setup (Phase 1) -> Foundational (Phase 2) -> User Stories (Phases 3-6) -> Polish (Phase 7)
- All user stories depend on Foundational completion
- User stories can execute in priority order or in parallel after Phase 2

### User Story Dependencies

- **US1 (P1)**: No dependency on other user stories
- **US2 (P1)**: No dependency on other user stories
- **US3 (P2)**: Uses shared fetch/resolve primitives from Phase 2; no hard dependency on US1/US2 story completion
- **US4 (P3)**: No dependency on other user stories

### Within Each User Story

- Tests first (fail initially), then implementation
- Validation/model helpers before command orchestration
- Story passes independent test before starting next priority slice

### Dependency Graph

- Foundation complete -> {US1, US2, US4} in parallel
- US3 starts after Foundation and can run parallel to US1/US2 if staffed
- Polish starts after selected stories are complete

---

## Parallel Execution Examples

### User Story 1

```bash
Task: T017 [US1] dispatcher tests for ls
Task: T018 [US1] SPDX list-fetch tests
```

### User Story 2

```bash
Task: T022 [US2] get argument validation tests
Task: T023 [US2] case-insensitive ID resolution tests
Task: T024 [US2] detail fetch/render tests
```

### User Story 3

```bash
Task: T029 [US3] path resolution tests
Task: T030 [US3] write failure tests
Task: T031 [US3] write dispatch tests
```

### User Story 4

```bash
Task: T036 [US4] help output contract tests
Task: T037 [US4] help exit-code semantics tests
```

---

## Implementation Strategy

### MVP First (US1)

1. Complete Setup + Foundational
2. Deliver User Story 1 (`ligma ls`)
3. Validate independent test and quality gate
4. Demo MVP before expanding scope

### Incremental Delivery

1. Add US2 (`ligma get <ID>`) after MVP and validate independently
2. Add US3 (`ligma write <ID> [path]`) and validate filesystem/error semantics
3. Add US4 (`ligma help`) and validate usability/output contract
4. Finish with Polish and full regression checks

### Suggested MVP Scope

- Phase 1 + Phase 2 + Phase 3 (US1 only)
- Optional immediate extension: Phase 4 (US2) if core fetch path is stable

---

## GitHub Issue Mapping

### Epic Issues (User Stories)

- `US1` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/5`
- `US2` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/6`
- `US3` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/7`
- `US4` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/8`

### Task Issues

- `T001` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/9`
- `T002` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/10`
- `T003` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/11`
- `T004` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/12`
- `T005` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/13`
- `T006` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/14`
- `T007` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/15`
- `T008` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/16`
- `T009` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/17`
- `T010` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/18`
- `T011` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/19`
- `T012` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/20`
- `T013` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/21`
- `T014` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/22`
- `T015` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/23`
- `T016` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/24`
- `T017` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/25`
- `T018` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/26`
- `T019` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/27`
- `T020` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/28`
- `T021` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/29`
- `T022` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/30`
- `T023` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/31`
- `T024` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/32`
- `T025` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/33`
- `T026` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/34`
- `T027` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/35`
- `T028` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/36`
- `T029` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/37`
- `T030` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/38`
- `T031` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/39`
- `T032` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/40`
- `T033` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/41`
- `T034` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/42`
- `T035` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/43`
- `T036` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/44`
- `T037` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/45`
- `T038` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/46`
- `T039` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/47`
- `T040` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/48`
- `T041` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/49`
- `T042` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/50`
- `T043` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/51`
- `T044` -> `https://github.com/tommaso-meledina/ligma-spec-skit/issues/52`
