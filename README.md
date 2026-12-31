# SpecForge

**AI-Assisted API Contract Testing & Quality Analysis Platform**

SpecForge is a planned developer tool for turning OpenAPI descriptions into repeatable tests and explaining where actual API responses diverge from the contract.

**Status — Phase 2 in progress.** Planning is complete. The Go backend currently serves a process-liveness endpoint with structured logs and graceful shutdown. The testing engine, persistence, dashboard, demo, CLI and automation are planned. AI assistance is reserved for after the MVP.

## Run the local backend

Use a stable Go 1.27 installation (1.27.3 or a later patch in that line) and Make. The single module lives in [backend/go.mod](backend/go.mod) and uses only the standard library. Run these commands from the repository root.

| Command | Effect |
| --- | --- |
| `make run` | Build and start the API in the foreground |
| `make build` | Write the executable to `backend/bin/api` |
| `make test` | Run all Go tests |
| `make fmt-check` | Check Go formatting without rewriting files |
| `make vet` | Run Go static analysis |

From another terminal, run `curl -i http://127.0.0.1:8080/healthz`. Expect HTTP 200, `Content-Type: application/json` and `{"status":"ok"}`. Only GET is supported. Other methods on that path return 405. Unknown paths including `/healthz/` return 404. The check only confirms process liveness. It does not check readiness, databases or downstream services.

### Environment

The process reads environment variables at startup. Unset variables use the defaults below. Empty or invalid settings stop startup. See [backend/.env.example](backend/.env.example) for sample values. No environment file is loaded automatically.

| Variable | Default | Accepted values |
| --- | --- | --- |
| APP_ENV | development | development, test, production (log label only) |
| HTTP_HOST | 127.0.0.1 | Loopback IP literal such as ::1, or localhost mapped to 127.0.0.1 |
| HTTP_PORT | 8080 | Decimal integer from 1 to 65535 |
| LOG_LEVEL | info | debug, info, warn, error |

For example, run `HTTP_PORT=9090 LOG_LEVEL=debug make run` in a POSIX shell to override two settings. Lifecycle logs use JSON on standard error. Press Ctrl+C or send SIGTERM to the API process to stop. The server allows five seconds for active requests to finish before forcing closure. Header reads are limited to five seconds, request reads and writes to ten seconds each, and idle connections to sixty seconds.

This local development server has no TLS or authentication. The production label does not enable production deployment.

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
