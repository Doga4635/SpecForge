# ADR 0002 — Technology stack and repository

## Status

Approved stack and backend foundation. Third-party libraries remain candidates.

## Context

SpecForge needs bounded HTTP execution, relational history, a technical web UI and reproducible local verification. The owner has selected the stack.

## Decision

Use a monorepo with Go, Next.js and TypeScript, PostgreSQL, Tailwind CSS and shadcn/ui, Docker and Docker Compose, and GitHub Actions. Keep AI post-MVP. Repository checks can start during foundation. Customer-facing CI/CD integrations follow the MVP.

Task 002 approves a single Go 1.27 module at `github.com/Doga4635/SpecForge/backend`, environment configuration, net/http routing, log/slog logging and testing with net/http/httptest. These standard packages cover the current liveness service without external dependencies.

## Alternatives considered

Separate repositories enable independent releases but complicate coordinated contract changes. A single-language TypeScript implementation could reduce toolchains but would replace the approved Go engine. File storage could simplify a demo but adds a second persistence model.

### Candidate evaluation for owner review

| Need | Starting point | Alternative and decision test |
| --- | --- | --- |
| Routing | Standard library net/http | Evaluate Chi if route grouping or middleware becomes difficult to maintain. |
| OpenAPI | Evaluate kin-openapi behind the specification package | Compare another maintained parser if offline resolution, bounded parsing, diagnostics or 3.0.x fidelity fail fixture tests. A custom parser increases conformance work. |
| PostgreSQL | Evaluate pgx for direct access | Compare database/sql with a compatible driver if portability is important. Verify cancellation and transaction behavior. |
| Queries | Begin with explicit parameterized SQL | Consider sqlc when recurring mapping errors justify generated code and an extra build step. |
| Migrations | Evaluate golang-migrate | Compare a controlled SQL runner on ordering, failure recovery and CI reproducibility. |
| CLI | Defer Cobra evaluation to phase 11 | Standard flag handling may suffice for a small command surface. |
| Logs | Prefer log/slog with allowlisted fields | Consider a different structured logger only for demonstrated integration or performance gaps. |
| Tests | Prefer testing and net/http/httptest | Add helpers only for repeated unmet needs. Compare Testcontainers with Docker Compose for PostgreSQL isolation, startup cost and cleanup. |

## Trade-offs

One repository eases coordinated changes. Two language toolchains and container-based tests add build and maintenance cost. Explicit SQL improves visibility while requiring careful mapping tests.

## Consequences

Evaluate candidates in their owning phase. Record maintenance, licensing, security, compatibility and test evidence before adoption. Track manifests, checksums and lockfiles. No third-party versions are selected here. No additional broker, cache cluster or orchestration platform is planned.

## Revisit when

Evidence shows a required capability, security standard, support lifecycle or operating constraint cannot be met economically. Stack changes require explicit owner approval.
