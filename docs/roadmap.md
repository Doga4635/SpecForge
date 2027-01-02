# Development roadmap

Phase 1 is complete. Phase 2 remains blocked. The owner accepted Phase 3 for its documented local technical scope and authorized Phase 4 development. Phases 5–13 are planned. Each phase is a sequence of small tasks. Review the listed evidence before advancing. The [requirements](requirements.md) define MVP acceptance and the [test strategy](testing-strategy.md) defines verification.

## 1. Planning and Architecture

- **Objective** — Establish scope and engineering constraints.
- **Dependencies** — Owner brief and approved technology decisions.
- **Scope** — Requirements, boundaries, risks, testing and sequencing.
- **Deliverables** — README, agent instructions, ignore rules, design documents and four ADRs.
- **Acceptance** — Review links, decisions, security and scope consistency. Record open decisions for owner review.
- **Testing** — Inspect diagrams, paths, whitespace, ignore behavior and Git status.
- **Excluded** — Code, dependencies, scaffolding, deployments and license selection.

## 2. Project Foundation

The [backend foundation](../README.md) now includes a standard-library Go server, validated settings, JSON lifecycle logs, bounded shutdown, a liveness route and tests. The Next.js foundation includes strict TypeScript, local fonts, shared theme tokens, a responsive Overview shell and npm checks. Local Compose packages the API, standalone frontend and an independent PostgreSQL service. [Task 007](postgres-findings.md#task-007-owner-review) confirmed the Task 006 startup fix on hosted AMD64. [Local ARM64 and emulated AMD64 checks](testing-strategy.md#task-006-verification) passed functionally. PostgreSQL findings still block acceptance. Phase 2 remains pending project owner review, security decisions and a successful hosted Linux AMD64 run of all mandatory checks. Phase 8 covers the actual dashboard journeys.

- **Objective** — Establish a reproducible build and verification path.
- **Dependencies** — Phase 1 approval, module identity and toolchain decisions.
- **Scope** — Start with Go module setup and package checks. Add frontend tooling, local container setup and repository CI as separate tasks.
- **Deliverables** — Tracked manifests, lockfiles, minimal build targets, safe example settings and contributor instructions.
- **Acceptance** — A clean checkout builds both targets and repository checks detect a deliberate test failure.
- **Testing** — Run formatting, static checks, smoke tests and a clean container build.
- **Excluded** — Parser behavior, product UI, database schema and consumer integrations.

## 3. OpenAPI Specification Engine

- **Objective** — Turn untrusted documents into inspectable contracts.
- **Dependencies** — The owner authorized independent core work while Phase 2 remains blocked. Foundation approval is still required separately.
- **Progress** — [Task 008](adr/0005-openapi-parser.md) implements in-memory parsing, structural validation, internal reference handling and ordered metadata. Task 009 adds [normalized operation metadata](architecture.md#operation-inventory) and output limits. Task 010 adds the [bounded schema graph](adr/0006-schema-reference-graph.md). Task 011 classifies [planned generation and validation capabilities](schema-capabilities.md) for normalized schemas and their operation uses. [Task 012](schema-capabilities.md#operation-eligibility) adds located capability diagnostics and independent operation assessments. [Task 013](phase-3-review.md) adds bounded fuzzing, pipeline checks, benchmarks and a local acceptance review. [Task 014](import-diagnostics.md) adds located import failures and checks unused component declarations. The owner accepted this [local scope](task-014-final-review.md#21-phase-3-acceptance-matrix) after review. Full MVP FR-02 remains partially verified. Some failures lack locations and the application gate remains unverified. Structural coverage, resource isolation and synchronous cancellation have limits. Acceptance grants no vulnerability clearance, hosted CI approval or merge authorization. The PostgreSQL blocker remains open for reevaluation on January 7, 2027.
- **Scope** — FR-01–03, version detection, validation, internal pointers and normalized schemas.
- **Deliverables** — Specification package, fixture corpus and located diagnostics.
- **Acceptance** — Equivalent JSON and YAML yield matching inventories. Invalid versions and external references fail offline.
- **Testing** — Table tests for malformed documents, cycles, path overrides and resource ceilings.
- **Excluded** — Generation, external loading, 3.1 and advanced composition.

## 4. Test Case Generation Engine

- **Objective** — Produce reproducible, reviewable inputs.
- **Dependencies** — Phase 3, reviewed support matrix and generation budgets.
- **Scope** — FR-04–06, positive baselines, single-rule negatives and boundary variants.
- **Deliverables** — Generator, provenance, ordered snapshots and omission diagnostics.
- **Acceptance** — Fresh runs reproduce ordered cases. Invalid mutations and budget cutoffs are independently verifiable.
- **Testing** — Golden, constraint, permutation, recursion and limit tests.
- **Excluded** — Network execution, manual editing and AI generation.

### Approved Phase 4 sequence

Tasks 015 and 016 are committed. Task 017 is implemented locally for review within the Phase 3 capability policy. FR-04 through FR-06 remain open. The support subset and numerical budgets remain provisional.

| Task | Responsibility |
| --- | --- |
| 015 | [Generation architecture and domain model](adr/0007-generation-domain.md) |
| 016 | [Deterministic schema value generation](schema-values.md) |
| 017 | [Request construction and parameter serialization](request-construction.md), with live execution reserved for Phase 5 |
| 018 | Positive test case generation |
| 019 | Negative test case generation |
| 020 | Boundary value test generation |
| 021 | Expectation planning and test suite assembly, including stable IDs, ordering and deduplication |
| 022 | Generation engine hardening and Phase 4 acceptance |

## 5. Test Execution Engine

- **Objective** — Execute only authorized, bounded requests.
- **Dependencies** — Phase 4 and reviewed target, consent and timeout policies.
- **Scope** — FR-07, request encoding, connection checks, cancellation and classification.
- **Deliverables** — Controlled client, policy evaluation and bounded observations.
- **Acceptance** — Approved fixture requests arrive as intended. Denied requests never reach a prohibited destination. Cancellation releases resources.
- **Testing** — Fake resolver and dialer tests, local HTTP fixtures, mutation consent and timeout checks.
- **Excluded** — Live production testing, general environment management and advanced authentication.

## 6. Contract Validation Engine

- **Objective** — Explain discrepancies without inventing expectations.
- **Dependencies** — Phases 3–5 and reviewed outcome semantics.
- **Scope** — FR-08–09, response matching, violations, aggregation and readable reporting.
- **Deliverables** — Validator and reporting packages with structured case results.
- **Acceptance** — A mixed suite reconciles all four outcomes. Underspecified rejection behavior is visible.
- **Testing** — Status, content type, body, schema, partial evidence and sanitized report fixtures.
- **Excluded** — Export formats, quality scores and historical comparison.

## 7. Persistence and REST API

- **Objective** — Make project workflows durable and accessible through REST.
- **Dependencies** — Phase 6 and approved access, retention and run lifecycle decisions.
- **Scope** — FR-10 and application orchestration of FR-01–09. Implement storage and REST adapters incrementally.
- **Deliverables** — PostgreSQL migrations, scoped queries, use cases, API contract and error mapping.
- **Acceptance** — Revisions and results survive restart. Cross-project access fails. An interrupted run cannot appear complete.
- **Testing** — Clean and upgrade migrations, transactions, handler tests and isolated database integration journeys.
- **Excluded** — Dashboard, public multi-user rollout and distributed workers.

## 8. Frontend Dashboard

- **Objective** — Support the three core journeys in a browser.
- **Dependencies** — Phase 7 and reviewed API contract.
- **Scope** — FR-11, project and version navigation, preview, explicit consent and report inspection.
- **Deliverables** — Responsive accessible views with dark and light themes.
- **Acceptance** — Keyboard users can import, preview, approve and locate a violation. Import and preview send no target traffic.
- **Testing** — Component states, contrast, focus, responsive layouts and browser journeys.
- **Excluded** — Manual case editing, environment manager and historical analytics.

## 9. MVP Verification

- **Objective** — Establish repeatable release evidence.
- **Dependencies** — Phases 2–8 and an isolated demo target.
- **Scope** — FR-12–13 and review of all functional and non-functional requirements.
- **Deliverables** — Compose demo, clean-start instructions, CI evidence, measurements and remaining risk register.
- **Acceptance** — Reproduce the known pass and mismatch on a clean runner. Record each requirement's result and resolve release blockers before approval.
- **Testing** — Run the full [verification plan](testing-strategy.md), including negative security and restart scenarios.
- **Excluded** — Production certification and all post-MVP features.

## 10. Breaking Change Detection

- **Objective** — Explain compatibility impact between versions.
- **Dependencies** — Verified MVP and approved compatibility rules.
- **Scope** — Compare normalized specifications in consumer-relevant request and response directions.
- **Deliverables** — Version diff and located breaking, compatible or uncertain findings.
- **Acceptance** — Known removals and compatible additions match reviewed examples. Unknown changes remain visible.
- **Testing** — Paired fixtures, reversed comparisons and stable ordering checks.
- **Excluded** — Automated remediation and AI judgments.

## 11. CLI and CI/CD Integration

- **Objective** — Reuse checks in developer and pipeline workflows.
- **Dependencies** — Stable engine, phase 10 review and agreed exit codes.
- **Scope** — CLI commands, noninteractive authorization, consumer integrations and incremental JSON, JUnit and HTML exports.
- **Deliverables** — CLI, documented exit behavior, export schemas and example pipeline.
- **Acceptance** — CLI and dashboard agree on fixture outcomes. Missing approval prevents execution. Consumers can parse exports.
- **Testing** — Subprocess, exit code, export escaping and isolated pipeline tests.
- **Excluded** — Hosted runner fleet and AI services.

## 12. AI-Assisted Analysis

- **Objective** — Evaluate optional suggestions under explicit privacy controls.
- **Dependencies** — Phase 11 review and separate approval for providers, data handling and evaluation criteria.
- **Scope** — Opt-in failure explanations and proposed additional tests for human review.
- **Deliverables** — Isolated adapter, consent controls, evaluation corpus and provenance.
- **Acceptance** — Disabled mode makes no provider calls and preserves deterministic output. Suggestions require review before use.
- **Testing** — Mock providers, redaction, adversarial content, outage and quality evaluations.
- **Excluded** — Autonomous execution, credential disclosure and AI-controlled verdicts.

## 13. Advanced Development

- **Objective** — Extend coverage according to measured user needs.
- **Dependencies** — Reviewed preceding milestones and individual design approvals.
- **Scope** — Separate proposals for 3.1, composition, editing, environments, authentication, coverage, scoring, historical comparisons and plugins.
- **Deliverables** — Prioritized increments with per-feature ADRs, compatibility fixtures and migration notes where needed.
- **Acceptance** — Each approved increment meets its own published criteria and preserves existing supported behavior or documents an approved migration.
- **Testing** — Dialect conformance, regression, isolation and compatibility tests as applicable.
- **Excluded** — Unreviewed extensions, automatic infrastructure expansion and a single bundled rollout.
