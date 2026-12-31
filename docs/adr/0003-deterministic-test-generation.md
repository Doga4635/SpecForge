# ADR 0003 — Deterministic, bounded test generation

## Status

Determinism, bounded work and evidence-based expectations are approved requirements. The following algorithm, defaults and result representation are proposed.

## Context

Engineers need to reproduce a failure and compare suites without incidental order changes. Exhaustive combinations can overwhelm the engine. Request constraints alone cannot predict the response a service promises.

## Decision

Equivalent inputs must produce equivalent cases in stable order for the same generator version, effective configuration and seed. Record those inputs with the specification version. Follow the [support matrix](../requirements.md).

1. Normalize supported operations and schema constraints. Sort paths, methods, parameter locations, names and object keys by a defined byte order. Preserve meaningful sequence order. Avoid map iteration order, locale, current time and live network inputs.
2. Construct a minimal valid baseline. Vary one rule at a time in fixed category order of positive, negative and boundary, then by pointer, rule and candidate index. Validate each candidate against the intended constraints. Diagnose conflicting or inseparable rules.
3. Use fixed examples for supported formats. If selection needs randomness, use a versioned local algorithm with a recorded seed and stable per-operation derivation. Do not share mutable random state between workers.
4. Deduplicate equivalent request and expectation pairs while retaining rule provenance. Derive stable case identity from canonical logical inputs. Exclude timestamps, generated database IDs, credentials and execution order. Sort diagnostics deterministically too.
5. Bound work during traversal. Propose initial review values of depth 8, 10 array items, 256 generated code points per string, 50 cases per operation and 500 per suite. Also cap visited nodes, candidate attempts, reference expansions and total bytes independently of emitted cases. Apply trusted ceilings to configuration. These are proposed safety budgets, not measured capacity.
6. On a deterministic cap, emit the retained ordered prefix and a diagnostic naming the limit and affected scope. Report omitted operations. If interrupted by time or cancellation, mark generation incomplete and never cache it as a reproducible full suite.

### Request validity and response behavior

Keep the intended validity of the input separate from response assertions. Match an observed status to an exact documented response, then a documented default. Report an unmatched status as a contract violation when the response set can be evaluated. Check applicable media type and schema. An explicit approved case expectation can further constrain the result. Flag conflicts with the contract for review.

For example, a missing required field makes a negative case. If both 200 and 422 are documented without a rule tying either to that input, check the returned response against its definition. Record the missing rejection expectation as indeterminate. Do not assert 400, infer rejection from a list of codes or claim the service correctly rejected the input. Preserve any independent violation under the [outcome rules](../architecture.md).

## Alternatives considered

Unseeded sampling varies coverage but complicates replay. A full Cartesian product covers interactions at potentially prohibitive cost. Fixed examples alone miss edges.

## Trade-offs

Stable single-rule variants improve diagnosis but miss interacting faults. A global cap can favor earlier operations. Visible omissions let users assess that risk.

## Consequences

Version behavior changes, review golden fixture differences and compare serial and concurrent outputs. Reproducible cases cannot guarantee reproducible behavior from a stateful target.

## Revisit when

Measured coverage gaps justify pairwise selection, additional formats or separate exploratory modes. Preserve replay guarantees for deterministic runs.
