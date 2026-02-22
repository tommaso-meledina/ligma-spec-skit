# Quickstart: SPDX License CLI

## Prerequisites
- Go 1.24.x installed
- Network access to SPDX upstream JSON content on GitHub

## Build

```bash
go build -o ligma ./cmd/ligma
```

## Usage

```bash
./ligma help
./ligma ls
./ligma get MIT
./ligma write MIT
./ligma write Apache-2.0 ./licenses
```

## Expected Outcomes
- `help` shows command syntax and exit code meanings.
- `ls` prints license IDs from current upstream SPDX data.
- `get <ID>` prints license text for canonical SPDX ID.
- `write <ID> [path]` writes `LICENSE` (no extension) in target directory.

## Error Behavior
- Invalid usage returns `1`.
- Unknown ID returns `2`.
- Source access failures after timeout/retry return `3`.
- Invalid/non-existent/non-writable write directory returns `4`.

## Test and Quality Gates

```bash
go test ./...
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
gofmt -w .
```

Coverage must remain above 90% before commit.

## Validation Notes
- Verified command examples against current implementation (`help`, `ls`, `get`, `write`).
- Ran `gofmt -w .`.
- Ran `go test ./...`.
- Ran `go test ./... -coverprofile=coverage.out` and `go tool cover -func=coverage.out`.
- Latest total coverage: `93.5%`.
