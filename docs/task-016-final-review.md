# Task 016 final engineering review

## 1. Executive summary

Local review on 2027-01-02 found and corrected diagnostic attribution, cancellation accounting and enum work charging issues. The supported subset remains unchanged. The recommendation is ready for project owner manual verification with documented limitations. No owner acceptance is recorded.

## 2. Initial repository state

Branch `feat/test-case-generation-engine` tracked `origin/feat/test-case-generation-engine`. Both resolved to `694fc02b98eb2685cc4ce6104119ba512040e547`, the Task 015 commit `feat(core): establish test case generation domain and resource accounting`. The expected seven tracked edits and eight new files were present. No unrelated changes or staged files were found. The comparison used local references.

## 3. Complete source review

Reviewed the [generation package](../backend/internal/core/generation), including prior tests and the tracked model diff. Compared [construction](../backend/internal/core/generation/construct.go), [evaluation](../backend/internal/core/generation/evaluate.go), [arithmetic](../backend/internal/core/generation/decimal.go) and [publication](../backend/internal/core/generation/generator.go) with [requirements](requirements.md), [capabilities](schema-capabilities.md), [ADR 0007](adr/0007-generation-domain.md) and the [Task 015 review](task-015-final-review.md). Traced schema indexing, aggregation, site construction, location validation and eligibility in [specification](../backend/internal/core/specification). Reviewed the new files separately from Git's tracked diff. The original implementation report supplied comparison figures only.

## 4. Findings by severity

No CRITICAL or HIGH defect was confirmed. The following issues were corrected locally. The fuzz observation and residual constraints below are INFORMATIONAL and do not prevent manual verification or later integration within policy.

## 5. Corrections and regression tests

| Severity | Original behavior and cause | Correction and impact | Evidence |
| --- | --- | --- | --- |
| MEDIUM | Traversal left the last child ID active. A subsequent parent failure could blame another definition. Object construction could also descend with no space for the next value. | construct.go and evaluate.go restore the enclosing definition after handled child outcomes. Check remaining space before descent and identify conflicting child flags at the child. | TestFailureScope reproduced definition 2 instead of 1 on an eight-byte allowance, then passed. |
| MEDIUM | Site.Context pointer exhaustion was reported globally as output byte exhaustion. An early zero-ID return also skipped the located missing-schema finding. | generator.go keeps validated usage on location_limit and examines site diagnostics before the zero-ID fallback. Invalid associations remain rejected. | TestFailureScope reproduced both omissions and now verifies the site, finding, reason and descendant policy evidence. |
| LOW | The last cancellation observation came after the retained origin debit. An interrupted call could consume text capacity without returning metadata. | generator.go observes cancellation before either retained charge. Performed work remains spent. | TestInterruptEveryCheckpoint in exercise_test.go failed at checkpoint 140 before correction. It now checks both counters at every observed interruption. |
| MEDIUM | Numeric enum token comparisons skipped the documented per-64-byte parsing charge. Converting an enum string to mutable bytes preceded its formatting charge. | evaluate.go accounts for both number spellings and charges formatting before copying the enum entry. This closes an accounting gap within already bounded inputs. | TestDecimalEdges in decimal_test.go requires rejection with 16 units and two 1,024-digit operands. TestEnumLimits and TestAllowances cover rejected work and capacity. |

## 6. Exact arithmetic

Decimal grammar excludes ratios, hexadecimal forms and non-finite tokens. The exponent is checked before Rat.SetString. Div on a positive denominator gives mathematical floor. A lower endpoint advances for a remainder or an open endpoint. An integral open upper endpoint retreats one unit. For reduced p/q the integer step is p. Ordinary numbers use a grid finer than either endpoint. After multiplication the step scale suffices for exact finite FloatString output. Big-number receivers are fresh. The integer step copies the numerator. Tests check operand preservation.

TestIntegerOracle independently enumerates integer witnesses for 2,904 combinations of signed tenths, exclusivity and divisors using small integers. TestGrid and TestDecimal cover negative intervals, equal and adjacent bounds, 0.3 versus 0.31, large integers, exact fractions and 1e-400. TestDecimalEdges adds negative zero and one-sided exclusivity. No binary float conversion enters generation.

## 7. Numeric resource protection

A 1,024-byte token bounds digit count. Exponents are parsed into signed 32-bit range then restricted to ±1,024 before conversion to int. TestDecimal and TestDecimalEdges exercise token widths 1,023–1,025, exponent magnitudes 1,023–1,025 and extreme values. The 2,048-place guard is conservative. A positive e1024 suffix leaves 1,019 digits, so actual expanded width cannot exceed 2,043. A fractional prefix and e-1024 leave 1,016 fractional digits, hence grid exponent at most 2,041 within the conservative 2,049 ceiling. Larger independent boundary tests for those two derived limits are unreachable under the lexical limits.

Ratios use bounded products of endpoint and step components. A grid index needs at most roughly twice the expanded width plus a carry. Only a fixed number of further products and comparisons follows. Plain serialization can temporarily exceed the token ceiling and returns Exhausted if too long. No repeated precision search occurs. Syntax errors within the token bound are invalid input. Resource limits take precedence over inspecting oversized tokens.

## 8. Construction and evaluation

The final strict Value is decoded again with UseNumber. The evaluator checks instance structure, type, integrality, bounds, enum equality, null, code points, counts, required and directional names, additional names and descendants. It shares primitives and fixed witnesses with construction. Independent literal expectations, the integer oracle and TestEvaluationFailures guard against common errors. This checker assumes strict JSON and a passed capability gate. It does not validate arbitrary external instances.

## 9. Status semantics

Generated alone carries Valid and a present value. Unsupported identifies policy restrictions. Unsatisfiable requires an empty interval, count contradiction, necessary impossible child or exhaustive proven enum mismatches. Inconclusive covers unknown witnesses, fixed sample gaps and evaluation failures. Inconsistent covers invalid selection or inconsistent input. Exhausted covers finite limits. Interrupted covers observed context errors. Non-success has missing Value and Unverified evidence.

The first terminal problem applies subject to cancellation and diagnostic capacity. A pre-cancelled initialized call stops before selection. Diagnostic work or message exhaustion can replace an earlier failure with Exhausted. The [status contract](schema-values.md#input-and-results) details precedence. Optional child failures can be skipped without claiming the object impossible.

## 10. Capability policy

The [local policy](../backend/internal/core/specification/capability_policy.go) assigns Unsupported generation to every recursive_target, multiple_outside_scope and uniqueness_outside_scope. Aggregation includes omitted children. The session checks site evidence and aggregate generation even for response uses. Limited response validation cannot enable recursion. Unknown formats, patterns, schema maps and composition remain blocked. Only fixed date, date-time and UUID samples are established. Numeric divisibility tests exercise internal helpers exclusively.

## 11. Graph and association review

NewGenerator derives fresh Prepare analysis and accepts no foreign assessment. Indexing checks identities and edges. Generate validates zero-based operation and one-based site selections. Site.Context checks the direction, association and normalized location. The classifier marks self-edges and multi-node strongly connected components. Repeated acyclic targets retain independent visits. TestDirectionAndGraph checks both directions, malformed identity, repeated references, equivalent JSON and YAML and absence of input mutation.

## 12. Shared resource accounting

Effective settings and ceilings remain unchanged. Work covers attempts, findings, visits, links, properties, enum trials, token processing, arithmetic groups and metadata. Construction and evaluation both charge. Rejection retains work. The output cap is the smaller of remaining shared bytes and 128 KiB. Canonical bytes debit once on publication. The separate 4 MiB origin allowance is consistent with the existing per-case ceiling. It does not replace Task 021 accounting. TestAllowances checks below, exact and above capacity, copies and diagnostic exhaustion.

## 13. Temporary allocation review

Strings check remaining space before repetition. Containers grow incrementally. Input annotation limits bound preselection enum decoding. Selected enums receive a full depth check including unconstrained additional values. Canonicalization, escaping, map decoding, sorting, context pointer creation and big-number operations can use temporary storage above the output size. TestEscapedBudget exercises escaped UTF-8 keys, control characters and 128 KiB boundaries. Huge string and array minima fail without size-based preallocation. No peak memory measurement was made.

## 14. Cancellation and publication

TestPrepareCancellation covers preparation. TestInterruptEveryCheckpoint replays every observed context check for nested arrays with rejected enum members and an object with a numeric child. It checks missing output, zero retained charges and consumed work where applicable. Diagnostics also observe cancellation before emission. Cancellation after the final observation may race with publication. Synchronous JSON and arithmetic operations cannot be interrupted individually.

## 15. Session concurrency and ownership

One owner must serialize Generate calls across a generator and its copies. They share mutable counters. Independent constructors allocate separate counters, verified by TestSessions. Passing Document by value preserves aliases to referenced storage. Keep the entire parsed revision immutable throughout all sessions. Structural checks cannot prove authenticity. The race run covers tested usage only.

## 16. Diagnostics and provenance

Success retains a root Origin, usage and definition ID. Failure can reference a descendant and an ordered finding. IDs locate normalized nodes. Site.Context supplies effective usage details on the same revision. Original source coordinates are unavailable. Messages use fixed codes. Paths and values remain sensitive. A call emits at most one diagnostic. Exhausted message capacity or insufficient work leaves none. Interruption emits none.

## 17. Task 015 regression

NewValue delegates to boundedValue with the same 16-container and 128 KiB limits. Existing tests cover strict UTF-8, duplicate keys, escapes, number spelling, missing values, canonical ordering, metadata, outcomes, configuration and budget copies. No Task 015 tests, historical evidence or approved settings changed.

## 18. Determinism

Property selection follows normalized order. Canonical key ordering controls output. Enum declaration order and array positions remain significant. Equality compares sorted token streams and exact numbers. Maps support lookups and standard-library ordered encoding. No random source, environment variable, wall clock or process identity selects values. Repeated calls with sufficient capacity, independent sessions and equivalent fixtures agree.

## 19. Fuzz stall investigation

FuzzGenerate seeds a Unicode scalar, an empty string and an exact length. It bounds the string to 512 bytes, builds one small document, returns on rejected imports, and generates a two-element array in two independently prepared sessions. The oracle derives expected members from decoded text and rune counts. It checks JSON output, equality and determinism. It does not explore arbitrary graphs. FuzzDecimal uses bounded parsing and a round trip that shares the production parser. The independent integer enumeration and fixed decimal regressions supplement that check.

The temporary cache initially contained 59 generation inputs, 3,697 bytes total, maximum file size 90 bytes. No failing corpus existed in the package. A 15-second debug run with two workers completed 62,133 executions, 62 new interesting inputs and no failure in 16.473 seconds. The counter held at 28,577 from 6 to 9 seconds then advanced. Debug output recorded a 7.285-second non-crashing minimization.

The 60-second run with GODEBUG=fuzzdebug=1 reproduced a longer plateau. The count held at 100,359 from the 24-second report through 60 seconds. Coverage-preserving non-crash inputs ac2a88ce and 014ad3cf were queued at 18:00:23 and 18:00:33 local debug time. Both returned only at shutdown at 18:01:14 with zero reported duration, so their exact minimization times are unknown. Earlier non-crashing minimizations took 6.57, 8.61 and 9.41 seconds. Go 1.27.5 internal/fuzz/fuzz.go updates counts on returned worker results. internal/fuzz/worker.go sends minimization results after the worker returns. The coordinator can wait while both workers minimize coverage inputs.

A second 15-second control added `-fuzzminimizetime=0s`. Counts advanced through 22,851, 48,031, 71,108, 94,788 and 120,261 at three-second intervals. It passed in 15.335 seconds with 114 new interesting inputs. Corpus state differed. Together these observations support minimization as the cause of the observed reporting pause. There is no confirmed pathological generator input. The historical run lacks comparable worker traces, so its precise cause remains open. No claim of a resolved performance defect or guaranteed latency follows.

## 20. Fresh fuzz campaigns

| Target | Requested time | Package time | Executions | New interesting | Final total corpus | Result |
| --- | --- | --- | --- | --- | --- | --- |
| FuzzDecimal | 30 s | 30.351 s | 862,734 | 114 | 246 | PASS |
| FuzzGenerate | 60 s | 61.334 s | 100,359 | 26 | 150 | PASS |

Both used two workers and a writable temporary GOCACHE. Decimal counts advanced each interval. No failures in 963,093 reported executions across the two required campaigns. These bounded samples do not establish the absence of defects.

## 21. Benchmarks

Go 1.27.5, Darwin arm64, Apple M4, suffix -10. Three samples in command order. Generation excludes preparation and restores allowances. Exact arithmetic includes a work counter. Other verification including fuzzing overlapped this run, so avoid interpreting small differences as regressions.

| Workload | ns/op | B/op | allocs/op each |
| --- | --- | --- | --- |
| Exact | 8984 / 8960 / 9196 | 10752 / 10752 / 10752 | 80 |
| Scalar | 2783 / 2797 / 2800 | 3110 / 3110 / 3110 | 77 |
| Nested object | 2609 / 2557 / 2543 | 4110 / 4110 / 4110 | 65 |
| Nested array | 16359 / 16506 / 16933 | 23489 / 23489 / 23490 | 491 |
| Shared references | 4167 / 4231 / 4535 | 5231 / 5233 / 5234 | 146 |

The nested array with repeated numeric enum selection had the highest allocation count. B/op measures cumulative allocations. Peak memory and near-limit throughput remain unmeasured. No threshold was set.

## 22. Coverage and test quality

Generation reached 94.2% compared with the implementation report's 92.6%. Specification remained 88.0% on a cached coverage run. Reviewed the full function report and zero-count blocks. Evaluate rose from 78.9% to 86.0%, Generate from 84.0% to 94.1%, build from 88.0% to 92.0% and selectEnum from 88.9% to 90.0%. parseDecimal remained 90.0%. New tests exercise invalid candidates directly, cancellation accounting, work exhaustion, selected metadata and arithmetic boundaries. Uncovered paths include defensive formatter and decoder errors, conflicting flags, some limit returns, stale site associations and the conservative expansion check. No artificial bypass of the parser was added to force coverage.

## 23. Verification commands

The initial targeted test run failed on the final interruption debit and three failure-scope assertions. A first correction left a child attribution failure when the next key consumed the remaining space. Checking minimum value room before descent fixed it. The subsequent full commands passed. The backend suite used approved access to the normal build cache and the existing offline test's loopback listener. Fuzzing used /private/tmp/specforge016-cache. No check required changing sandbox or CI policy in the project.

| Root or backend command | Outcome |
| --- | --- |
| `make backend-check` | PASS, vet, tests, race, tidy, verify and static build |
| `go test -v ./internal/core/generation` | PASS, 35 top-level tests and fuzz groups combined, 0.195 s |
| `go test -count=1 ./...` | PASS, all five packages |
| `go test -race -count=1 ./...` | PASS, all five packages |
| `go test -count=20 ./internal/core/generation` | PASS, 0.832 s |
| `go test -count=20 ./internal/core/specification` | PASS, 3.280 s |
| `go test -cover ./internal/core/generation` | PASS, 94.2% |
| `go test -cover ./internal/core/specification` | PASS, 88.0%, cached |
| `go test -coverprofile=/tmp/specforge-generation-task016-final.out ./internal/core/generation` | PASS, 94.2% |
| `go tool cover -func=/tmp/specforge-generation-task016-final.out` | PASS, inspected |
| `go list -f '{{.ImportPath}}: {{.Imports}}' ./internal/core/...` | PASS, two packages |
| `go list -deps ./internal/core/generation` | PASS, 230 entries |
| `go mod verify` | PASS, all modules verified |
| `go mod tidy -diff` | PASS, empty |
| `gofmt -l .` | PASS, empty |
| `go test ./internal/core/generation -run='^$' -fuzz='^FuzzDecimal$' -fuzztime=30s -parallel=2` | PASS |
| `go test ./internal/core/generation -run='^$' -fuzz='^FuzzGenerate$' -fuzztime=60s -parallel=2` | PASS with debug logging |
| `go test ./internal/core/generation -run='^$' -bench='.' -benchmem -count=3` | PASS, 18.241 s |

## 24. Original acceptance criteria

The final assessment retains 62 PASS and one NOT APPLICABLE after corrections. Arithmetic evidence for 18 and 19 is scoped separately from public policy.

| # | Assessment | Criterion and evidence |
| --- | --- | --- |
| 1 | PASS | Branch and Task 015 hashes match section 2. |
| 2 | PASS | Original preimplementation Git evidence showed a clean tree and index. This review began with the expected unstaged work. |
| 3 | PASS | Original baseline backend-check passed before edits. The corrected tree also passed. |
| 4 | PASS | Inventory contains schema generation, tests and documentation only. |
| 5 | PASS | NewGenerator and Generate expose one selected value. |
| 6 | PASS | Prepare, Site.Context and TestPrepareAssociations check normalized links. |
| 7 | PASS | CandidateStatus separates seven outcomes. |
| 8 | PASS | TestValue and TestGenerate distinguish null, missing and zero values. |
| 9 | PASS | Policy rejects unsupported descendants before selection. |
| 10 | PASS | Schema values document limits the validity claim to represented constraints. |
| 11 | PASS | TestIntegerOracle checks exact integer endpoints. |
| 12 | PASS | TestGrid checks exact decimal witnesses. |
| 13 | PASS | TestGenerate preserves long fractions and 1e-400. |
| 14 | PASS | TestGrid includes both signs beyond safe machine precision. |
| 15 | PASS | Equal inclusive bounds and the signed integer oracle agree. |
| 16 | PASS | Four open and closed combinations plus adjacent decimal endpoints. |
| 17 | PASS | Negative tenths independently verify floor and ceiling. |
| 18 | PASS | Exact internal multipleOf quotient and divisibility checks. Public generation remains Unsupported. |
| 19 | PASS | Public fractional integer bounds work. Fractional divisors are internal only. |
| 20 | PASS | TestGrid and FuzzDecimal check finite numeric output. |
| 21 | PASS | TestDecimalEdges and lexical bounds prevent excessive powers. |
| 22 | PASS | TestGenerate distinguishes contradictory domains, fixed sample gaps and missing names. |
| 23 | PASS | Boolean false and restricted true witnesses. |
| 24 | PASS | Integer pipeline covers zero and large bounds. |
| 25 | PASS | Number pipeline preserves decimal and exponent precision. |
| 26 | PASS | Empty strings, equal lengths and fixed samples tested. |
| 27 | PASS | Ordered enums skip mismatches and preserve number spelling. |
| 28 | PASS | Typed nullable null and restricted enum tests, including evaluator rejection. |
| 29 | PASS | Unicode fixtures and rune-count fuzz oracle. |
| 30 | PASS | Empty, nested and constrained arrays in TestGenerate. |
| 31 | PASS | Required, optional and additional property fixtures. |
| 32 | PASS | TestDirectionAndGraph compares request and response omission rules. |
| 33 | PASS | Unique items and typed maps blocked, insufficient names inconclusive. |
| 34 | PASS | Parsed component links in both encodings. |
| 35 | PASS | Shared references generate twice, cycles produce explicit restrictions. |
| 36 | PASS | TestRecursivePolicy covers self and mutual cycles in both directions. |
| 37 | NOT APPLICABLE | Every self-edge or multi-node cycle receives recursive_target with Unsupported generation. No permitted recursive witness exists under current policy. |
| 38 | PASS | TestChecker and TestEvaluationFailures reject directly supplied invalid instances. |
| 39 | PASS | Strict NewValue and independent JSON validity assertions. |
| 40 | PASS | Generation and site restrictions remain authoritative. |
| 41 | PASS | TestAllowances and TestEnumLimits retain work across attempts. |
| 42 | PASS | TestEscapedBudget checks canonical size and 128 KiB boundaries. |
| 43 | PASS | TestAllowances and TestEnumLimits check nested depth. |
| 44 | PASS | Bounded arithmetic and long-token comparison charges. |
| 45 | PASS | Shared message and origin counter boundaries tested. |
| 46 | PASS | Exhausted attempts have missing Value and no Origin. |
| 47 | PASS | Preparation and generation checkpoint replay. |
| 48 | PASS | Interrupted attempts publish neither values nor retained metadata charges. |
| 49 | PASS | TestGenerate and FuzzGenerate repeat selection. |
| 50 | PASS | Equivalent fixtures and repeated candidates compare metadata and output. |
| 51 | PASS | Deep comparison against a fresh parse checks input preservation. |
| 52 | PASS | Dependency lists and module diff confirm direction and unchanged dependencies. |
| 53 | PASS | No generation execution, persistence or AI calls. |
| 54 | PASS | Arithmetic, scalar, container and recursive policy tests passed. |
| 55 | PASS | Resource and deterministic cancellation tests passed. |
| 56 | PASS | JSON and YAML pipeline reaches checked publication. |
| 57 | PASS | Both bounded fuzz campaigns passed with the reporting pause qualified in section 19. |
| 58 | PASS | Three samples per workload with environment and limitations. |
| 59 | PASS | Backend, uncached race, repeated and module checks passed. |
| 60 | PASS | Documentation records policy, ownership, limitations and evidence. |
| 61 | PASS | Approved requirements and infrastructure have no diff. |
| 62 | PASS | Foundation security controls unchanged. |
| 63 | PASS | Empty index, unchanged HEAD and no continuation beyond review. |

## 25. Final review gates

26 PASS and one PARTIALLY VERIFIED. Gate 19 retains the historical uncertainty independently of completion of the new campaigns.

| # | Assessment | Gate and evidence |
| --- | --- | --- |
| 1 | PASS | Branch, hashes, seven edits and eight original additions matched. |
| 2 | PASS | Tracked diff, individual new files and existing contracts reviewed. |
| 3 | PASS | Arithmetic verified against signed enumeration and fixed decimals. |
| 4 | PASS | Lexical checks precede expansion and bound derived products. |
| 5 | PASS | Direct checker rejection and independent expected outputs. |
| 6 | PASS | Seven results, terminal precedence and exhaustion tests. |
| 7 | PASS | Scalar, enum and nullable selection checked across fixture and fuzz inputs. |
| 8 | PASS | Direction, optional fallback, escaped names and container counts checked. |
| 9 | PASS | Unsupported recursion, multiples, uniqueness, patterns and composition preserved. |
| 10 | PASS | Fresh analysis, site identity, shared links and invalid index tests. |
| 11 | PASS | Shared counters, exact output and numeric work regressions passed. |
| 12 | PASS | Bounded normalized data, incremental construction and adversarial size tests within stated scope. No peak RSS claim. |
| 13 | PASS | Every observed successful-path checkpoint replayed on two fixtures, retained debit issue fixed. |
| 14 | PASS | Sequential use across copies documented. Independent sessions tested. |
| 15 | PASS | Borrowed nested storage and immutable revision lifetime documented. |
| 16 | PASS | TestFailureScope verifies corrected definition, finding and usage associations. |
| 17 | PASS | Task 015 public limits and strict JSON regressions pass. |
| 18 | PASS | Repeated normalized outputs and metadata agree across sessions. |
| 19 | PARTIALLY VERIFIED | Fresh fuzz and control runs passed. Debug traces support minimization during the reproduced plateau. Historical worker state and individual input latency cannot be reconstructed. Non-blocking. |
| 20 | PASS | Profile and uncovered branches inspected. New direct failure tests added. |
| 21 | PASS | Full uncached tests, race and repeated core runs succeeded. |
| 22 | PASS | Fifteen measured samples and allocation caveats in section 21. |
| 23 | PASS | Only specification is imported from the project by generation. |
| 24 | PASS | Ownership, limit and status documentation updated. Local links and fragments checked. |
| 25 | PASS | Protected file comparisons clean. No foundation approval inferred. |
| 26 | PASS | Logical values and explicit gaps available for later request construction within policy. |
| 27 | PASS | No staging, commits, pushes, branch changes, PR actions or Task 017 work. |

## 26. Architecture and dependencies

The only local packages in the dependency closure are generation and specification. Direct generation dependencies are specification and standard-library context, encoding/json, encoding/json/jsontext, errors, fmt, io, math/big, regexp, strconv, strings and unicode/utf8. Existing kin-openapi brings transitive net/http. Generation performs no network, database or AI activity. The compiled numeric expression is read-only in use. No mutable shared session state exists across constructors. No new ADR or dependency was needed.

## 27. Complete changed file inventory

Relative to HEAD, seven tracked files changed.

- README.md
- backend/internal/core/generation/model.go
- docs/adr/0007-generation-domain.md
- docs/architecture.md
- docs/roadmap.md
- docs/security.md
- docs/testing-strategy.md

Nine untracked files were inspected separately.

- backend/internal/core/generation/construct.go
- backend/internal/core/generation/decimal.go
- backend/internal/core/generation/decimal_test.go
- backend/internal/core/generation/evaluate.go
- backend/internal/core/generation/exercise_test.go
- backend/internal/core/generation/generator.go
- backend/internal/core/generation/generator_test.go
- docs/schema-values.md
- docs/task-016-final-review.md

## 28. Documentation changes

This review adds the present record, updates the [session contract](schema-values.md), and aligns the generation campaign in the [test strategy](testing-strategy.md#task-016-schema-values) with the 60-second review command. Existing architecture, README, security, decision and roadmap changes describe the local implementation. Product requirements and historical review records are untouched.

## 29. Remaining limitations

INFORMATIONAL. The original plateau lacks a definitive trace. The new evidence and control show a plausible reproducible tooling mechanism without a confirmed failing input. No peak memory, worst-case latency or full satisfiability claim is made. Fixed formats, unsupported policy features, temporary allocations, immutable input and sequential access constrain consumers. These do not block manual verification or later Task 017 work within scope. Revisit performance during hardening. Broader capability support needs a separate decision.

## 30. Foundation security blocker

The separate PostgreSQL blocker remains unresolved with reevaluation planned for January 7, 2027. Current vulnerability clearance and hosted CI approval remain NOT VERIFIED. Main integration is unauthorized. Full MVP FR-02 remains PARTIALLY VERIFIED pending application evidence. These restrictions remain in force independently of local technical results.

## 31. Task 017 readiness

Future request planning can consume site-bound values, retain gaps, preserve missing versus explicit null, and reuse a single session per shared allowance. It must still check operation eligibility, parameter position, media and serialization. No authorization to start that task is implied.

## 32. Final Git status

`git branch --show-current`, `git log -3 --oneline --decorate` and `git rev-parse HEAD '@{u}'` confirmed the original branch and matching references. The previous commits were 3b1034e and 4c26a51. `git diff --check` was clean. `git diff --stat` reported seven files, 24 insertions and eight deletions. `git status --short` and `git ls-files --others --exclude-standard` matched section 27. New files were inspected separately for scope and whitespace. `git diff --cached --stat` was empty.

The three required `git diff --exit-code HEAD --` comparisons for backend/go.mod and backend/go.sum, backend/internal/core/specification and docs/requirements.md were clean. No changes to CI, Docker, PostgreSQL, scanner, threshold or exception files. No staging, commit, push, merge, branch or pull request changes.

## 33. Final verdict

**READY FOR PROJECT OWNER MANUAL VERIFICATION WITH DOCUMENTED LIMITATIONS**

The project owner retains final acceptance authority.
