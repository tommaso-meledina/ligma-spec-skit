# Data Model: SPDX License CLI

## Entity: LicenseIndexEntry
- Description: Discoverable SPDX license item from index payload.
- Fields:
  - `license_id` (string, required): Canonical SPDX ID (for example `MIT`).
  - `name` (string, required): Human-readable license name.
  - `reference` (string, optional): SPDX reference URL when provided upstream.
  - `deprecated` (boolean, optional): Deprecated marker when present.
- Validation rules:
  - `license_id` must be non-empty.
  - `license_id` is displayed in canonical upstream form.

## Entity: LicenseDocument
- Description: Full SPDX license payload for `get` and `write`.
- Fields:
  - `license_id` (string, required): Canonical SPDX ID from detail document.
  - `name` (string, required): License display name.
  - `license_text` (string, required): Full text body to print or write.
  - `standard_header` (string, optional): SPDX-provided header text if present.
  - `see_also` ([]string, optional): Related links.
- Validation rules:
  - `license_text` must be non-empty for successful `get`/`write`.
  - User input ID comparison is case-insensitive against canonical IDs.

## Entity: OutputTarget
- Description: Destination directory behavior for `write`.
- Fields:
  - `input_path` (string, optional): User-provided path argument.
  - `resolved_dir` (string, required): Absolute/relative directory selected for write.
  - `filename` (string, required): `LICENSE`.
  - `full_path` (string, required): Joined output file path.
- Validation rules:
  - If `input_path` omitted, `resolved_dir` is current working directory.
  - `resolved_dir` must exist and be a directory.
  - Missing directories are errors; command must not create directories.

## Entity: CommandResult
- Description: Observable result contract for each command invocation.
- Fields:
  - `command` (enum: `ls|get|write|help`, required)
  - `success` (boolean, required)
  - `exit_code` (enum: `0|1|2|3|4`, required)
  - `stdout` (string, optional)
  - `stderr` (string, optional)
- Validation rules:
  - Exit code must map to primary failure reason:
    - `1`: invalid usage
    - `2`: unknown license ID
    - `3`: source access failure
    - `4`: file write failure

## Relationships
- `LicenseIndexEntry` is the lookup surface used to resolve a user-provided ID to canonical `license_id`.
- `LicenseDocument` is fetched/selected by canonical `license_id`.
- `OutputTarget` uses fixed filename generation (`LICENSE`) and is independent of `LicenseDocument.license_id`.
- `CommandResult` encapsulates outcomes across all other entities.

## State Transitions
- `Input Parsed` -> `Validated` -> `Data Retrieved` -> (`Rendered` for `ls/get` | `Written` for `write`) -> `CommandResult(success=true, exit_code=0)`
- Failure paths:
  - Validation failure -> `CommandResult(success=false, exit_code=1)`
  - ID resolution failure -> `CommandResult(success=false, exit_code=2)`
  - Upstream fetch/parse failure after retry -> `CommandResult(success=false, exit_code=3)`
  - Write or path validation failure -> `CommandResult(success=false, exit_code=4)`
