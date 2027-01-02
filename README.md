# SpecForge

**AI-Assisted API Contract Testing & Quality Analysis Platform**

SpecForge is a planned developer tool for turning OpenAPI descriptions into repeatable tests and explaining where actual API responses diverge from the contract.

**Status — Phase 2 blocked. Phase 3 accepted locally. Phase 4 development authorized.** Planning is complete. The Go backend currently serves a process-liveness endpoint with structured logs and graceful shutdown. The local frontend provides a responsive Overview and theme controls. A foundation CI workflow is implemented. [Hosted Linux AMD64 checks](docs/testing-strategy.md#task-007-hosted-verification) passed functionally. PostgreSQL image findings still block approval. The testing engine, application persistence, interactive dashboard workflows, demo and CLI are planned. AI assistance is reserved for after the MVP.

## Inspect the OpenAPI parser

The [specification package](backend/internal/core/specification) accepts OpenAPI 3.0.x JSON and YAML bytes, validates document structure and internal references, and returns API metadata, sorted paths and [normalized operations](docs/architecture.md#operation-inventory). Inspect effective parameters, request bodies, responses, headers and media types. Follow schema IDs into the [bounded graph](docs/adr/0006-schema-reference-graph.md) to inspect constraints, shared definitions and recursion. Call `specification.Classify(ctx, doc)` on the normalized document for [planned request and response capabilities](docs/schema-capabilities.md). Use `specification.Analyze(ctx, doc)` for the same classification plus [located diagnostics and operation eligibility](docs/schema-capabilities.md#operation-eligibility). Analysis runs independently of the API. It cannot generate a case, validate a payload or authorize a request. Run `cd backend && go test ./internal/core/specification` to exercise the synthetic fixtures. See [ADR 0005](docs/adr/0005-openapi-parser.md) and the [input limits](docs/security.md#offline-specification-parser).

For failed imports, use [ImportFailure and SourcePointer](docs/import-diagnostics.md) to inspect safe codes and authorized source locations.

## Inspect generation contracts

The [generation core](backend/internal/core/generation) checks normalized input and defines [logical cases, outcomes and budgets](docs/adr/0007-generation-domain.md). Run `cd backend && go test ./internal/core/generation`. The core builds [schema values](docs/schema-values.md) and [offline requests](docs/request-construction.md). Case generation and execution remain planned. See the [phase plan](docs/roadmap.md#4-test-case-generation-engine) for remaining work.

## Verify the foundation

Run `make frontend-install` followed by `make check` from the repository root for native Go and frontend checks. With the local stack running, `make smoke-test` verifies HTTP behavior, static assets, PostgreSQL and container controls without stopping services.

[Foundation CI](.github/workflows/ci.yml) checks main pushes, PRs targeting main, manual dispatches and weekly schedules. See the [CI guide](docs/ci.md), [verification record](docs/testing-strategy.md) and [security gates](docs/security-exceptions.md). The latest local ARM64 image scan found blocking issues. No exceptions are approved. Phase 2 remains open.

## Run the local stack

Docker Compose packages the backend, frontend and PostgreSQL as three independent services. The applications do not connect to each other or the database. Phase 2 remains in progress.

With Docker running, use the repository root. Create the local configuration once with `(umask 077 && cp -n .env.example .env)`. Set a unique, non-empty development-only POSTGRES_PASSWORD in `.env`. Leave the file untracked.

```sh
make docker-config
make docker-build
make docker-up
make docker-ps
```

Visit [Overview](http://127.0.0.1:3000/) and [backend liveness](http://127.0.0.1:8080/healthz). PostgreSQL has no host port. Use `make docker-logs` to follow logs and `make docker-down` to stop the stack while keeping the database volume. See [local development](docs/local-development.md) for prerequisites, port overrides, storage and troubleshooting.

## Inspect the local frontend

Use Node.js 26.13.1 or a newer 26.x patch or minor release and npm 11 with a POSIX shell and Make. The verified versions are Node.js 26.13.1 and npm 11.20.0. From the repository root run

```sh
make frontend-install
make frontend-dev
```

Open [the workspace](http://127.0.0.1:3000/) and stop it with Ctrl+C. The frontend runs independently of Go. Only Overview is available. Expand or collapse the desktop sidebar, open the navigation drawer on smaller screens, or switch themes using the sun or moon button. The default is dark. A theme change persists in this browser. Planned items are labels with no destination. There is no upload, testing or backend connection.

| Repository root | Equivalent inside `frontend/` |
| --- | --- |
| `make frontend-install` | `npm ci` |
| `make frontend-dev` | `npm run dev` |
| `make frontend-lint` | `npm run lint` |
| `make frontend-typecheck` | `npm run typecheck` |
| `make frontend-fmt-check` | `npm run format:check` |
| `make frontend-build` | `npm run build` |

Inside `frontend/`, use `npm run format` to apply Prettier, `npm audit` to inspect reported vulnerabilities and `npm run start` to preview a completed build from `.next/` after stopping the dev server. Both servers bind to loopback. These commands support local development only. See the [stack decisions](docs/adr/0002-technology-stack.md) and [browser checks](docs/testing-strategy.md).

## Run the local backend

Use a stable Go 1.27 installation (1.27.5 or a later patch in that line) and Make. The single module lives in [backend/go.mod](backend/go.mod) and pins the [parser dependencies](docs/adr/0005-openapi-parser.md). Run these commands from the repository root.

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
| HTTP_HOST | 127.0.0.1 | Loopback IP literal such as ::1, localhost mapped to 127.0.0.1, or 0.0.0.0 with explicit opt-in |
| HTTP_ALLOW_NON_LOOPBACK | false | Only true or false. Compose enables true for the container listener. Leave false on the host. |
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

This monorepo is designed for a Go modular monolith and a Next.js dashboard written in TypeScript with Tailwind CSS and shadcn/ui. The planned dashboard will call a REST API. Go application services will coordinate a reusable core engine and a PostgreSQL adapter. The future CLI can reuse the engine independently. Docker and Docker Compose support local development. GitHub Actions is configured for repository verification.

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
