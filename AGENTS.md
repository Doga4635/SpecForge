# Engineering instructions

SpecForge turns OpenAPI specifications into repeatable contract tests and actionable reports. Work in English.

## Before editing

- Read the [requirements](docs/requirements.md), [architecture](docs/architecture.md), relevant linked decisions, [security model](docs/security.md), [test strategy](docs/testing-strategy.md) and current [phase](docs/roadmap.md).
- Inspect the working tree. Preserve user changes. Keep changes small and limited to the assigned task. Avoid unrelated refactoring.
- Explain significant trade-offs. Get explicit owner approval before changing approved architecture or stack. Proposals are open for review.

## Implementation

- Keep one monorepo. Use Go for the modular monolith, PostgreSQL for persistence, Next.js with TypeScript, Tailwind CSS and shadcn/ui for the dashboard, Docker and Docker Compose for local environments and GitHub Actions for CI/CD.
- Keep the reusable engine independent of handlers, UI, storage, application authentication and AI. Coordinate use cases in application services. Keep SQL and wire formats in adapters.
- Prefer readable names, short cohesive functions and explicit errors. In Go, format with gofmt, pass context through blocking work, wrap errors with safe context and define small consumer interfaces only for concrete needs.
- Use strict TypeScript, validate external data at runtime, avoid unchecked assertions and implicit any, and use accessible semantic components. Keep contract decisions in Go.
- Prefer standard libraries where practical. Justify new dependencies, check maintenance, license and security, and track manifests and lockfiles together. [Candidates](docs/adr/0002-technology-stack.md) require evaluation before adoption.

## Safety and verification

- Treat specifications and responses as untrusted. Bound parsing, generation and I/O. Disable external references. Enforce target authorization at connection time and explicit consent for mutations. Never default to production.
- Keep secrets, real environment files and sensitive payloads out of Git, logs and reports. No external AI processing in the MVP.
- Add or update tests for every behavior change. Place Go tests beside packages. Include failure paths, stable fixture comparisons and relevant integration checks. Use isolated approved targets only.
- Update affected documentation and decision records. Review the diff, run applicable formatting, static checks and tests, and inspect Git status. Never commit or push without explicit approval.

## Done and handoff

Check each acceptance criterion against evidence. Report changed files, decisions, risks, exact checks and outcomes, skipped checks with reasons, and open questions. Flag unmet criteria. Never claim unexecuted tests passed. Stop at the assigned scope.
