# Architecture

The running API still consists of the entry point, environment configuration and HTTP liveness handler. The [specification package](../backend/internal/core/specification) is independently testable. The [generation domain](adr/0007-generation-domain.md) includes an offline [schema value generator](schema-values.md). Case generation and application orchestration remain planned.

## Current specification boundary

Call `(specification.Parser{}).Parse(ctx, data)` with bytes. A successful Document contains OpenAPI version, title, API version, optional description, paths and operations sorted by path then uppercase method in byte order. Each operation includes its path, method, optional ID and summary. Paths without operations remain visible. The library model stays private. See [ADR 0005](adr/0005-openapi-parser.md).

Use errors.Is with ErrEmpty, ErrLimit, ErrSyntax, ErrVersion, ErrInvalid, ErrExternal, ErrReference or the standard context cancellation and deadline errors. Failures return a zero Document. [Import diagnostics](import-diagnostics.md) separate fixed codes and syntax positions from sensitive original source pointers.

### Operation inventory

[Operation](../backend/internal/core/specification/operation.go) uses the path and uppercase method as identity. Preserve the declared ID, summary, description, deprecated flag and tags. Missing IDs stay empty. Tags retain source order. Paths, methods within each path, content media types, response keys and response header names use ascending byte order. Parameters sort by location then name. Response keys retain the exact status (100–599), uppercase range (1XX–5XX) or `default`. Sorting conveys no response precedence.

- Merge validated Path Item and operation parameters by exact (location, name). A local match replaces the entire inherited definition. Other parameters remain. Reject duplicates within either list. Require path parameters and compare their names literally to template expressions.
- Parameter names are case-sensitive under the [OpenAPI 3.0 Parameter Object](https://spec.openapis.org/oas/v3.0.4.html#parameter-object). Preserve differently cased header parameters separately for inspection. HTTP header names are case-insensitive on the wire. Offline request construction rejects case-insensitive collisions. Reject response header map keys differing only in case.
- Schema parameters default to `form` for query and cookie and `simple` for path and header. Explode defaults to true only for the effective form style. Explicit booleans win. AllowReserved applies to query. Content parameters keep their single media type separately and have no computed style. These fields describe declarations and defaults only. The [serialization matrix](request-construction.md#serialization-matrix) excludes deepObject and other structured parameter encodings.
- A nil RequestBody means absent. Preserve required status, description and all declared media types. Responses include descriptions, headers and content even when no body schema is declared. A nil Schema means absent, an empty Ref means inline and a nonempty Ref identifies the declared internal pointer. No media type is preferred. Each present schema links to the document graph by ID.
- Ref fields preserve the immediate use-site pointer on parameters, bodies, responses, headers and schemas. PathItemRef records the initial pointer on each discovered operation. No origin chain or provenance for paths without operations is returned. [Path Item preparation](../backend/internal/core/specification/path.go) uses the existing jsonpointer module directly on the checked tree to follow local aliases before kin-openapi's single-hop Path Item copy. Reject cycles and all Path Item reference siblings on discovered paths to avoid ambiguous merges. The existing offline loader still resolves typed targets. No dependency version changed.

### Normalized schemas

Document.Schemas contains ordered Nodes and named Components. Follow a non-nil Schema link with `doc.Schemas.Nodes[link.ID-1]`. The [graph decision](adr/0006-schema-reference-graph.md) defines root selection, traversal order and ID scope. The checked tree supplies original metadata while kin-openapi provides typed structures and resolved relationships. Neither input maps nor parser objects are returned.

SchemaNode preserves declared type, format, pattern, descriptive metadata, optional flags and constraints. Nil optional fields mean absent. Decimal stores exact numeric text with an empty string for absence. JSONValue holds compact JSON text for a default, example or enum entry. Its empty Go string means absent, while `null`, `""`, `[]` and `{}` are distinct present values. The numeric tokens `1`, `1.0` and `1e0` are mathematically equal but have distinct stored spellings. String equality cannot establish numeric equivalence. JSONValue normalizes whitespace and object key order. Count limits use unsigned 64-bit integers. Unknown formats and patterns are stored without evaluation.

Exact extraction applies only after kin-openapi decodes and structurally validates the document using float64 bounds and multiples. For example, `minimum: 1e400` overflows during decoding and a positive `multipleOf: 1e-400` rounds to zero and fails the positivity check. A minimum of `1e-400` survives extraction with its original spelling. Structural success provides no assurance of satisfiable bounds. The parser accepts a minimum of 9007199254740993 with a maximum of 9007199254740992 and retains both tokens. It performs no exact range or instance checks.

Properties are named links. Required names stand independently, including names without a declared property. AdditionalProperties has either an Allowed boolean pointer, a Schema link or neither for omission. Items and composition keywords also link by ID. Discriminator mappings preserve strings as inert metadata. Recursive links have no expansion or generation semantics.

### Schema capabilities

Call `specification.Classify(ctx, doc)` after parsing. The independent analysis uses only the normalized document. It returns schema results in ID order and operation uses by normalized position. The [policy](schema-capabilities.md) defines target-specific findings and aggregation over strongly connected components. Keeping findings local avoids duplicating diagnostics along shared paths. Consumers of Classify alone must follow links to trace inherited restrictions. Invalid graph relationships return ErrGraph. Budget or context failures return ErrLimit or the context error. Every failure discards the analysis.

### Located analysis

[Analyze](../backend/internal/core/specification/diagnostics.go) runs the same classifier once and reuses its validated adjacency lists and ordered schema uses. The returned Analysis contains Capabilities plus Operations aligned with Document.Operations. [Operation rules](../backend/internal/core/specification/eligibility.go) preserve each original schema level and separately assess its use. A breadth-first walk locates inherited restrictions for each site without changing the graph. Unused definitions remain in Capabilities. They produce no operation diagnostics.

Future generators should inspect Generation and each request site before selecting an input strategy. Validators should inspect Validation, the individual Responses and matching sites before deciding which checks are possible. See the [eligibility rules](schema-capabilities.md#operation-eligibility). The caller must check errors first. Independent calls may share an unchanged document. Results have independent storage. No analysis confers execution permission.

## Generation boundary

[Prepare](../backend/internal/core/generation/input.go) consumes a successful normalized document and derives analysis in the same call. The dependency runs from generation to specification. Only data flows in the opposite direction. [ADR 0007](adr/0007-generation-domain.md) defines output shapes, validity and expectation provenance. BuildRequest binds explicit or generated values to effective declarations and returns an encoded relative path, ordered query fields and permitted headers alongside the logical Request. Eligibility and successful construction confer no execution authority.

## Foundation CI

The [workflow](../.github/workflows/ci.yml) runs three independent Ubuntu jobs. The backend and frontend checks are native. The container job uses the same Compose service graph and pinned build contexts in an isolated project. HTTP and database probes live in [verification scripts](../scripts/ci), outside the applications. Only CI introduces a dependency on all three services being healthy. CI does not deploy, publish images or change application access boundaries. See the [CI guide](ci.md) for lifecycle and artifact handling.

## Current local infrastructure

The [Compose file](../docker-compose.yml) builds each application from its own context. Compose creates a project network with DNS names backend, frontend and postgres. The browser reaches the two applications through separate loopback host ports. The standalone frontend serves its own HTML, scripts, CSS and fonts. The Go server handles only liveness. PostgreSQL initializes a named volume without application tables. No service has a startup dependency on another.

The [local guide](local-development.md) describes operation and storage. The [security model](security.md) distinguishes listener policy from publishing and outbound authorization. Future application data flow is separate from this infrastructure.

## Current frontend

The frontend is a standalone Next.js App Router application. No browser request is made to the Go service. The future API flow below remains planned.

| Path under `frontend/src/` | Responsibility |
| --- | --- |
| `app/` | Server-rendered layout, metadata, local fonts, Overview, static workflow illustration and global styles |
| `components/layout/` | Sidebar, header, current route and mobile navigation |
| `components/providers/` | next-themes configuration |
| `components/ui/` | Local shadcn/ui Button and Sheet adapted for this shell |
| `lib/utils.ts` | Merge conditional Tailwind classes |

The layout passes server-rendered children through the interactive shell. Only theme management and navigation need a client boundary. Overview is the sole route. Planned items are static list entries. A small sidebar avoids the full shadcn Sidebar state, menu and persistence machinery for a single route. At widths below 64rem, a modal Sheet handles focus containment, Escape and focus restoration. Sidebar state is transient.

### Theme and typography

The class on the root element selects semantic CSS variables in [globals.css](../frontend/src/app/globals.css). Tailwind exposes the same roles through inline theme mappings. Use the spacing scale, 8px controls and 12px panel radii. Inter is the interface face and JetBrains Mono is for technical labels and values. Next serves the Latin variable fonts from installed packages. Other scripts use system fallbacks.

Dark mode keeps the approved navy, surface, violet, cyan and foreground. Lighter violet highlights (#B59AFF) improve small text on dark surfaces. Light mode uses cool gray backgrounds, white panels and darker violet (#6431C7) for emphasis. Focus rings are independent of action colors. The static vector illustration has its own decorative shades. The layered mark is temporary.

next-themes applies a dark default before hydration and stores only the theme choice under `specforge-theme`. System mode is disabled. CSS controls which theme icon and accessible label appear. Hydration suppression is scoped to the root element whose class the theme script updates. The application has no credential storage, analytics or API client.

## Context and approach

Engineers use a browser dashboard to inspect specifications and initiate runs against authorized test APIs. The Next.js frontend calls a Go REST API. The backend is a [modular monolith](adr/0001-modular-monolith.md) with one application boundary, a reusable engine and PostgreSQL persistence. The test target is outside the trust boundary. Import must work offline.

### Runtime flow

```mermaid
flowchart LR
    User[Engineer] --> UI[Next.js dashboard]
    UI --> API[Go REST adapter]
    API --> App[Application services]
    App --> Spec[Specification]
    Spec --> Gen[Test generation]
    App --> Exec[Controlled execution]
    Exec --> Target[Authorized test API]
    Exec --> Check[Contract validation]
    Check --> Report[Reporting]
    Report --> App
    App --> Store[Persistence adapter]
    Store --> DB[(PostgreSQL)]
```

Arrows show calls or data movement. The application passes selected cases to execution only after approval. The diagram does not grant the generator network access.

## Code dependencies

```mermaid
flowchart TD
    Main[API entry point] --> HTTP[REST transport]
    Main --> PG[PostgreSQL adapter]
    Main --> Use[Application]
    HTTP --> Use
    PG --> Use
    Use --> Core[Core packages]
    CLI[Future CLI] --> Core
```

The entry point reads trusted configuration and wires concrete dependencies. Application code defines narrow storage interfaces where needed. PostgreSQL implements them and may import application types. Application code never imports the PostgreSQL or REST adapter. Dependencies between core packages follow data ownership. Keep stage orchestration out of lower-level packages.

| Boundary | Owns | Must stay outside |
| --- | --- | --- |
| Specification | Bounded loading from supplied bytes, parsing, structural validation, local reference graph, normalized operations and schemas, located capability and eligibility analysis | URL fetching, database identifiers, HTTP handlers |
| Generation | Ordered cases, metadata, supported constraints, diagnostics and budget accounting | Live requests, mutable global randomness |
| Execution | Safe request construction, mandatory target policy, controlled outbound HTTP, context cancellation, limits and classified failures | Login, user permissions, response verdicts |
| Contract validation | Documented status, content type and schema checks, structured violations | Network calls and storage |
| Reporting | Aggregate outcomes, sanitized diagnostics and readable summaries | UI components and export-specific dependencies |
| Application | Import, preview, approve, execute and retrieve use cases, access checks and transaction coordination | SQL, HTTP status mapping and schema algorithms |
| Persistence | PostgreSQL queries, migrations, transactions, row mapping and project scoping | Contract interpretation |
| Transport | REST decoding, input validation, principal extraction, safe HTTP errors and response mapping | Generation and persistence logic |
| Frontend | Projects, versions, operations, cases, approvals, results and violations | Authoritative access decisions and contract verdicts |

Core packages must build and run tests without inbound HTTP handlers, frontend, PostgreSQL, application authentication or external AI. Only execution needs outbound HTTP. It accepts caller-supplied constraints and enforces them even for future CLI callers. Prefer concrete Go values and functions. Introduce a small interface at a consumer only for a real substitution, such as storage or a controlled resolver.

## Proposed monorepo layout

Future paths below describe intent. Create them only when they contain useful files.

```text
backend/
  cmd/api/                 API composition root
  cmd/cli/                 post-MVP entry point
  internal/core/
    specification/         offline parser and operation inventory
    generation/            logical cases, provenance and budgets
    execute/               bounded HTTP client and target policy
    validate/              response assertions
    report/                results and summaries
  internal/
    app/                   use cases and storage needs
    transport/http/        REST adapter
    persistence/postgres/  queries and migrations
    config/                settings and policy loading
frontend/                  Next.js application
examples/                  safe demo inputs and target
tests/
  fixtures/                shared synthetic inputs and expected results
  integration/             cross-component checks
  e2e/                     browser journeys
docs/                      requirements, design, strategy and ADRs
.github/workflows/         repository verification
```

Place Go tests beside packages and private fixtures in package testdata directories. The internal boundary permits reuse by the API and future CLI within backend. Public API stability and module publication remain open.

## Processing and domain model

1. **Import.** Check access, size and syntax. Validate the version and structure, resolve internal pointers with cycle detection and index normalized operations. Reject invalid imports before committing a usable version.
2. **Preview.** A project owns specification versions. Each version identifies its source digest and immutable contract snapshot. An operation belongs to one version and is identified by path and method. Generate cases using the [deterministic strategy](adr/0003-deterministic-test-generation.md). Each case carries its operation, input recipe, category, intended validity, rule, expectations and generation provenance.
3. **Run.** Bind selected cases to a run with project, version, approved target identity, permitted methods and budgets. Recheck authorization at execution. Construct requests from trusted target configuration and encoded inputs. Pass bounded observations to validation in memory.
4. **Evaluate.** Match responses against the version used for generation. A case result contains an outcome, timing, check evidence and zero or more violations. Each violation identifies a rule, location and sanitized expected and observed descriptions.
5. **Review.** Persist scoped results and summarize by run. The dashboard reads the saved report without repeating requests. Keep runtime IDs and elapsed times outside deterministic case data.

## Failure and persistence boundaries

Use stable machine-readable codes, stage, operation, pointer and safe messages. Wrap internal causes for diagnosis and map them once at the transport boundary. Distinguish invalid input, denied actions, budget exhaustion, unsupported rules, transport failures and contract mismatches. Never expose stack traces, SQL or raw upstream errors.

Proposed outcome precedence for a selected case is execution or evaluation **error**, definitive assertion **fail**, incomplete or refused check **skipped**, then **pass** when all applicable checks succeed. Preserve individual findings even on incomplete cases. Cancellation marks in-flight work as interrupted and unstarted cases as skipped. Run state must distinguish interrupted and complete runs.

Use short transactions for related writes, project-scoped keys and constraints preventing cross-version links. Persist run intent before outbound I/O. Never hold a database transaction across a target call. On write failure surface the incomplete run, avoid automatic replay and reconcile stale runs on recovery. Store only necessary evidence under the [privacy policy](security.md). Snapshot representation, retention and recovery details require approval.

## Limits and review items

Shared process resources couple parsing and execution to API availability. Apply bounded work and measure contention before considering isolation. A database transaction cannot undo target side effects. Concurrency, synchronous versus background runs, deployment identity and raw specification storage need owner review. Start by evaluating bounded synchronous runs against an in-process worker model with durable run state. Defer distributed infrastructure until a measured requirement justifies it.

### Questions for owner review

| Before | Decision | Options and implications |
| --- | --- | --- |
| Import and generation | Which schema subset, format assertions and budgets should ship? | Start with the proposed matrix and measure fixture coverage, or narrow the executable subset further while preserving diagnostics. |
| Execution | Who approves targets and operations? | For a single operator, combine trusted deployment configuration with per-run consent. Shared deployments need authenticated project roles and revocable grants. |
| Persistence | What should survive an import and for how long? | Encrypted originals improve exact replay but retain sensitive examples. A minimized normalized snapshot reduces exposure but may lose source fidelity. Define retention and deletion for either choice. |
| API design | Must a run survive a browser disconnect? | Request-bound cancellation simplifies cleanup. Background execution requires status retrieval, cancellation controls and recovery after restart. |
