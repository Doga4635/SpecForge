# SpecForge

**AI-Assisted API Contract Testing & Quality Analysis Platform**

SpecForge is a planned developer tool for turning OpenAPI descriptions into repeatable tests and explaining where actual API responses diverge from the contract.

**Status — initial planning.** This repository contains design documents and engineering instructions. No engine, dashboard, demo, CLI or automation is implemented. AI assistance is reserved for after the MVP.

## Why build it?

A specification can describe valid inputs without showing how a running service handles a missing field or a value just outside a limit. Handwritten suites can drift as contracts evolve. Engineers need to see the input, the documented expectation and the observed discrepancy together.

The goal is to make the same analysis available during development, in a dashboard and eventually in delivery pipelines. A missing expectation should be visible. For example, omitting a required field yields an invalid request, but the contract may leave its rejection status unspecified.

## Planned release

1. Import and validate OpenAPI 3.0.x JSON or YAML, resolve internal references and inspect operations.
2. Preview deterministic positive, negative and boundary cases, including gaps in schema support.
3. Authorize a test environment and selected operations, then run bounded HTTP checks.
4. Inspect status, media type and schema violations in a human-readable report. Keep projects, specification versions, cases and results in PostgreSQL.

The MVP also includes automated tests and a reproducible local demo.

## Architecture and approved stack

A monorepo will hold a Go modular monolith and a Next.js dashboard written in TypeScript with Tailwind CSS and shadcn/ui. The dashboard calls a REST API. Go application services coordinate a reusable core engine and a PostgreSQL adapter. The future CLI can reuse the engine independently. Docker and Docker Compose support local development. GitHub Actions will verify the repository.

## Roadmap

Phases 1–2 cover planning and foundation. Phases 3–6 build the engine one stage at a time. Phases 7–9 connect persistence, REST and the dashboard, then verify the MVP. Phases 10–13 cover compatibility analysis, CLI and consumer CI/CD integrations, optional AI and advanced capabilities.

## Documentation

- [Product requirements and support matrix](docs/requirements.md)
- [Architecture and package boundaries](docs/architecture.md)
- [Phases and acceptance criteria](docs/roadmap.md)
- [Security model](docs/security.md)
- [Testing strategy](docs/testing-strategy.md)
- [Engineering instructions](AGENTS.md)

Decision records cover the [modular monolith](docs/adr/0001-modular-monolith.md), [stack and library candidates](docs/adr/0002-technology-stack.md), [deterministic generation](docs/adr/0003-deterministic-test-generation.md) and [OpenAPI scope](docs/adr/0004-openapi-version-support.md).
