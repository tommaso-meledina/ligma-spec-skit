# CLI Contract: `ligma`

## Command Surface

Binary name:
- `ligma`

Supported commands:
- `ligma ls`
- `ligma get <ID>`
- `ligma write <ID> [path]`
- `ligma help`

## Argument Contract

### `ligma ls`
- Inputs: none
- Behavior: lists canonical SPDX license IDs from current upstream index.

### `ligma get <ID>`
- Inputs:
  - `<ID>` required (case-insensitive lookup).
- Behavior:
  - resolves `<ID>` against upstream SPDX index.
  - fetches and prints matching license text.

### `ligma write <ID> [path]`
- Inputs:
  - `<ID>` required (case-insensitive lookup).
  - `[path]` optional directory path; defaults to current working directory.
- Behavior:
  - `[path]` is always interpreted as directory.
  - output file name is auto-generated as `<CanonicalID>.txt`.
  - existing output file is overwritten deterministically.
  - missing directory is error (no directory creation).

### `ligma help`
- Inputs: none
- Behavior: prints usage, commands, argument expectations, and exit codes.

## Exit Code Contract

- `0`: success
- `1`: invalid command usage / invalid arguments
- `2`: unknown license ID
- `3`: source access failure (after 10s timeout + 1 retry policy)
- `4`: file write failure (including invalid/missing/non-writable target directory)

## I/O Contract

- Non-error command output is printed to stdout.
- Error messages are printed to stderr and clearly state primary reason.
- On invalid usage, stderr includes usage guidance for the relevant command.

## Source Access Contract

- `ls`, `get`, and `write` perform live upstream fetches per invocation.
- No bundled SPDX snapshot or stale local cache may determine command results.
- Fetch policy: timeout 10 seconds, retry at most once, then return exit code `3`.
