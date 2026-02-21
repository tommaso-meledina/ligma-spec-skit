# Phase 0 Research: SPDX License CLI

## Decision 1: SPDX upstream fetch source
- Decision: Fetch SPDX data live from `spdx/license-list-data/json` on every `ls`, `get`, and `write` invocation.
- Rationale: The specification requires runtime freshness and disallows bundled snapshots/cached outputs for command results.
- Alternatives considered:
  - Bundled static JSON snapshot: rejected because it violates runtime source-of-truth requirement.
  - Local cache with TTL: rejected because it can return stale data across invocations.

## Decision 2: Network timeout and retry strategy
- Decision: Use a 10-second HTTP timeout with a single retry for upstream fetch operations, then fail with exit code `3`.
- Rationale: Matches explicit requirement FR-015 and keeps failure semantics predictable.
- Alternatives considered:
  - More retries with backoff: rejected because it increases latency beyond required behavior.
  - No retry: rejected because spec mandates one retry.

## Decision 3: JSON retrieval pattern
- Decision: Download `json/licenses.json` for license index operations and fetch `json/details/<ID>.json` for per-license content.
- Rationale: This separates list and detail operations cleanly and avoids downloading all detailed license texts for `ls`.
- Alternatives considered:
  - Use only `licenses.json` for both list and content: rejected because full license text is not guaranteed in index payload.
  - Clone Git repository at runtime: rejected as operationally heavy and unnecessary for a CLI command path.

## Decision 4: CLI parser and command dispatch
- Decision: Implement a manual command parser with standard library argument handling and explicit command dispatch.
- Rationale: Keeps behavior transparent, avoids dependency overhead, and fits small fixed command set.
- Alternatives considered:
  - Third-party CLI framework: rejected due to constitution preference for standard library and unnecessary abstraction.
  - Reflective command registry: rejected for reduced readability in a small tool.

## Decision 5: Output file naming and write semantics
- Decision: Treat optional `[path]` as directory only and write to `LICENSE` (no extension) inside that directory, overwriting existing files.
- Rationale: Aligns with FR-014 and edge-case requirement for deterministic overwrite behavior.
- Alternatives considered:
  - Allow file path input directly: rejected because spec defines `[path]` as directory-only.
  - Name file after license ID: rejected because the desired project output is always `LICENSE`.
  - Refuse overwrite when file exists: rejected because spec calls for deterministic overwrite behavior.
