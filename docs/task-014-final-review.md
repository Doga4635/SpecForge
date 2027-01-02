# Task 014 final review

## 1. Executive summary

Two regressions exposed lost locations while resolving references. Directed tests reproduced both on the implementation tree and passed after the source traversal corrections. The local recommendation covers the Phase 3 parser, normalization and analysis contracts.

## 2. Initial repository state

Branch `feat/openapi-specification-engine`, HEAD and local upstream `4c26a51a39eba47caf66ea2d0a70c0fd8a366d3f`, subject “fix(core): harden OpenAPI specification engine and verify phase 3 readiness”. Fourteen tracked modifications, five new files, empty index. Manifests and foundation configuration matched HEAD.

## 3. Review scope

Reviewed the Task 014 diff, every new file listed in section 24, the parser stages through normalization, source lookup, graph construction, capability and eligibility fixtures, hardening tests and benchmark drivers. The scope follows AGENTS.md, the requirements, architecture, roadmap, security, testing strategy, capability policy and ADRs 0005 and 0006.

## 4. Review findings

| Severity | Reproduction and impact | Root cause and resolution |
| --- | --- | --- |
| Medium | A dangling response reference inside a callback returned generic reference with no source location. | declaration.child omitted the callback expression to Path Item transition. Added the transition. TestReviewCallbackReference asserts the original escaped expression and $ref in JSON and YAML. Resolved. |
| Medium | An unused header referenced a schema inside the ignored properties sibling of a schema reference. Its empty required list produced an opaque reference rejection. | checkTarget inferred inspection solely from pointer spelling. Source lookup now checks actual ancestor objects and schedules an explicitly selected inert subtree for bounded declaration inspection. TestReviewRedirectedSibling verifies the failing required field in both encodings. Resolved. |

Both inputs already failed import. The corrections improve failure classification and attribution. Callback inspection also catches malformed supported declarations before typed decode.

## 5. Corrections applied

Changed declaration.go, reference.go and schema_graph.go. The normalizer still uses the same canonical object and array lookup. Added two regressions, nil/unrelated/context extraction checks and a callback fuzz seed. Updated the contract and phase review.

## 6. Diagnostic contract and code stability

Parse retains its signature. Private import errors unwrap to sanitized causes. Both accessors use errors.As and choose the first matching import error in an error tree. ImportFailure returns a value copy. SourcePointer returns an immutable string and a presence flag. Nil, unrelated and context errors return false. HasByteOffset permits offset zero. Every parser failure discards output. Recovered panics match ErrInvalid with code internal.

The engine owns the codes listed in the [contract](import-diagnostics.md). Typed validation errors expose the pinned kin-openapi rule literals directly. Inspection of validation_code.go found 109 distinct hyphenated rule spellings, all shorter than 48 bytes. Engine messages use literals, fixed rule names and bounded integers. The 128-byte code and 256-byte message ceilings hold by construction for this pin. Upgrade review must compare codes and conditions because callers can observe both.

## 7. Syntax and structural locations

TestImportSyntax independently reruns byte-zero encoding errors, multibyte text, CRLF, trailing documents, duplicate keys and EOF. JSON recovery rereads only rejected bounded input. YAML uses structured loader or node marks, with zero for missing coordinates. Missing structural fields identify an existing container. Source array indexes precede normalization and sorting.

The former checkPathItem responsibilities were CONNECT rejection and explicit null operation rejection. The path declaration rejects the forbidden key and checks operation object shape. checkIndirect applies this to referenced extension targets. TestInvalid, TestReferencedPathItemValidation and the redirect case exercise these routes.

## 8. Reference validation

Local URI unescaping precedes RFC 6901 validation and token traversal. Object keys retain literal names and array indexes require canonical decimal spellings. Missing targets and kind mismatches identify the original use. Chain failures move attribution to the failing hop. Concrete recursive relationships terminate alias-only traversal. TestImportLocations, TestSchemaPointerIdentity, TestSchemaLimits and the two review regressions cover these distinctions. The library still owns final typed resolution.

## 9. Unused components

TestUnusedDeclarations exercises unused parameters, headers, request bodies, response content and response headers in JSON and YAML. The valid variants leave the graph empty. The review regression adds an indirectly referenced unused declaration. Named schema roots, shared IDs and recursive links pass their existing golden expectations. Callback Path Items now undergo structural inspection without becoming graph roots. ADR 0006 governs inclusion in the graph.

## 10. Security and privacy

Ordinary, detailed and Go syntax formatting use sanitized messages. The private error retains bounded sensitive source keys separately. The underlying error chain contains engine-controlled data. The dedicated accessor grants access to a string only. Document authorization and context-appropriate escaping belong to the consumer. The contract excludes source pointers from unrestricted logs, reports, telemetry and external processing. Tests exercise synthetic private keys, destinations, Unicode and escaped punctuation. TestOffline exercises readable local files and HTTP/TLS listeners with zero observed requests.

## 11. Resource protection

Input remains limited to 1 MiB, depth 64, 20,000 source values and 256 literal reference declarations. The redirected walk can inspect a further 20,000 values and 256 reference visits across queued pointer/role pairs. All source inspection shares the 20,000-hop and 4 MiB spelling budgets. Repeated aliases consume those counters. Checks occur before another lookup. A single increment is bounded by input length, keeping sums within even signed 32-bit range. Context is checked per node and hop. Distinct pointers to overlapping subtrees can charge repeated work.

Pointer construction checks escaped expansion before appending each token. At most one diagnostic retains 8,192 pointer bytes. Lookup can allocate during URI decoding before checking pointer length. Independent graph and contextual ceilings still apply. TestImportBounds and TestImportReferenceBudget cover below, exact and excess boundaries. These extra preflight limits can reject expensive unused chains previously accepted, consistent with bounded processing. They do not establish hard interruption or process memory ceilings.

## 12. Determinism and compatibility

Source maps use sorted keys, lists retain source order, and queued targets follow discovery order. The existence-only response map loop yields the same result for every order. Golden fixtures verify normalized operations, numeric spellings, graph sharing, capability diagnostics and eligibility. Repeated tests and fuzz comparisons check first failures on identical inputs. Security and context failures can take precedence over a saved structural failure.

## 13. Test and coverage review

72 top-level tests, 159 subtests, 27 FuzzSpecification seeds and 12 FuzzSchemaUsage seeds passed. Final statement coverage reached 88.0%, against 87.8% before review and 89.9% before the diagnostic code was added. The temporary profile shows why the new production statements lowered coverage. The source walk and declaration validate/object functions reached 100%, checkParameter 74.4%, validationFailure 70.0%, checkTarget 90.2%, checkIndirect 81.2% and importResult 55.6%. Unexecuted statements include uncommon serialization errors, opaque dependency fallbacks, interruption at particular alias checkpoints and defensive failures on relooking up queued targets. The profile measures statement execution. Synchronous dependency interruption, peak memory and exhaustive malformed inputs remain unverified.

## 14. Final fuzz testing

The following commands ran from backend.

```sh
go test ./internal/core/specification -run='^$' -fuzz='^FuzzSpecification$' -fuzztime=60s -fuzzminimizetime=100ms -parallel=2
go test ./internal/core/specification -run='^$' -fuzz='^FuzzSchemaUsage$' -fuzztime=60s -fuzzminimizetime=100ms -parallel=2
```

| Target | Explicit seeds | Initial corpus | Executions | New interesting | Final corpus | Package time |
| --- | --- | --- | --- | --- | --- | --- |
| FuzzSpecification | 27 | 1852 | 1062109 | 151 | 2003 | 60.621s |
| FuzzSchemaUsage | 12 | 144 | 1451246 | 1 | 145 | 60.509s |

Both campaigns passed. The parser target fails on recovered internal errors and compares repeated fields and pointers, zero documents and unchanged input. The usage target keeps normalized graphs reachable while varying identity and escaped names. Neither campaign produced a failing corpus entry.

## 15. Final benchmark results

On Go 1.27.5 darwin/arm64, Apple M4, suffix -10, the command was `go test ./internal/core/specification -run='^$' -bench='.' -benchmem -benchtime=200ms -count=3`. All 48 samples passed in 11.809 s. Each cell gives median ns/op, cumulative B/op and allocs/op, in that order.

| Case | Task 013 final | Task 014 implementation | Final review |
| --- | --- | --- | --- |
| Catalog/Parse | 54182 / 90144 / 981 | 55819 / 89759 / 965 | 55739 / 89798 / 965 |
| Catalog/Normalize | 6154 / 9223 / 139 | 6147 / 9223 / 139 | 6167 / 9223 / 139 |
| Catalog/Classify | 554.7 / 880 / 15 | 550.7 / 880 / 15 | 549.9 / 880 / 15 |
| Catalog/Analyze | 1076 / 1953 / 34 | 1076 / 1953 / 34 | 1071 / 1953 / 34 |
| Catalog/Pipeline | 57282 / 92166 / 1015 | 59335 / 91784 / 1000 | 57657 / 91784 / 1000 |
| Inventory/Parse | 241871 / 259743 / 3551 | 236034 / 261027 / 3572 | 235094 / 260867 / 3571 |
| Inventory/Normalize | 28967 / 34421 / 458 | 27302 / 34421 / 458 | 27495 / 34420 / 458 |
| Inventory/Classify | 3086 / 4931 / 63 | 2732 / 4931 / 63 | 2719 / 4931 / 63 |
| Inventory/Analyze | 6150 / 13369 / 134 | 5979 / 13369 / 134 | 5954 / 13369 / 134 |
| Inventory/Pipeline | 275429 / 273460 / 3688 | 244471 / 274664 / 3708 | 240195 / 274742 / 3709 |
| Shared96/Parse | 4.42189e+06 / 5202079 / 64365 | 4.06618e+06 / 5196073 / 64173 | 4.0227e+06 / 5194447 / 64164 |
| Shared96/Normalize | 598285 / 655101 / 8735 | 544487 / 655115 / 8735 | 540541 / 655132 / 8736 |
| Shared96/Classify | 43385 / 71793 / 795 | 40045 / 71793 / 795 | 40506 / 71794 / 795 |
| Shared96/Analyze | 157112 / 306508 / 2922 | 154015 / 306510 / 2922 | 154889 / 306513 / 2922 |
| Shared96/Pipeline | 4.42044e+06 / 5511439 / 67300 | 4.20301e+06 / 5506236 / 67114 | 4.19383e+06 / 5508201 / 67135 |
| InvalidImport | N/A | 4357 / 5210 / 104 | 4286 / 5211 / 104 |

Shared96 Parse measured 4.023 ms against 4.066 ms in the implementation run. Inventory Parse varied from 231,274 to 270,930 ns/op with a median of 235,094. Allocation totals stayed close to the prior implementation. These three-sample observations provide no basis for a performance gate or a peak-memory estimate.

## 16. Architecture and dependency review

Production go list returned only the specification package from this module in its dependency closure. Direct external imports are the approved OpenAPI, JSON Pointer and YAML packages. Existing third-party transitive dependencies remain. Module manifests, ADRs, workflow and infrastructure files match HEAD.

## 17. Verification results

| Command | Result |
| --- | --- |
| make backend-check | PASS including vet, build and race suite |
| go test -v ./internal/core/specification | PASS |
| go test -count=1 ./... | PASS, four packages |
| go test -race -count=1 ./... | PASS, four packages |
| go test -count=20 ./internal/core/specification | PASS, 3.053 s |
| go test -cover ./internal/core/specification | PASS, 88.0% |
| go test -coverprofile=/tmp/review014.cover ./internal/core/specification | PASS |
| go tool cover -func=/tmp/review014.cover | Profile inspected |
| go mod verify | All modules verified |
| go mod tidy -diff | Empty diff |
| gofmt -l . | Empty output |
| go list -f '{{.Imports}}' ./internal/core/specification | Direct imports inspected |
| go list -deps ./internal/core/specification | Project closure inspected |
| govulncheck version and scan | See section 23 |
| Individual fuzz and benchmark commands | See sections 14–15 |
| git branch --show-current | Expected feature branch |
| git log -5 --oneline --decorate | Task 013 through operation normalization |
| git rev-parse HEAD '@{u}' | Identical SHA |
| git diff --check | PASS |
| git diff --stat | Tracked changes inventoried |
| git status --short | See section 24 |
| git ls-files --others --exclude-standard | New files individually inspected |
| git diff --cached --stat | Empty |
| git diff --exit-code HEAD -- backend/go.mod backend/go.sum | Exit 0 |

## 18. Original acceptance criteria

| # | Criterion | Result and evidence |
| --- | --- | --- |
| 1 | Baseline | PASS, matching tracking SHA and initial inventory |
| 2 | Failure inventory | PASS, diagnostic contract table |
| 3 | Core diagnostic model | PASS, ImportFailure |
| 4 | Sentinel compatibility | PASS, existing rejection suite |
| 5 | Zero document | PASS, rejectedImport and parser fuzz |
| 6 | Stable codes | PASS for pinned versions, section 6 |
| 7 | Root versus unknown | PASS, explicit presence bit |
| 8 | Pointer semantics | PASS, escaped callback expression and nested keys |
| 9 | JSON syntax | PASS, TestImportSyntax |
| 10 | YAML syntax | PASS for available marks, TestImportSyntax |
| 11 | Coordinate conventions | PASS, contract examples |
| 12 | Supported structural locations | PASS for represented inventory and schema fields, TestImportLocations |
| 13 | Dangling use sites | PASS for recognized positions including callback regression |
| 14 | Malformed and external refs | PASS, TestOffline and TestImportLocations |
| 15 | Offline policy | PASS, deny-all reader |
| 16 | Message safety | PASS, fixed vocabulary and marker tests |
| 17 | Sensitive keys | PASS, explicit accessor and bounds |
| 18 | Bounded diagnostics | PASS, sections 6 and 11 |
| 19 | Existing limits | PASS, TestInputCeilings and graph boundary suite |
| 20 | Context | PASS for cooperative checkpoints, TestPipelineDeadlines |
| 21 | Determinism | PASS for tested inputs, repeated suite and fuzz |
| 22 | Task 013 regressions | PASS, hardening suite |
| 23 | Unused declarations | PASS, TestUnusedDeclarations and redirected sibling |
| 24 | Graph roots | PASS, unchanged selection and golden values |
| 25 | Valid normalized results | PASS, TestPipelineEquivalence |
| 26 | Capability and eligibility | PASS, existing suites |
| 27 | Regression tests | PASS, sections 4 and 13 |
| 28 | Fuzz extension and execution | PASS, section 14 |
| 29 | Benchmark comparison | PASS, section 15 |
| 30 | Race and repetition | PASS, section 17 |
| 31 | Dependency boundary | PASS, section 16 |
| 32 | Contract documentation | PASS, import-diagnostics.md |
| 33 | FR-02 reassessment | PASS, section 20 |
| 34 | Phase 3 matrix | PASS, section 21 |
| 35 | Future orchestration distinguished | PASS, section 22 |
| 36 | Foundation controls | PASS, section 23 |
| 37 | Verification reporting | PASS, section 17 |
| 38 | Phase 4 excluded | PASS, diff scope |
| 39 | Scope | PASS, existing engine, tests and documentation |
| 40 | Publication restrictions | PASS, index and references |

## 19. Final review gates

| # | Gate | Assessment |
| --- | --- | --- |
| 1 | Tracked and untracked review | PASS, sections 3 and 24 |
| 2 | API and sentinel behavior | PASS, wrapped, unrelated and context tests |
| 3 | Code stability and size | PASS for pin, section 6 |
| 4 | Syntax accuracy | PASS for reported marks, section 7 |
| 5 | Path Item responsibilities | PASS, direct and redirected declarations |
| 6 | Reference traversal | PASS for supported scope after two corrections |
| 7 | Unused components and graph policy | PASS, section 9 |
| 8 | Disclosure | PASS for reviewed core surfaces |
| 9 | Work and cancellation | PASS for logical bounds |
| 10 | Coverage review | PASS, function profile and uncovered statements |
| 11 | Final fuzz campaigns | PASS, section 14 |
| 12 | Benchmark comparison | PASS, section 15 |
| 13 | Independent FR-02 decision | PASS, section 20 |
| 14 | Phase 3 matrix | PASS, section 21 |
| 15 | Publication and phase boundaries | PASS, sections 22–27 |

## 20. FR-02 independent assessment

“Malformed documents, invalid structures and dangling internal references produce located diagnostics and block generation for invalid imports.”

| Obligation | Classification | Evidence |
| --- | --- | --- |
| Malformed document rejection | PASS | Strict JSON and YAML grammar and policy tests |
| Invalid represented structures | PASS | Source checks before typed decode, including unused containers |
| Dangling recognized references | PASS | Use-site tests including nested callback |
| Location availability across arbitrary imports | PARTIALLY VERIFIED | Opaque library errors and absent marks still occur |
| Original location correctness | PASS for exercised declarations | Paired exact-pointer and coordinate fixtures |
| Zero output on rejection | PASS | Public Parse tests and fuzz |
| Exclusion from successful parser results | PASS | Parse discards failures before returning usable output |
| Application gate before generation | NOT VERIFIED | Requires application and generation integration |

ADR 0005 documents incomplete structural validation. ADR 0006 defines graph roots independently. These support a local decision about the represented engine subset. Neither waives the broader product requirement. Full MVP FR-02 is PARTIALLY VERIFIED.

## 21. Phase 3 acceptance matrix

| Requirement | Classification and evidence |
| --- | --- |
| Roadmap §3 matching inventories, version rejection and offline refs | PASS, pipeline equivalence, version and offline tests |
| FR-01 import | PASS for core, both encodings |
| FR-02 validation | PASS for Phase 3 represented fields and recognized references after review corrections. MVP PARTIALLY VERIFIED |
| FR-03 inspection | PASS for normalized operation and schema fixtures |
| ADR 0005 and 0006 | PASS for offline parser, tested limits, finite graph and sharing |
| Schema representation, capability diagnostics, eligibility | PASS, numeric and analysis fixtures |
| NFR-01 and 02 | PASS locally, imports, vet and independent core tests |
| NFR-03, 04, 05, 06, 12 | PARTIALLY VERIFIED, local determinism, offline security, logical limits, allocation evidence and privacy checks. Generated snapshots, isolation, peak memory and product privacy await integration |
| NFR-07 through 11 | NOT APPLICABLE to this core change |

## 22. Readiness decisions

Commit readiness and local technical acceptance are recommended within the documented core scope. Formal Phase 3 approval belongs to the owner. Phase 4 technical planning can use the successful-import contract. Implementation authorization is pending. Full MVP acceptance is PARTIALLY VERIFIED. Hosted CI and merge approval are NOT VERIFIED.

## 23. Foundation security blocker

The backend commands were `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -version` and `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...`. Go 1.27.5 and scanner v1.11.0 reported zero vulnerabilities against https://vuln.go.dev updated 2026-12-16 21:59:06 UTC. Coverage since that date is unverified. PostgreSQL still blocks Phase 2. The planned reevaluation is January 7, 2027. The index, diff and action history confirm unchanged foundation controls and PR #1.

## 24. Changed files

Paths under backend/internal/core/specification are shown by filename.

| Status | Files |
| --- | --- |
| Modified production | input.go, location.go, operation.go, parser.go, path.go, schema_graph.go |
| New production | declaration.go, import_error.go, reference.go |
| Modified tests | fuzz_test.go |
| New tests | import_error_test.go |
| Modified documentation | README.md, docs/architecture.md, docs/requirements.md, docs/roadmap.md, docs/security.md, docs/testing-strategy.md, docs/schema-capabilities.md, docs/phase-3-review.md |
| New documentation | docs/import-diagnostics.md, docs/task-014-final-review.md |

## 25. Remaining limitations and owner decisions

Errors in unmodeled fields can lack an exact pointer. Source inspection covers callback Path Items but does not evaluate runtime expressions. Opaque library errors may identify only an enclosing container. Future work includes authorized rendering, generation gating, hostile-workload isolation and current advisory verification. The owner decides formal acceptance, commit approval and generation scope and budgets.

## 26. Verdict

READY TO COMMIT WITH DOCUMENTED NON-BLOCKING LIMITATIONS, PENDING PROJECT OWNER APPROVAL.

## 27. Final Git status

The section 24 inventory contains 15 modified and six untracked files on the original feature branch at 4c26a51. The index is empty. No staging, commit, fetch, pull, rebase, branch switch, push, merge or PR modification occurred.
