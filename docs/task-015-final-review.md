# Task 015 final review and verification

## 1. Executive summary

On 2027-01-02 the local review found and corrected association, metadata and accounting weaknesses in the [generation foundation](../backend/internal/core/generation). All 45 foundation criteria pass for their stated scope. The review closes the cancellation evidence gap. No generation strategy, application integration or execution is present. Owner approval remains pending.

## 2. Initial repository state

Branch `feat/test-case-generation-engine` at `3b1034e6dd34614e34dc1e92024c5522723c49fc`, subject “feat(core): add located import diagnostics and close phase 3 core validation gaps”. Both Phase 3 refs agreed. The five modified and eight untracked files matched the brief. The index was empty. The unreviewed tree reproduced 10 generation tests, 17 subtests and statement coverage of 98.6% for generation and 88.0% for specification.

## 3. Review scope and method

Compared the original assignment and completion report with the engineering instructions, product and architecture documents, [phase plan](roadmap.md#4-test-case-generation-engine), security and test strategy, ADRs 0001–0007, [capability policy](schema-capabilities.md), [import contract](import-diagnostics.md), Phase 3 evidence and actual Go sources and tests. Inspected untracked files separately. Used the existing parser fixtures and deliberately edited normalized records to probe the caller boundary. Reproduced failures before production edits and repeated verification after correction.

## 4. Findings by severity

No critical or high findings. The first four rows were reproduced by tests against the original implementation. The budget finding concerns defensive enforcement of the single-owner contract.

| Severity | Type | Finding and root cause | Disposition |
| --- | --- | --- | --- |
| Medium | Association defect | Required flags and ordering passed with missing or renamed path slots. Byte ordering also allowed ETag and etag on one response. | Corrected |
| Medium | Accounting risk | A value copy duplicated the remaining integer and could spend the same allowance twice. | Corrected |
| Medium | Resource weakness | Per-origin ceilings multiplied to 168,960,000 bytes of logical text per case. No cumulative check existed. | Added local bound. Suite enforcement remains future work. |
| Low | Metadata defect | Presence and length checks accepted invalid UTF-8, blank labels and malformed template braces. | Corrected |
| Low | Missing verification | Cancellation returns inside both inventory loops had no deterministic test. | Covered without production hooks |
| Informational | Caller trust | Same-shaped edits can remain internally consistent. A normalized document has no authenticity marker. | Retain the unchanged parser result |
| Informational | Deferred binding | Standalone case and diagnostic validators cannot establish revision membership or coverage. | Tasks 017 and 021 |

## 5. Corrections applied

[Input checks](../backend/internal/core/generation/input.go) compare literal template names with required path declarations and check folded response header uniqueness. Repeated expressions can share one declaration. Request header identities retain Phase 3 case sensitivity. [Budget](../backend/internal/core/generation/config.go) copies share private capacity. [Local validation](../backend/internal/core/generation/model.go) checks text, template shape and aggregate origin bytes. [ADR 0007](adr/0007-generation-domain.md) records the revised semantics. No specification change was needed.

## 6. Generation input trust boundary

Prepare checks cancellation, supported 3.0.x spelling and required metadata. Analyze enforces node IDs, link ranges and reference prefixes, additionalProperties shape, traversal and finding limits, and the operation, target, location and schema of each generated usage. Preparation checks ordered unique paths and methods, path membership, parameter location/name order, path slots, schema versus single content representation, ordered body and response media, nonempty responses, status keys and header associations. ErrInput wraps ErrGraph where applicable. Both limit sentinels and context errors retain classification. Failures discard analysis.

A fabricated document with plausible metadata and no operations can resemble an empty contract. Replacing an in-range link can also pass. TestPrepareDerivesCurrentAnalysis changes a path schema to the recursive node and observes the new Unsupported assessment. No stale assessment is accepted as input. The parser remains responsible for source structure, reference resolution, styles, scalar contents and aggregate source bounds. A caller can construct Go structs or invoke Analyze directly. Future entry points must call Prepare internally on the unchanged successful parse and check errors. No application selection gate is established.

## 7. Cancellation review

TestPrepareCancellation counts Err checks during a successful catalog preparation, then cancels synchronously at each observed checkpoint in a separate run. The fixture includes multiple operations and an empty path. Each interruption returns context.Canceled and zero Analysis. This covers entry, classification and analysis, paths, operations and the final check before publication. No timer or scheduler assumptions. Cooperative checks are adequate for the bounded local pass. One operation scan can finish before cancellation is observed. There is no wall-clock guarantee or protection against cancellation after the final check.

## 8. Logical values and ownership

Zero Value means missing. Null, false, zero, empty strings, arrays and objects stay present. The raw 131,072-byte check precedes decoding. Token depth is capped at 16 containers before sorting. Strict decoding and formatting reject invalid UTF-8, surrogate errors, duplicate decoded keys, bad escapes and extra values. Minimal string escapes and reordered keys preserve array order and number tokens, including exponent case and trailing zeros. Boundary tests include U+2028 and escaped control characters. No expansion beyond the raw bound was observed. The wrapper and accessor use immutable strings. Source and accessor byte copies were mutated without changing the stored value. Exact comparison and arithmetic remain open.

## 9. Logical requests and domain invariants

TestEffectiveSlots distinguishes cookie/session, header/X-Token, path/id, query/filter and query/id. An omitted required slot and an explicit null can coexist. A missing body cannot carry media and a present body needs a nonblank label. Task 017 must bind the correct operation, slot count, order and declared media, including serialization restrictions. Task 021 must recheck revision associations. A wrong operation or shifted slice can pass local shape checks. Category and validity are independent across all nine combinations. Strategies must establish evidence for each claim. Missing required input can be intentional. Stable identity and deduplication belong to Task 021.

## 10. Response expectations and suite outcomes

Documented exact, class and default keys are ordered alternatives. Status, media and schema assertions are conditional, unique and ordered. Configured status requires a 100–599 value and nonblank policy identity. Explicit policy may conflict with documented evidence. Retain both for review. Empty expectations establish nothing. No input label implies 200, 400 or any outcome.

Complete and Partial require cases. NoEligible and InvalidInput require none. NoEligible can describe no eligible operations or zero producible candidates, distinguished by IneligibleOperation and StrategyLimitation diagnostics. UnsupportedCapability records gaps. ResourceLimited and Cancelled allow empty or nonempty prefixes. ValidateOutcome only checks cardinality. Task 021 must reconcile diagnostics and completeness.

## 11. Configuration and resource accounting

| Allowance | Default | Inclusive ceiling |
| --- | ---: | ---: |
| Cases per operation | 50 | 100 |
| Cases per suite | 500 | 1,000 |
| Container depth | 8 | 16 |
| Suite JSON bytes | 1,048,576 | 4,194,304 |
| Diagnostics | 256 | 8,192 |
| Work units | 20,000 | 80,000 |

All six provisional settings are unchanged. Zero resolves independently. Negative values, excess and effective per-operation counts above total fail. Only finite positive allowances through 4,194,304 are constructible. Zero capacity denies work. Positive charges check remaining units before subtraction. Rejected debits leave state unchanged. Copies share capacity under one synchronous owner. Creating multiple independent budgets for a single allowance would still be incorrect.

Keep 20,000 as an outer origin count ceiling. The new 4 MiB per-case bound counts every pointer, reason and rule byte including repeated strings. This matches the Phase 3 normalized text scale and bounds local validation work. At 1,000 cases even this could permit 4,194,304,000 logical bytes without shared accounting. Future producers must charge origins to shared work and a separate cumulative text allowance before allocation. JSON bytes exclude diagnostic and provenance storage, slice capacity, maps, temporary buffers and sorting overhead. No process memory or throughput claim follows.

## 12. Diagnostics and traceability

Six allowlisted codes yield fixed messages within 128 bytes. Unknown codes fail validation. An operation is mandatory for capability, ineligibility and strategy gaps. Configuration errors are global. One-based site and finding positions are bounded at 20,000 and 8,192. Zero means absent. A finding requires a site, which requires an operation. Relative pointers follow RFC 6901 within 8,192 bytes. Reasons and optional rules are bounded at 128 bytes each. Multiple origins can survive later merging. Actual site, finding, rule, target and revision membership require Task 021. Only validated codes and fixed messages are safe for logs.

## 13. Determinism

Reordered JSON and YAML yield equivalent preparation. Mutating a returned diagnostic does not change another analysis or its input. Configuration resolution is idempotent. Lookup maps are never traversed to order results. No random, time, environment or pointer-derived identity is used. Output slices remain caller-owned and must be cloned before independent edits. Full ordered snapshots await assembly.

## 14. Architecture and dependencies

Generation imports context, encoding/json/jsontext, errors, fmt, io, regexp, strings, unicode/utf8 and specification. The project-local dependency closure contains only generation and specification. Existing kin-openapi brings transitive net/http and os. Generation performs no outbound I/O, credential access, target resolution, persistence or AI calls. No reverse dependency, new module, speculative provider interface or execution permission was introduced.

## 15. Regression tests

The eight additions are TestBudgetCopiesShareAllowance, TestPrepareCancellation, TestPrepareAssociations, TestEffectiveSlots, TestPrepareDerivesCurrentAnalysis, TestMetadataText, TestOriginTextBudget and TestStrictValueRepresentation. The new association table adds six subtests. The focused pre-fix run failed on copied capacity, renamed and missing slots, folded header aliases, metadata and excessive provenance. The corrected suite passed.

## 16. Coverage

Generation reached 100.0% statement coverage across 20 listed functions. Specification remained at 88.0%. The final specification coverage command used its cache. The uncached baseline and final uncached regression runs passed with specification unchanged. Statement coverage cannot establish all branches, valid semantics, allocation bounds or application integration.

## 17. Verification evidence

Go 1.27.5 darwin/arm64. The sandbox denied TestOffline a loopback bind during the initial `go test -count=1 -cover ./internal/core/...` and denied cache access during focused `go vet .`. Both passed on authorized retries. Full verification used the required local listener and cache access. A source lookup for pointer.go missed the toolchain file. `go doc -src encoding/json/jsontext.Pointer.IsValid` confirmed the escape and UTF-8 checks.

| Command | Outcome |
| --- | --- |
| make backend-check | PASS including vet, tests, race, module checks and API build |
| go test -v ./internal/core/generation | PASS, 18 tests and 23 subtests |
| go test -count=1 ./... | PASS, five packages |
| go test -race -count=1 ./... | PASS, five packages |
| go test -count=20 ./internal/core/generation | PASS, 0.535 s |
| go test -count=20 ./internal/core/specification | PASS, 3.005 s |
| go test -cover ./internal/core/generation | PASS, 100.0% |
| go test -cover ./internal/core/specification | PASS, 88.0% |
| go test -coverprofile=/tmp/specforge-generation-task015.out ./internal/core/generation | PASS, 100.0% |
| go tool cover -func=/tmp/specforge-generation-task015.out | Inspected function results |
| go list -f '{{.Imports}}' ./internal/core/... | Direct imports inspected |
| go list -deps ./internal/core/generation | Full closure inspected |
| go mod verify | All modules verified |
| go mod tidy -diff | Empty diff |
| gofmt -l . | Empty output |
| git branch --show-current | Expected branch |
| git log -3 --oneline --decorate | 3b1034e, 4c26a51, c98a8dc |
| git diff --check | PASS |
| git diff --stat | Five tracked files, 38 insertions and seven deletions |
| git status --short | See section 24 |
| git ls-files --others --exclude-standard | Nine files including this report |
| git diff --cached --stat | Empty |
| git diff --exit-code HEAD -- backend/go.mod backend/go.sum | Exit 0 |
| git diff --exit-code HEAD -- backend/internal/core/specification | Exit 0 |
| git diff --exit-code HEAD -- docs/requirements.md | Exit 0 |

Untracked whitespace, local link targets and relevant heading fragments checked separately. Extended fuzz campaigns, benchmarks, new scans, hosted CI and infrastructure tests were outside this foundation review.

## 18. Original acceptance criteria

All assessments apply to Task 015 only.

| # | Criterion | Assessment and evidence |
| --- | --- | --- |
| 1 | Branch and commit | PASS, both Phase 3 refs and expected HEAD agree |
| 2 | Initial tree and index | PASS, original clean baseline recorded and review started with the exact 13-file inventory and empty index |
| 3 | Phase 3 contracts and requirements | PASS, sections 3 and 6 |
| 4 | Dedicated generation core | PASS, seven Go files in generation |
| 5 | One-way dependency | PASS, both go list inspections |
| 6 | Transport independence | PASS, Request uses logical values only |
| 7 | ADR | PASS, ADR 0007 reviewed and updated |
| 8 | Normalized input | PASS, Prepare accepts specification.Document |
| 9 | Association rejection | PASS, TestPrepareInconsistent and TestPrepareAssociations within the unchanged-document contract |
| 10 | Raw OpenAPI excluded | PASS, no raw import parameter or parser in production generation |
| 11 | Case semantics | PASS, Case and ValidateMetadata |
| 12 | Three categories | PASS, TestCaseMetadata |
| 13 | Independent validity | PASS, all nine combinations accepted and unknown labels rejected |
| 14 | Request representation | PASS, TestEffectiveSlots and body pairing checks |
| 15 | Missing versus null | PASS, TestValue and TestEffectiveSlots |
| 16 | Exact numeric spellings | PASS, TestValue and TestStrictValueRepresentation |
| 17 | Ownership | PASS, buffer and accessor mutation and independent analyses |
| 18 | Expectations independent | PASS, separate Expectation field and validation |
| 19 | Conditional alternatives | PASS, ordered exact, range and default fixture |
| 20 | Unknown behavior | PASS, empty Expectation accepted |
| 21 | Assertion provenance | PASS, response keys and paired configured policy |
| 22 | Suite outcomes | PASS, TestOutcomes checks both cardinalities for each outcome |
| 23 | Bounded diagnostic semantics | PASS, TestDiagnostics checks all codes, scope and message safety |
| 24 | Traceability | PASS, TestPrepare verifies body site, graph node and definition |
| 25 | Configuration validation | PASS, TestConfig including invalid combinations |
| 26 | Defaults and ceilings | PASS, section 11 and ADR 0007 |
| 27 | Bounded accounting | PASS, TestBudget and shared-copy regression |
| 28 | Overflow and invalid increments | PASS, MinInt, MaxInt, zero, excess and subsequent exact charges |
| 29 | Cancellation | PASS, TestPrepareCancellation interrupts every observed catalog checkpoint and rejects partial analysis |
| 30 | Implemented determinism | PASS, equivalent fixtures, lexical tests and repeated suites |
| 31 | Authorization separate | PASS, no authorization flag or execution path |
| 32 | No new service dependencies | PASS, inspected closure and module diffs |
| 33 | Strategy exclusion | PASS, no generation algorithms or placeholder success |
| 34 | Focused unit tests | PASS, config_test.go and model_test.go |
| 35 | Integration tests | PASS, catalog, operations and invalid import |
| 36 | Backend regressions | PASS, all five packages uncached |
| 37 | Race and repeat runs | PASS, section 17 |
| 38 | Dependencies and formatting | PASS, vet, verify, tidy, gofmt and whitespace checks |
| 39 | Scope documented | PASS, roadmap, ADR and deferred responsibilities below |
| 40 | Requirement wording | PASS, requirements diff empty |
| 41 | Phase 3 acceptance | PASS, README and roadmap preserve limited local scope |
| 42 | Foundation controls | PASS, no infrastructure or policy files changed |
| 43 | FR-02 classification | PASS, full MVP remains PARTIALLY VERIFIED |
| 44 | Scope integrity | PASS, section 20 inventory |
| 45 | Repository restrictions | PASS, HEAD and empty index preserved, no publication or branch activity |

## 19. Final review gates

Each PASS covers the foundation boundary described in the evidence column. Remaining items require the named later consumer or assurance activity.

| # | Gate | Assessment | Evidence, finding and correction | Residual limitation and reason it does not block Task 016 | Blocks 016 |
| --- | --- | --- | --- | --- | --- |
| 1 | Baseline | PASS | Matching commit, inventory and index | Existing changes were the intended review input | No |
| 2 | Input trust | PASS | Real parser fixtures and in-range edit demonstrate fresh analysis | Origin requires a trusted caller, available in offline core tests | No |
| 3 | Associations | PASS | Fixed slot mismatch and folded duplicates, tested graph errors | Same-shaped edits need revision control in the application | No |
| 4 | Cancellation | PASS | Added checkpoint sweep with empty failures | Cooperative latency has no SLA, future loops own checks | No |
| 5 | Values | PASS | Strict Unicode, precision and boundary tests | Exact arithmetic belongs to 016 | No |
| 6 | Ownership | PASS | Immutable text and isolated analyses | Callers can retain immutable inputs throughout local work | No |
| 7 | Requests | PASS | Four locations, same-name omission and media pairing | Binding and encoding first needed in 017 | No |
| 8 | Category and validity | PASS | Nine combinations, no inferred proof | Strategies will establish instance evidence | No |
| 9 | Expectations | PASS | Fixed blank policy identity, verified ordering | Selection deferred to 021 and validation to Phase 6 | No |
| 10 | Outcomes | PASS | Six cardinality tests, clarified zero producible cases | Reconciliation requires 021 assembly | No |
| 11 | Configuration | PASS | Effective defaults and bounds preserved | Provisional values suffice for bounded development | No |
| 12 | Accounting | PASS | Shared copies and aggregate origin validation corrected | Suite counters must be integrated before accumulation | No |
| 13 | Diagnostics | PASS | Fixed malformed labels, tested pointers and ordinals | Revision membership requires a bound case in 021 | No |
| 14 | Determinism | PASS | Reordered fixtures, exact values and repeats | Generated snapshots require actual generation | No |
| 15 | Architecture | PASS | Closure verified, no execution | Existing parser dependencies remain offline | No |
| 16 | Regression verification | PASS | Commands in section 17 passed | Extended performance and fuzz work deferred to hardening | No |
| 17 | Documentation | PASS | ADR aligned, roadmap and links checked | Representation and budgets remain open for owner review | No |
| 18 | Security and restrictions | PASS | No controls changed, no execution or publication | Separate Phase 2 blocker permits authorized offline core work | No |

## 20. Changed files

Relative to HEAD, five tracked edits remain in README.md, docs/architecture.md, docs/roadmap.md, docs/security.md and docs/testing-strategy.md. The seven new files under backend/internal/core/generation are config.go, config_test.go, diagnostic.go, input.go, input_test.go, model.go and model_test.go. The other new files are docs/adr/0007-generation-domain.md and docs/task-015-final-review.md.

This review changed config.go, config_test.go, input.go, input_test.go, model.go, model_test.go and ADR 0007, and added this report. The initial tracked edits and diagnostic.go were retained.

## 21. Remaining limitations

The [Phase 3 review](task-014-final-review.md#20-fr-02-independent-assessment) remains historical. The owner accepted its local technical scope and authorized Phase 4 development. Full MVP FR-02 stays PARTIALLY VERIFIED because some failures lack precise locations and the application gate is unverified. FR-04 through FR-06 remain open. The foundation supplies representations and local checks. It cannot establish generated coverage, application authenticity, memory isolation, schema validity or service behavior.

## 22. Task 016 readiness

No blocking foundation defect remains for offline schema value work. Preparation, exact JSON text, the document-local graph, independent support levels, fixed diagnostic codes and finite counters are available. This assessment grants no authorization to begin.

| Task | Outstanding obligations |
| --- | --- |
| 016 | Establish exact arithmetic, supported precision, satisfiability and validity evidence. Inspect aggregate and site restrictions. Bound recursion, reference visits, candidates, depth, strings, arrays and bytes before construction. Propagate cancellation and report unsupported rules with actual sites. |
| 017 | Bind slots and media to operations, cap construction and serialization allocation, retain omission semantics. |
| 018–020 | Charge attempts including rejections, candidate and origin work, per-operation limits and retained bytes. Establish positive, violation and boundary evidence separately. |
| 021 | Enforce suite totals including cumulative provenance and diagnostics, bind revision and finding references, reserve truncation evidence and reconcile outcomes. Own stable ordering, IDs, explicit policy conflicts and deduplication. |
| 022 | Verify integrated cancellation, cutoffs, fresh-process replay and measured temporary and retained costs. Review ceilings and gaps before phase acceptance. |

Exact decimal step and precision policy, per-string and array limits, cumulative suite metadata ceiling and range response policy remain open. None is needed to verify the current foundation.

## 23. Foundation security blocker

PostgreSQL findings remain unresolved. Reevaluation stays January 7, 2027. No image pins, workflows, scanner settings, thresholds or exceptions changed. No current vulnerability clearance, hosted CI approval or main integration authorization is implied.

## 24. Final Git status

The original branch and HEAD remain unchanged. Five tracked files are modified and nine files are untracked. The index is empty. No staging, commit, push, merge, branch change or pull request modification occurred. Task 016 was not started.

## 25. Final verdict

**READY TO COMMIT WITH DOCUMENTED NON-BLOCKING LIMITATIONS, PENDING PROJECT OWNER APPROVAL**
