# ADR 0007 — Offline generation contracts

## Status

Task 015 implementation for owner review under [ADR 0001](0001-modular-monolith.md) and [ADR 0003](0003-deterministic-test-generation.md). Limits and representation remain provisional. Phase 4 development is authorized. Task 016 applies these contracts to [individual schema values](../schema-values.md).

## Context

The [specification core](../architecture.md#located-analysis) returns a finite graph, effective declarations and independent assessments for requests and responses. A graph ID or normalized index has meaning only within its unchanged document. Even a supported schema can be unsatisfiable. FR-04 through FR-06 need independently verifiable cases and omissions.

## Decision

[Generation](../../backend/internal/core/generation) imports specification in one direction. Application services must check Parse errors and retain an immutable revision. Call Prepare with context and the successful Document. It checks metadata, ordered operation identities and declaration associations, and derives fresh capabilities, sites and eligibility through Analyze. Preparation checks literal path slots against declarations and rejects case-insensitive response header collisions. The template check mirrors the private Phase 3 rule for normalized identities. Keep both aligned on parser changes. Check errors before use. Failure returns zero Analysis. ErrInput covers inconsistent inputs, including wrapped ErrGraph. Handle both specification.ErrLimit and generation.ErrLimit as exhaustion. Context errors remain observable.

Preparation borrows the document synchronously. The caller owns the analysis and keeps it paired with that revision. A Document has no proof of origin. Structural checks cannot detect every fabricated graph or a same-shaped substitution. Never accept deserialized models from a client. No source revalidation, graph expansion or new reference resolution occurs. Inspect both aggregate and site restrictions under the [existing policy](../schema-capabilities.md#operation-eligibility). NotApplicable leaves an input-free baseline possible. Limited requires an explicit treatment of gaps. Preserve Unknown and Unsupported without claiming coverage.

### Case and request

A Case carries a future stable ID, title, category, validity, logical Request, Expectation and ordered Origins. The operation key is its path template and uppercase method within the suite revision. The optional OpenAPI operationId remains on the document. Request.Parameters has one slot per effective parameter in normalized order, including absent values. Read location and name from that declaration for cookie, header, path and query values. Keep the body and media type together, both absent or both present. Task 017 binds slot count, operation, declaration order and media to the same revision. Omitting a parameter leaves its zero slot in place. The [offline builder](../request-construction.md) keeps serialized components separate from logical slots. A second shared allowance equal to TotalBytes bounds encoded components across requests, independently of the existing logical JSON allowance. Nothing resolves hosts, constructs destinations, retrieves credentials or grants consent.

Value wraps immutable specification.JSONValue. Zero is absent. NewValue accepts one strict JSON value including null, false, zero, an empty string, array or object. It rejects duplicates, malformed Unicode and trailing data. Formatting normalizes whitespace, string escapes and member order using jsontext RFC 8785 key ordering. Arrays retain order. Number spellings survive unchanged. Compare numeric meaning separately under an exact arithmetic policy in Task 016. A malformed JSON token cannot model a schema violation. Use well-formed JSON of an inappropriate type or value. Representation checks establish no instance validity.

Positive, negative and boundary describe strategy. Valid means all relevant supported constraints have been established for the represented input. Invalid means a deliberate violation has been demonstrated. Unverified covers unresolved validity, including unhandled constraints. A positive label proves nothing and either side of a boundary may be valid. Preserve independent gaps even when a violation is known.

Each origin records an engine reason, optional rule, one-based request site and relative JSON Pointer into that input, including an intended missing member. Zero site means an operation-wide reason. Use the selected site's SchemaUse for normalized location, target and graph ID. Follow the graph for nested rules. Keep multiple origins after deduplication. No invented source coordinates. Cap origins per case and site ordinals at 20,000, reason and rule at 128 bytes each and relative pointers at 8,192 bytes, following the scale of the specification record and diagnostic limits.

ValidateMetadata also caps combined pointer, reason and rule text at 4,194,304 bytes per case, counting repetitions. This mirrors the normalized string ceiling. A 20,000-entry count alone could allow 168,960,000 bytes. The text limit returns ErrLimit. Malformed metadata returns ErrModel. Paths must be valid UTF-8 templates within the source byte ceiling. Reasons, supplied rules, policy IDs and present media labels must be nonblank UTF-8. Labels alone establish neither policy approval nor media compatibility.

### Expectations and outcomes

Documented alternatives reference operation response keys in byte order. Preserve 100–599, 1XX–5XX and default. Conditional checks inherit the declaration's provenance. Status tests membership in the evaluable set, media and schema checks depend on a matching response. A declaration can carry no planned checks. The list never requires every status to occur. Exact and default matching policy follows ADR 0003. Range selection remains undecided. An explicit exact status requires a nonempty policy ID. Keep conflicts visible for later review. Without a policy, the response to this input remains unestablished even with documented alternatives. Neither validity nor category implies 200, 400 or any other status.

Suite carries revision identity, engine version, effective configuration, cases, diagnostics and one outcome. Complete and Partial both require cases. Complete covers the selected supported plan. Partial records strategy gaps. NoEligible and InvalidInput forbid cases. NoEligible means zero producible cases after assessment. Distinguish unavailable operations from eligible operations without constructible candidates through IneligibleOperation and StrategyLimitation diagnostics. Interruptions take precedence over NoEligible. ResourceLimited and Cancelled can retain an empty or nonempty incomplete prefix. Never cache an interruption as complete. Early configuration, preparation or context errors can return before a suite exists.

Diagnostic uses fixed messages under 128 bytes. InvalidConfig and InconsistentInput are fatal. LimitReached signals truncation. UnsupportedCapability, IneligibleOperation and StrategyLimitation identify coverage gaps. Optional operation identity scopes the diagnostic. One-based site and finding positions reference OperationAnalysis.Sites and Site.Diagnostics, with zero for absence and maxima 20,000 and 8,192. A finding preserves its original reason, definition and originating node, which can differ from the use root. Keep paths and all source data out of messages and logs. ImportFailure remains separate.

Output structs and slices belong to their creator. Copies of slices share storage. Freeze results when shared and clone slices before editing. Local validators check metadata shape, diagnostic scope, assertion order and outcome cardinality. Task 021 must bind positions, response keys and parameter counts to the revision, reconcile omissions and enforce suite-wide limits. No output struct is trusted input to Prepare.

### Limits and cancellation

Config.Effective fills each omitted or zero field independently. Reject negatives, values above these inclusive ceilings and effective per-operation counts above the suite count. There is no unlimited value. No operation filter, seed or enabled-strategy setting exists.

| Field | Default | Ceiling | Unit and rationale |
| --- | ---: | ---: | --- |
| CasesPerOperation | 50 | 100 | Cases retained per operation. Allow twice the ADR 0003 proposal for local experiments. |
| TotalCases | 500 | 1,000 | Cases retained per suite, same headroom |
| Depth | 8 | 16 | Nested JSON containers, scalar depth zero. Twice the proposed depth stays below 32 active graph nodes. |
| TotalBytes | 1,048,576 | 4,194,304 | Generated JSON bytes across a suite, counting repeated values. Match source and normalized string budgets. |
| Diagnostics | 256 | 8,192 | Generation messages per suite. Start small for review and cap at the located finding allowance. |
| Work | 20,000 | 80,000 | Charge each candidate attempt, visited node and traversed link including retries and discarded work. Start at one analysis traversal allowance and permit four. |

NewValue independently caps raw JSON at 131,072 bytes, matching the graph annotation allowance for a single conversion, and 16 containers before sorting. The single-owner Budget accepts 1 through 4,194,304 units, the largest ceiling above. Copies share one remaining allowance. Keep mutation synchronous under one owner. Use separate counters after configuration validation. Consume positive units before work or allocation. Exact exhaustion succeeds. Reject excess before subtraction without changing state. Zero and negative charges fail. Depth is a nesting guard, not cumulative work.

Charge each origin against shared work and reserve cumulative origin text against a separate suite allowance before creating or copying metadata. A per-case validation check cannot protect allocations made before validation. Task 021 must bound retained provenance across cases, including merges. Review the suite ceiling before assembly. JSON bytes exclude metadata, slice storage, sorting and temporary allocations.

Future entry points take context first and check before planning, within traversals and between candidates. Prepare passes context to Analyze and checks inventory traversal. Small synchronous counters have no context. Deterministic exhaustion must retain ordered omissions and identify the affected limit. Reserve diagnostic room for truncation. These are logical safeguards. Task 016 integrates individual values with shared counters and cancellation. Suite integration and peak memory measurements remain open.

### Determinism

For equivalent normalized inputs, effective settings and engine version use byte order by path then method. Order cases by positive, negative, boundary, normalized site, pointer, rule and candidate index. Order origins by site, pointer, rule and reason. Sort diagnostics by operation (global first), site, finding and code. Within each response order checks by status, media and schema. No time, random state, environment, pointer address or map iteration enters identity. Task 021 owns ordering, deduplication by operation, logical request and expectation, and versioned stable IDs from canonical logical inputs. Preserve revision association separately. No ephemeral IDs, credentials or execution metadata.

## Alternatives considered

- Accepting cached analysis would save work but allow stale same-shaped associations. Recompute once per preparation. Deep copying an entire graph would increase memory without authenticating its origin.
- Dynamic maps and generic JSON decoding risk ambiguous absence, mutable values and rounding. Immutable text costs bounded parsing and sorting. Parameter positions avoid duplicate names and locations but require the original revision.
- A single expected status would conflate contract alternatives with policy. Independent provenance preserves uncertainty at the cost of explicit conflict handling later.

## Consequences

Review limits against measured workloads before release. Execution policy, target and mutation authorization, HTTP dispatch and response validation stay separate. See the [remaining tasks](../roadmap.md#4-test-case-generation-engine). Revisit for new dialects, replay across normalization versions or evidence of excessive preparation cost.
