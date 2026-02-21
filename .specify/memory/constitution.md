<!--
Sync Impact Report
- Version change: 1.1.0 -> 1.1.1
- Modified principles:
  - None
- Renamed:
  - Project name/title: Ligma Spec Kit -> LiGMA (License Generation Minimal Assistant)
- Added sections:
  - None
- Removed sections:
  - None
- Templates requiring updates:
  - ✅ updated: .specify/templates/plan-template.md
  - ✅ checked: .specify/templates/spec-template.md
  - ✅ updated: .specify/templates/tasks-template.md
  - ✅ checked: .specify/templates/commands/*.md (no files present)
- Follow-up TODOs:
  - None
-->
# LiGMA Constitution

## Core Principles

### I. Simplicity and Clarity First
All production code MUST be simple, clear, and easy to reason about. Verbose or ornate
syntax MUST be rejected when a simpler equivalent exists. If a feature requires complex
test harnesses or convoluted implementation logic, the scope MUST be reduced.
Rationale: simple code lowers defect rate and maintenance cost.

### II. Unit Test Discipline
Every implemented behavior MUST be covered by straightforward unit tests. Test design MUST
favor readable setup and deterministic assertions. Scenarios that require convoluted test
logic MAY be explicitly excluded from scope and recorded in the spec.
Rationale: simple tests preserve development speed and confidence.

### III. Coverage and Commit Discipline
Before any commit, the full test suite MUST pass and unit test coverage MUST remain above
90 percent. A commit that fails tests, falls below the coverage threshold, or introduces
format/style violations is non-compliant and MUST NOT be created.
Commit messages MUST follow Conventional Commits and MUST omit the optional scope component
(e.g., `feat: add parser`, not `feat(parser): add parser`).
Rationale: strict quality gates and consistent history prevent regressions and improve traceability.

### IV. Lean Specifications
Specification documents MUST contain only essential requirements, constraints, scenarios,
and acceptance criteria. Non-essential narrative and verbose prose MUST be removed.
Rationale: concise specs improve alignment and reduce ambiguity.

### V. Minimalist Go Stack
The project MUST be implemented in plain Go with the standard library by default.
Third-party libraries MAY be used only when clearly justified and no practical standard
library approach exists.
Rationale: fewer dependencies reduce attack surface and operational complexity.

## Task Lifecycle on GitHub Issues

All implementation tasks MUST be represented as GitHub issues on the repository configured
as the `origin` remote. Issue creation, assignment, discussion, status updates, and closure
MUST be performed using the `gh` CLI. Local-only task tracking is non-compliant.

## Commit and Quality Gate Workflow

Commits MUST be made frequently at stable states. A stable state is a coherent increment
where code builds, tests pass, coverage is above 90 percent, and formatting/style follow Go
standards (`gofmt` and `go test` compliance). Agents operating on this repository MUST
execute commit operations autonomously when a commit is required by workflow, rather than
only proposing commit messages.

## Governance

This constitution is authoritative over planning, specification, and task artifacts.
Amendments require:
- an explicit change proposal,
- updates to affected templates and operational docs,
- and a recorded version bump according to semantic versioning.

Versioning policy:
- MAJOR: incompatible governance changes or principle removals/redefinitions.
- MINOR: new principle or materially expanded mandatory guidance.
- PATCH: clarifications that do not change normative behavior.

Compliance review expectations:
- Every plan MUST include a constitution check before implementation.
- Every spec MUST document exclusions for intentionally untested convoluted scenarios.
- Every task set MUST include issue lifecycle steps via `gh`.
- Every commit-ready change MUST pass tests, coverage threshold, and Go formatting checks.
- Every commit message MUST follow Conventional Commits without scope.
- Agents MUST execute required commit operations autonomously.

**Version**: 1.1.1 | **Ratified**: 2026-02-21 | **Last Amended**: 2026-02-21
