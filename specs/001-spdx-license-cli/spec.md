# Feature Specification: SPDX License CLI

**Feature Branch**: `001-spdx-license-cli`  
**Created**: 2026-02-21  
**Status**: Draft  
**Input**: User description: "Build a CLI application that allows developers to list, display and fetch OSS licenses. The source of truth for the CLI shall be the official SPDX JSON at https://github.com/spdx/license-list-data/tree/main/json. The command name shall be ligma, no capitals. Available commands shall be ligma ls for listing available license IDs, ligma get <ID> for fetching and displaying a specific license, ligma write <ID> [path] for writing a specific license to [path] (defaults to cwd). The executable shall also provide a ligma help command. The executable shall also return appropriate exit codes that allow to discern the main error reasons."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Discover Available Licenses (Priority: P1)

As a developer, I can list all available SPDX license IDs so I can find the exact ID needed for further commands.

**Why this priority**: Listing license IDs is the entry point for using the tool and unblocks all other workflows.

**Independent Test**: Can be fully tested by running `ligma ls` in an environment with SPDX data available and confirming a non-empty, readable list of license IDs.

**Acceptance Scenarios**:

1. **Given** the executable is available, **When** the user runs `ligma ls`, **Then** the CLI prints a complete list of license IDs from the current SPDX source and exits successfully.
2. **Given** SPDX source data cannot be accessed, **When** the user runs `ligma ls`, **Then** the CLI returns a data-source-related error message and a non-zero exit code tied to source access failure.

---

### User Story 2 - Display License Text by ID (Priority: P1)

As a developer, I can fetch and display a specific OSS license by ID so I can review it immediately in the terminal.

**Why this priority**: Fetching license content is core feature value and must work without file operations.

**Independent Test**: Can be fully tested by running `ligma get MIT` (or any known valid ID) and verifying the displayed output is the corresponding SPDX license content.

**Acceptance Scenarios**:

1. **Given** a valid SPDX license ID, **When** the user runs `ligma get <ID>`, **Then** the CLI displays the matching license content and exits successfully.
2. **Given** an unknown or invalid license ID, **When** the user runs `ligma get <ID>`, **Then** the CLI reports that the ID is not found and returns a dedicated non-zero exit code for invalid input.
3. **Given** no ID argument is provided, **When** the user runs `ligma get`, **Then** the CLI shows command usage guidance and returns a dedicated non-zero exit code for invalid command usage.

---

### User Story 3 - Write License to File (Priority: P2)

As a developer, I can write a specific license to a file path so I can store or commit the license text in a project.

**Why this priority**: File output is valuable but depends on license retrieval and is secondary to direct display.

**Independent Test**: Can be fully tested by running `ligma write <ID> [path]` and verifying file creation and contents in the target location.

**Acceptance Scenarios**:

1. **Given** a valid license ID and no explicit path, **When** the user runs `ligma write <ID>`, **Then** the license is written to the current working directory and the command exits successfully.
2. **Given** a valid license ID and a writable target path, **When** the user runs `ligma write <ID> [path]`, **Then** the license is written at that path and the command exits successfully.
3. **Given** a valid license ID and a non-writable or invalid path, **When** the user runs `ligma write <ID> [path]`, **Then** the CLI reports a file-write failure and returns a dedicated non-zero exit code for write errors.

---

### User Story 4 - Discover Usage and Commands (Priority: P3)

As a developer, I can run a help command to quickly learn valid commands and argument formats.

**Why this priority**: Improves usability and lowers trial-and-error, but does not block core license retrieval.

**Independent Test**: Can be fully tested by running `ligma help` and verifying command list, arguments, and examples are shown.

**Acceptance Scenarios**:

1. **Given** the executable is available, **When** the user runs `ligma help`, **Then** the CLI displays all supported commands (`ls`, `get`, `write`, `help`) with expected argument formats and exits successfully.

---

### Edge Cases

- License ID lookup is case-insensitive for user convenience, while the displayed canonical ID matches SPDX source data.
- SPDX source contains newly added or removed license IDs between invocations; command results reflect the latest available source state.
- The output destination path already exists as a directory when a file is expected.
- The output destination file already exists; behavior is deterministic and documented (overwrite by default).
- Partial failures during write operations (for example, interrupted write) return a write-related non-zero exit code and avoid leaving ambiguous success output.
- Network-unavailable or source-unavailable conditions produce a source-access-specific exit code distinct from command syntax or ID-not-found errors.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The executable name MUST be `ligma` in lowercase.
- **FR-002**: The CLI MUST provide command `ligma ls` to list all available SPDX license IDs from the SPDX JSON source of truth.
- **FR-003**: The CLI MUST provide command `ligma get <ID>` to fetch and display a specific license using the provided SPDX license ID.
- **FR-004**: The CLI MUST provide command `ligma write <ID> [path]` to fetch a specific license and write it to a file path.
- **FR-005**: If `[path]` is omitted in `ligma write`, the CLI MUST write output to the current working directory.
- **FR-006**: The CLI MUST provide command `ligma help` describing available commands and required/optional arguments.
- **FR-007**: The CLI MUST use SPDX JSON data hosted in the `spdx/license-list-data` repository (`json` directory) as its authoritative source for available licenses and license content.
- **FR-008**: The CLI MUST return exit code `0` for successful command execution.
- **FR-009**: The CLI MUST return distinct non-zero exit codes for at least these error classes: invalid command usage, unknown license ID, source access failure, and file write failure.
- **FR-010**: Error messages MUST clearly state the primary failure reason and indicate the command usage when the error is caused by invalid arguments.
- **FR-011**: `ligma ls`, `ligma get`, and `ligma write` outputs MUST be deterministic for a fixed SPDX source state.
- **FR-012**: The CLI MUST not require interactive prompts to complete these commands.

### Key Entities *(include if feature involves data)*

- **License Index Entry**: Represents a discoverable SPDX license record with attributes including canonical license ID and human-readable license name.
- **License Document**: Represents a full SPDX license payload retrievable by ID, including canonical ID, metadata, and full license text.
- **Command Result**: Represents a command outcome with attributes including command type, success/failure status, message output, and exit code category.
- **Output Target**: Represents where `write` stores content, including default current directory behavior and explicit user-provided path.

### Assumptions & Dependencies

- The SPDX upstream JSON repository remains publicly accessible.
- Users execute commands in environments with permissions needed for target read/write operations.
- The default filename and extension for `write` output can be defined during implementation as long as it is documented consistently in help output.
- License content fidelity must match SPDX source content without intentional modifications by the CLI.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In acceptance testing, 100% of valid commands (`ls`, `get`, `write`, `help`) complete with exit code `0` and expected output structure.
- **SC-002**: In acceptance testing, 100% of tested invalid scenarios map to the documented non-zero exit code category that matches the primary error reason.
- **SC-003**: At least 95% of developers in UAT can retrieve a needed license text using only `ligma help` plus one command attempt (`ls` or `get`) without external documentation.
- **SC-004**: For a representative set of 50 known SPDX IDs, `ligma get <ID>` returns matching license content for 100% of IDs when source data is available.
