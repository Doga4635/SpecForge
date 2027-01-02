# Product requirements

The [initial parser](adr/0005-openapi-parser.md) implements part of FR-01 through FR-03. Task 009 supplies the [operation inventory](architecture.md#operation-inventory) for FR-03. Task 010 adds the [schema graph](architecture.md#normalized-schemas). Task 012 locates capability restrictions in valid normalized documents. Task 014 adds [source locations for rejected imports](import-diagnostics.md). Application import and user-facing inspection remain planned. The MVP ends with phase 9 of the [roadmap](roadmap.md). The detailed support subset and operational limits below are proposals for review.

## Goals and users

Backend engineers need repeatable evidence of contract drift while changing a service. QA engineers need reviewable cases that exercise constraints and expose missing expectations. Both need a clear distinction between service failures, tool failures and checks the contract cannot support.

### Core journeys

1. An engineer creates a project, uploads a revision, fixes any located errors and inspects the extracted operations before generating cases.
2. A QA engineer reviews boundary inputs, unsupported fields and expected responses. They select cases and explicitly approve a test target. A mutation needs separate authorization.
3. After a run, either user follows a failure from its report to the operation, version, case, expected rule and observed violation. They can regenerate the suite from recorded inputs after a fix.

## MVP functional acceptance

| ID | Capability | Evidence required for acceptance |
| --- | --- | --- |
| FR-01 | Import | Equivalent OpenAPI 3.0.x JSON and YAML fixtures produce the same operation inventory. Unsupported versions are identified. |
| FR-02 | Validate | Malformed documents, invalid structures and dangling internal references produce located diagnostics and block generation for invalid imports. |
| FR-03 | Inspect | Show paths, methods, effective parameters, request bodies, responses and schemas. Resolve internal references without network or file reads. |
| FR-04 | Positive cases | For supported satisfiable inputs, generate a valid minimal example and bounded optional variants. Check validity independently in tests. |
| FR-05 | Negative cases | Record the deliberately broken rule and input location. Verify the mutation violates that rule. |
| FR-06 | Boundaries | Exercise representable neighbors of supported limits, label validity and report truncated or unsupported coverage. |
| FR-07 | Execute | Only approved selections reach an authorized test target. Refusal, cancellation, limits and timeouts are observable. |
| FR-08 | Check responses | Controlled fixtures demonstrate distinct status, content type and schema violations and indeterminate expectations. |
| FR-09 | Report | Produce structured results and a readable summary with pass, fail, error and skipped totals that reconcile to selected cases. |
| FR-10 | Persist | After restart, load two revisions of one project and retrieve cases and results associated with the correct revision. |
| FR-11 | Dashboard | Complete all three journeys through an accessible basic UI including empty, loading, error and partial-result states. |
| FR-12 | Automated verification | Unit and isolated integration suites exercise both success and failure paths for the engine and adapters. |
| FR-13 | Local demo | From a clean checkout, documented Docker Compose steps reproduce a known compliant response and a deliberate mismatch against a local fixture. |

## Schema representation

The current [OpenAPI 3.0.x parser](adr/0005-openapi-parser.md) validates document structure. All instance evaluation and generation in the proposed matrix below remain future work.

| Feature | Stored for inspection | Deferred behavior |
| --- | --- | --- |
| Scalars | Explicit type or absence, format, nullable, readOnly, writeOnly, deprecated, defaults, examples and enums | Type inference, direction filtering, value selection and validation |
| Numbers and strings | Exact bounds and multiples, boolean exclusive bounds, length counts, raw patterns and formats | Numeric comparisons, Unicode character length checks, pattern compilation and format assertions. Lengths are not byte counts. |
| Objects and arrays | Properties, required names, all four additionalProperties states, items, count constraints and uniqueness | Payload construction, uniqueness and constraint enforcement |
| Sharing and composition | Named components, links, recursion, ordered alternatives, not and discriminator metadata | Flattening, alternative selection, discriminator dispatch and recursive generation |
| Other metadata | XML details, external documentation and vendor extension semantics are outside the graph | Retain source for later classification. Missing representation grants no execution support. |

Unsupported versions, invalid documents, prohibited references and exceeded limits fail import. A valid graph alone conveys no generation eligibility. Task 011 implements the [classification matrix](schema-capabilities.md#matrix) for planned request generation and response validation. Task 012 applies [operation eligibility rules](schema-capabilities.md#operation-eligibility) independently to those targets. An optional input can be omitted only as a restricted strategy. A usable response alternative preserves partial evidence. Full operation execution remains outside both assessments.

## Proposed initial support matrix

Use [OpenAPI 3.0 semantics](https://spec.openapis.org/oas/v3.0.3.html). Acceptance of a document for inspection does not imply executable coverage of every operation. Apply supported schema rules to generation and response checks where relevant.

| Area | Initial executable subset | Handling outside the subset |
| --- | --- | --- |
| Documents | One bounded JSON or YAML 3.0.x document, local fragment JSON Pointers with escaped tokens | Reject other versions and external references. Reject unresolved pointers. |
| Operations | Inspect all path operations. Merge parameters by name and location with operation overrides. Generate simple scalar path and header parameters, form-style scalar query parameters and JSON bodies. | Diagnose cookies, custom serialization, callbacks, multipart, binary bodies and unmet authentication requirements. Skip unsafe header cases. |
| Required and optional | Include required fields, omit optionals in the baseline, add one optional at a time. Omit one required value for a negative case. | Skip mutations that cannot be encoded unambiguously, such as removing a path segment. |
| Scalars and enums | Boolean alternatives, strings, bounded integers and finite decimal numbers. Pick the first valid enum member in declaration order and try an outside value. | Diagnose empty domains, unsupported precision or lack of an outside value. Never coerce types. |
| Numeric limits | Honor minimum, maximum and 3.0 exclusive flags. Try each bound and neighbors using unit steps for integers and a recorded decimal step for numbers. | Check candidates against all rules. Report gaps where precision or the step prevents useful samples. |
| Strings | Count Unicode code points. Try each length limit and adjacent nonnegative lengths. Propose date, date-time and UUID with fixed valid samples. | Diagnose patterns, unknown formats and lengths beyond budget. Treat format enforcement as an explicit policy. |
| Arrays and objects | Homogeneous items, minItems/maxItems and adjacent sizes, nested named properties, required lists and additionalProperties false | Diagnose uniqueness, schema-valued maps and unsupported combinations. Do not expand a Cartesian product. |
| Nullability | Test explicit null for a locally typed nullable field when all other rules permit it. Distinguish absence from null. | Diagnose ambiguous nullability. Do not add null to an enum by inference. |
| References and composition | Reuse resolved internal nodes with cycle detection. Stop optional recursion by omission where valid. | Diagnose recursive branches, unbounded required cycles, allOf, oneOf, anyOf, not and other unmodeled validation rules. |
| Responses | Exact status followed by default fallback, documented JSON content and supported schemas, bodyless responses | Diagnose unsupported media ranges, ambiguous matches and unsupported assertions. Preserve independently checkable findings. |

For a valid but unsupported construct, emit a stable diagnostic with operation, document pointer, rule, reason and affected check. Skip dependent cases or assertions. Never report complete coverage for a partial check. Invalid input and exhausted parser budgets stop import. See [generation decisions](adr/0003-deterministic-test-generation.md) for ordering, caps and expectation rules.

## Non-functional acceptance

| ID | Quality | Verification |
| --- | --- | --- |
| NFR-01 | Maintainability | Review the Go import graph for forbidden dependencies and run formatting and static checks on changed packages. |
| NFR-02 | Testability | Exercise each core stage without the dashboard or database using in-memory inputs or controlled HTTP fixtures. |
| NFR-03 | Determinism | Repeated runs in fresh processes with identical inputs, version, configuration and seed yield equal ordered case snapshots. |
| NFR-04 | Security | Every denied destination and unauthorized mutation in the [security suite](security.md) results in zero requests to the prohibited service. |
| NFR-05 | Reliability | Fault injection proves bounded cancellation, resource cleanup and explicit outcomes for interrupted work. |
| NFR-06 | Performance | Measure import time, generation time, allocations and peak memory on fixed small and near-limit fixtures. Record environment and variance before proposing thresholds. |
| NFR-07 | Extensibility | Demonstrate a new supported rule through a focused engine fixture without changing transport or database logic for unchanged data shapes. |
| NFR-08 | Portability | Run the same demo on a developer machine and a clean CI runner using documented prerequisites. |
| NFR-09 | Observability | Correlate a run with stage durations, counts and diagnostic codes using a run ID without exposing payloads. |
| NFR-10 | Accessibility | Complete journeys by keyboard, verify focus and accessible names, check contrast in both modes and provide text alongside outcome colors. |
| NFR-11 | Reproducibility | Rebuild the demo using tracked manifests, lockfiles and fixtures. Compare logical results excluding runtime metadata. |
| NFR-12 | Privacy | Seed sensitive markers and verify their absence from logs, report views and unrelated project reads. |

Release review requires evidence for every row and documented residual risks. No performance baseline or production readiness is claimed.

## Dashboard direction

Use a minimalist responsive professional layout with dark navy and violet, dark by default and a light mode. Start with background `#0B0F19`, surface `#151B28`, primary `#8B5CF6`, accent `#22D3EE` and primary text `#E2E8F0`. Validate each foreground/background pairing. Propose Inter for interface text and JetBrains Mono for technical data. Keep long paths, schema pointers and expected versus actual values readable at narrow widths.

## Assumptions and constraints

Assume a trusted operator with an isolated non-production service for the first demo. Multi-user deployment requires an approved access model. Use the [approved stack](adr/0002-technology-stack.md). No automatic execution on import, external reference loading or external AI processing in the MVP. A basic approved target configuration is necessary before execution. A general environment manager is deferred.

## Post-MVP backlog

- OpenAPI 3.1, advanced schema composition, manual test editing, environment management and advanced authentication configuration.
- Specification version comparison, breaking change detection, API coverage analysis, API quality scoring and historical result comparison.
- CLI tooling, consumer CI/CD integrations and JUnit, JSON and HTML report exports. The MVP uses structured internal results and a readable view.
- Optional AI-assisted test generation and failure analysis, plus plugin and extension mechanisms.
