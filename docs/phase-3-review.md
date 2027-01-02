# Phase 3 technical review

Task 014 reassesses the [specification package](../backend/internal/core/specification) at Task 013 commit `4c26a51` plus the working changes. The Task 013 record below remains historical. Local evidence only. Phase 3 remains in progress pending owner review. The [Phase 2 blocker](roadmap.md) remains independent. Hosted CI, approval and merge are not verified or authorized here.

## Phase 3 acceptance evidence

The [roadmap, section 3](roadmap.md) sets the immediate acceptance tests. The [product requirements](requirements.md) describe a broader journey. Supporting design checks below do not replace either source. Test names refer to the Go package. PASS applies to the stated scope only.

| Source and requirement | Implementation and behavioral evidence | Result and limits |
| --- | --- | --- |
| Roadmap §3 acceptance, equivalent inventories | Parser.Parse and normalize. TestPipelineEquivalence compares documents, analysis and contexts for three reordered JSON/YAML pairs. | PASS for fixtures. Numeric spellings stay distinct. |
| Roadmap §3 acceptance, invalid versions | supportedVersion, TestSupported and TestInvalid reject Swagger and other dialects. | PASS for tested 3.0.x boundary. |
| Roadmap §3 acceptance, external references fail offline | limits.check, checkMapping, checkTarget and offlineLoader. TestOffline observes HTTP/TLS connections and denies URI reads including a readable file. TestExternalOperationRefs adds operation cases. | PASS for tested destinations. No system-call audit. |
| Roadmap §3 deliverables and tests | Package, six fixture files, TestInvalid, TestPathReferences, TestOperationInventory, TestSchemaGraph, TestLocatedFixtures and boundary suites. | PASS for normalized restrictions and listed test categories. Import errors assessed separately in Task 014. |
| FR-01, import and unsupported versions | In-memory parser and matching inventories above. | PASS for engine. Upload and persistence are later work. |
| FR-02, reject malformed structures and dangling pointers with locations | [Import diagnostics](import-diagnostics.md), TestImportSyntax, TestImportLocations and TestUnusedDeclarations. | PASS for the exercised core subset. PARTIALLY VERIFIED for MVP. See the breakdown below. |
| FR-03, inspect operations and schemas offline | TestOperationInventory, TestSchemaMetadata, TestOffline and TestPipelineEquivalence exercise overrides, all parameter locations, bodies, responses, headers and links. | PASS for core inventory. UI is outside this phase. |
| [ADR 0005](adr/0005-openapi-parser.md), secure 3.0.x processing | Strict decoder, preflight, offline loader and structural checks. TestInvalid, TestOffline and fuzz runs below. | PASS for exercised controls. Structural validation is incomplete. |
| [ADR 0006](adr/0006-schema-reference-graph.md), finite graph and sharing | TestSchemaGraph, TestSchemaLimits, TestSchemaArrayCycle, TestSchemaPointerIdentity and TestSharedPipeline check identity, cycles and limits. | PASS. IDs are document-local. |
| [Schema representation](requirements.md#schema-representation), numeric fidelity | TestSchemaNumberSpellings and TestSchemaValuePresence check zero, absence, large integers, decimals and exponents. | PASS for accepted numeric tokens. No arithmetic equivalence claim. |
| [Capability matrix](schema-capabilities.md#matrix), unsupported features | TestCapabilityPolicy, TestCapabilityConnectedCycles and TestCapabilityDirectionalProperties exercise target policy and propagation. | PASS for represented features. Unmodeled fields cannot be classified. |
| [Located diagnostics](schema-capabilities.md#locations-and-diagnostic-identity) | TestLocatedSharedGraph, TestContextAssociation, TestContextEscapedIdentifiers and TestPipelineEquivalence trace findings to sites and node IDs. | PASS for normalized locations with the original document. |
| [Operation eligibility](schema-capabilities.md#operation-eligibility) | TestOperationEligibility, TestMandatoryChecks and TestNoInputOrBodyChecks verify required blockers, alternatives and independent directions. | PASS for analysis only. |
| NFR-01 and NFR-02, boundaries and independent tests | go list, go doc, vet and backend suite. No other project package in production dependency closure. | PASS locally. kin-openapi transitively imports net/http and os. Its reader denies access. |
| NFR-03, determinism | TestPipelineEquivalence, golden operation and schema expectations and 20 runs check ordering, IDs, diagnostics and eligibility. | PARTIALLY VERIFIED for determinism. Engine comparisons pass. Fresh-process generated case snapshots await generation. |
| NFR-04 and NFR-12, security and privacy | TestOffline, TestSchemaFailures, TestLocatedSharedGraph and FuzzSchemaUsage check destinations and sensitive markers. | PARTIALLY VERIFIED. Future execution authorization, logs, reports and project isolation are outside this package. |
| NFR-05, reliability and [resource controls](security.md#offline-specification-parser) | Boundaries below, TestPipelineDeadlines, TestCancelDuringNormalization, TestCapabilityFailures, TestAnalyzeFailure and race tests. | PARTIALLY VERIFIED. Logical limits pass. Synchronous calls can outlast deadlines. No isolation proof. |
| NFR-06, performance | BenchmarkEngine measures elapsed time and cumulative allocations. | PARTIALLY VERIFIED. Peak memory, near-limit capacity and generation cost unmeasured. |
| NFR-07 through NFR-11, extension, portability, observability, accessibility and demo rebuild | Require a new supported rule, hosted demo, execution, UI or full demo build. | NOT APPLICABLE to core hardening. Hosted verification is NOT VERIFIED. |

### Import diagnostics decision

[FR-02](requirements.md#mvp-functional-acceptance) requires “Malformed documents, invalid structures and dangling internal references produce located diagnostics and block generation for invalid imports.”

| FR-02 check | Result | Evidence and remaining scope |
| --- | --- | --- |
| Malformed document rejection | PASS | TestInvalid and TestImportSyntax cover both encodings, EOF, duplicates, tags and multiple documents. |
| Invalid structures | PASS for represented declarations | Task 013 regressions plus TestImportLocations and TestUnusedDeclarations cover nested, inline and unused structures. No whole-document conformance claim. |
| Dangling references | PASS for supported uses | TestImportLocations checks chains, shared targets, escapes and wrong types. TestSchemaGraph and TestPathReferences preserve valid reuse. |
| Located diagnostics | PASS for supported failures with reliable metadata | Typed extraction, YAML marks, JSON offsets and source paths. Unmarked reader errors, empty input and opaque third-party failures may have no location. |
| Original location correctness | PASS for fixtures | Exact pointer assertions use original keys and array order. Missing fields identify containers. TestImportBounds checks fallback above 8,192 bytes. |
| Zero document | PASS | rejectedImport and FuzzSpecification enforce deep equality with Document{} on error. |
| Successful import pipeline | PASS for parser boundary | Preflight errors return before normalization. Parse discards every failed result. TestPipelineEquivalence exercises only successful parses. Callers must check errors. |
| Generation gate | NOT VERIFIED | No application service or generator exists. Integration must prove an invalid revision cannot be selected or sent to generation. |

**Local recommendation.** The [Phase 3](roadmap.md#3-openapi-specification-engine) portion passes for the represented inventory and schema subset. The unused component gap is closed for supported parameters, headers, request bodies and responses without changing ADR 0006. Coverage of arbitrary third-party failures outside that subset is PARTIALLY VERIFIED. In particular, unmodeled field decode failures can lack context and arbitrary unmodeled declarations can lack dedicated checks. Preserve these limitations for import integration and expand checked positions when support expands. Full MVP FR-02 remains PARTIALLY VERIFIED. Owner acceptance is pending.

The [independent final review](task-014-final-review.md) records subsequent corrections, final verification and the commit recommendation.

## Task 014 verification

On 2027-01-02, Go 1.27.5 darwin/arm64 on Apple M4, the [local commands](#local-verification) passed with both fuzz durations set to 30s. The sandbox initially denied the loopback listener. Authorized verification included TestOffline. The suite passed 69 top-level tests, 159 subtests and 38 seeds across two fuzz targets, with 87.8% statement coverage. All four packages passed uncached and under race detection. Twenty specification runs, vet, build, formatting, module verification and tidy diff passed. Production go list showed no other project package. govulncheck v1.11.0 reported no vulnerabilities using https://vuln.go.dev updated 2026-12-16 21:59:06 UTC. Later advisory coverage remains unverified. Phase 2 remains blocked with reevaluation planned for 2027-01-07.

| Target | Seeds | Starting corpus including cache | Executions | New interesting | Package time |
| --- | --- | --- | --- | --- | --- |
| FuzzSpecification | 26 | 1,755 | 478,458 | 96 | 30.664 s |
| FuzzSchemaUsage | 12 | 143 | 720,804 | 1 | 30.353 s |

Both campaigns passed. FuzzSpecification now compares failure locations, messages and codes, checks sizes, and treats a recovered internal panic as a test failure. These are bounded samples.

### Task 014 measurements

Same 200 ms configuration and -10 suffix as the [Task 013 final measurements](#final-review-measurements). All 48 samples passed in 11.791 s. Times show all runs. Allocation columns show medians. InvalidImport rejects a nested null required entry and reads the escaped source pointer.

| Case | ns/op | B/op | allocs/op |
| --- | --- | --- | --- |
| Catalog/Parse | 58351 / 55819 / 55303 | 89759 | 965 |
| Catalog/Normalize | 6147 / 6129 / 6159 | 9223 | 139 |
| Catalog/Classify | 550.2 / 550.7 / 550.8 | 880 | 15 |
| Catalog/Analyze | 1076 / 1071 / 1079 | 1953 | 34 |
| Catalog/Pipeline | 61587 / 58612 / 59335 | 91784 | 1000 |
| Inventory/Parse | 232466 / 236034 / 239192 | 261027 | 3572 |
| Inventory/Normalize | 28033 / 27285 / 27302 | 34421 | 458 |
| Inventory/Classify | 2732 / 2729 / 2739 | 4931 | 63 |
| Inventory/Analyze | 5966 / 5979 / 6045 | 13369 | 134 |
| Inventory/Pipeline | 243709 / 255774 / 244471 | 274664 | 3708 |
| Shared96/Parse | 4051009 / 4066178 / 4073103 | 5196073 | 64173 |
| Shared96/Normalize | 544487 / 545640 / 543746 | 655115 | 8735 |
| Shared96/Classify | 40353 / 40045 / 39853 | 71793 | 795 |
| Shared96/Analyze | 155804 / 153760 / 154015 | 306510 | 2922 |
| Shared96/Pipeline | 4221012 / 4203013 / 4180640 | 5506236 | 67114 |
| InvalidImport | 4357 / 4579 / 4306 | 5210 | 104 |

Median Parse times compared with the final Task 013 three-run medians changed by +3.0% for Catalog, −2.4% for Inventory and −8.0% for Shared96. Inventory added about 1.3 KiB and 21 allocations per parse. Catalog and Shared96 allocated slightly less. Source checks reuse the preflight traversal and replace the separate sorted path scan. Active references require extra local lookups. These small samples show no consistent slowdown and cannot establish causation, production throughput or peak memory. No timing gate follows.

## Task 013 hardening

A targeted probe found that typed decoding could erase null relationships and empty composition lists, allowing malformed schemas to appear supported. All twelve JSON regression variants failed before correction. The [normalizer](../backend/internal/core/specification/schema.go) now checks original fields for graph nodes. TestInvalidSchemaRelationships checks both encodings. Explicit null annotations remain data. See the [Schema Object](https://spec.openapis.org/oas/v3.0.4.html#schema-object) and [composition constraints](https://datatracker.ietf.org/doc/html/draft-wright-json-schema-validation-00#section-5.22). No new validator, dependency or ceiling was introduced.

Final review reproduced seven additional accepted cases in JSON. Empty required arrays disappeared, null required entries became empty names, null titles and descriptions became empty strings, and discriminators lost missing or null property names and null mapping objects. TestSchemaFieldLoss now checks both encodings and duplicate names. The [required array rules](https://datatracker.ietf.org/doc/html/draft-wright-json-schema-validation-00#section-5.15) require nonempty arrays of unique strings. The existing charged loop reads original entries. TestSchemaRelationshipLocations covers nested and inline schemas, shared recursion and valid empty names and nullable annotations. All named schema components are roots, including unused ones. These checks do not walk unused non-schema components, callbacks or ignored reference siblings.

TestNullSchemaUses reproduces four more cases where explicit null schema links disappeared before node creation. The [operation normalizer](../backend/internal/core/specification/operation.go) checks the same resolved source maps for effective parameter and header schemas and [media schemas](https://spec.openapis.org/oas/v3.0.4.html#media-type-object). Omitted media schemas remain inspectable. A separate probe accepted an empty allOf inside an unused response component with zero graph nodes. Whole-document structural coverage remains incomplete.

Ordering uses normalized slices, sorted map keys and fixed policy order. Field assignment maps populate independent fields with the same invalid-input error category. Tests compare successful values and documented failure categories. They make no promise about which third-party rule wins when multiple errors coexist. The [pipeline tests](../backend/internal/core/specification/hardening_test.go) also exercise 96 operations, two recursive findings from distinct nodes plus one pattern finding per body use, and preservation of input bytes.

### Limit evidence

Ceilings are inclusive. These tests establish logical boundaries only.

| Limit | Enforcement and verification | Remaining exposure |
| --- | --- | --- |
| 1 MiB, lower MaxBytes allowed | parser.go before decode. TestInputCeilings uses below, exact and excess JSON and YAML. TestLimitsAndCancellation checks overrides. | Caller must cap buffering. |
| Depth 64 including root, 20,000 values, 256 literal references | input.go loader, yamlValue and limits.check. TestInputCeilings checks both formats at all three points. TestInvalid rejects aliases, tags, merges and duplicates. | YAML depth can fail as syntax. Trees can allocate before the full count. |
| 20,000 normalization charges and 4 MiB strings | operation.go charge, schema.go and schema_graph.go. TestNormalizationBudget and TestRepeatedAliasCharges exercise shared responses and exact repeated charges. | No independent operation count. Sorting and resolution can precede charges. |
| 1,024 nodes, 2,048 links, 32 active new nodes, 32 alias hops per lookup | schema_graph.go source and schema. TestSchemaLimits covers exact and excess, including shared headers. | Active depth does not bound future walks. |
| 8,192 source pointer bytes and 128 KiB encoded annotations | schema_graph.go and schema.go. TestSchemaCumulativeValues checks both boundaries. | Assembly and encoding may allocate first. |
| 1,024 nodes, 2,048 links, 20,000 records, 4 MiB names and 8,192 findings | capability.go and capability_operation.go. TestCapabilityBudgets, TestCapabilityNameBudget and TestCapabilityAssociationBudget. | A dense parsed document can exceed classifier budgets. |
| 20,000 contextual steps and 8,192 located diagnostics | diagnostics.go checks links before deduplication and diagnostics before append. TestDiagnosticLimits and TestOperationDiagnosticLimit. | Separate expansion budgets. |
| 8,192 effective pointer bytes including token escapes | location.go checks before copying. TestContextPointerBudget exercises exact and excess on parser-accepted media names. FuzzSchemaUsage seeds cover 8,191 to 8,193 bytes after escaping. | URI expansion and repeated display calls are separate. |
| Numeric processing and interruption | capability_policy.go bounds integer parsing by spelling length. TestSchemaNumberSpellings and deadline tests above. | Typed float overflow or underflow may reject inputs earlier. No hard wall-clock or memory guarantee. |

### Performance baseline

Original Task 013 working tree before final review corrections. Go 1.27.5, darwin/arm64, Apple M4, benchmark suffix -10. Three 200 ms samples per case keep 15 cases practical locally. Slash-separated entries correspond to runs 1, 2 and 3. The [benchmark](../backend/internal/core/specification/benchmark_test.go) prepares fixtures outside timing and fails on errors.

- Catalog uses JSON with three operations, an input-free HEAD and a nested component.
- Inventory uses operations.yaml with GET and PUT, effective parameters, shared headers, media, recursion and bodyless statuses.
- Shared96 uses 96 POST paths, 99 nodes and 193 literal references including the recursive child. Each operation has a path parameter and two body uses.
- Parse includes normalization. Normalize rebuilds operations and graph from prepared typed data. Classify and Analyze use a read-only normalized document. Pipeline runs Parse then Analyze including classification once. Each iteration rebuilds stage output. Costs overlap.

| BenchmarkEngine case | Iterations | ns/op | B/op | allocs/op |
| --- | --- | --- | --- | --- |
| Catalog/Parse | 4153 / 4011 / 4401 | 56839 / 55003 / 54795 | 90165 / 90142 / 90163 | 981 / 981 / 981 |
| Catalog/Normalize | 39562 / 39681 / 39333 | 6066 / 6055 / 6048 | 9223 / 9223 / 9223 | 139 / 139 / 139 |
| Catalog/Classify | 429306 / 430370 / 439650 | 546.5 / 546.9 / 549.4 | 880 / 880 / 880 | 15 / 15 / 15 |
| Catalog/Analyze | 225974 / 227998 / 222307 | 1071 / 1062 / 1074 | 1953 / 1953 / 1953 | 34 / 34 / 34 |
| Catalog/Pipeline | 4003 / 4218 / 4080 | 59505 / 57030 / 57302 | 92188 / 92166 / 92198 | 1016 / 1016 / 1016 |
| Inventory/Parse | 1035 / 1066 / 1070 | 234426 / 227012 / 225906 | 259890 / 259888 / 259953 | 3552 / 3552 / 3553 |
| Inventory/Normalize | 8805 / 8587 / 8936 | 27172 / 26894 / 27002 | 34421 / 34420 / 34421 | 458 / 458 / 458 |
| Inventory/Classify | 87516 / 79994 / 86800 | 2741 / 2923 / 2734 | 4931 / 4931 / 4931 | 63 / 63 / 63 |
| Inventory/Analyze | 40008 / 40029 / 39676 | 5990 / 5978 / 5971 | 13369 / 13369 / 13369 | 134 / 134 / 134 |
| Inventory/Pipeline | 972 / 1022 / 987 | 236674 / 258559 / 236630 | 273523 / 273281 / 273407 | 3688 / 3686 / 3688 |
| Shared96/Parse | 60 / 60 / 58 | 3973140 / 3978920 / 3963566 | 5202899 / 5204358 / 5199960 | 64370 / 64383 / 64341 |
| Shared96/Normalize | 446 / 445 / 445 | 535173 / 537387 / 540319 | 655095 / 655120 / 655153 | 8735 / 8736 / 8736 |
| Shared96/Classify | 5960 / 5908 / 5978 | 40736 / 40401 / 40537 | 71795 / 71793 / 71794 | 795 / 795 / 795 |
| Shared96/Analyze | 1510 / 1556 / 1549 | 156110 / 155398 / 155232 | 306516 / 306515 / 306511 | 2922 / 2922 / 2922 |
| Shared96/Pipeline | 51 / 54 / 56 | 4193073 / 4219035 / 4182775 | 5518289 / 5518868 / 5510496 | 67356 / 67356 / 67295 |

Parsing dominates these samples. Shared96 pipeline time ranged from 4.18 to 4.22 ms. Bytes are cumulative allocations per operation. These data establish neither peak memory nor production throughput. No CI threshold or optimization follows from this sample.

### Final review measurements

On 2027-01-01 the corrected schema and operation normalizers at `c98a8dc` plus the working changes used the same machine, Go version and benchmark command. All 45 samples passed in 11.455 s. Times show all three runs. Allocation columns give per-operation medians.

| Case | ns/op | B/op | allocs/op |
| --- | --- | --- | --- |
| Catalog/Parse | 59050 / 54182 / 54119 | 90144 | 981 |
| Catalog/Normalize | 6154 / 6097 / 6205 | 9223 | 139 |
| Catalog/Classify | 554.7 / 555.7 / 551.7 | 880 | 15 |
| Catalog/Analyze | 1089 / 1076 / 1064 | 1953 | 34 |
| Catalog/Pipeline | 56764 / 57457 / 57282 | 92166 | 1015 |
| Inventory/Parse | 229198 / 246994 / 241871 | 259743 | 3551 |
| Inventory/Normalize | 39053 / 28967 / 27320 | 34421 | 458 |
| Inventory/Classify | 3404 / 3086 / 3009 | 4931 | 63 |
| Inventory/Analyze | 6150 / 6218 / 6124 | 13369 | 134 |
| Inventory/Pipeline | 295416 / 275429 / 244434 | 273460 | 3688 |
| Shared96/Parse | 4421888 / 4309491 / 4476747 | 5202079 | 64365 |
| Shared96/Normalize | 598285 / 561879 / 1178335 | 655101 | 8735 |
| Shared96/Classify | 43385 / 46739 / 42257 | 71793 | 795 |
| Shared96/Analyze | 157454 / 157112 / 156327 | 306508 | 2922 |
| Shared96/Pipeline | 4420444 / 4265123 / 4519162 | 5511439 | 67300 |

Inventory pipeline and Shared96 normalization showed wide timing spreads. Repeating with `-bench='BenchmarkEngine/(Inventory|Shared96)/(Normalize|Pipeline)$'` and otherwise identical flags yielded median normalization times of 30,294 and 555,907 ns and pipeline times of 243,758 and 4,289,801 ns respectively. The largest spikes did not repeat. Some normalization overhead remains plausible. Allocation counts stayed close and these samples cannot establish a regression.

### Local verification

Run `make backend-check` from the repository root. From backend run the following commands. The version-qualified scanner invocation avoids modifying module files.

```sh
go test -v ./internal/core/specification
go test -count=1 ./...
go test -race -count=1 ./...
go test -count=20 ./internal/core/specification
go test -cover ./internal/core/specification
go mod verify
go mod tidy -diff
gofmt -l .
go test ./internal/core/specification -run='^$' -fuzz='^FuzzSpecification$' -fuzztime=60s -fuzzminimizetime=100ms -parallel=2
go test ./internal/core/specification -run='^$' -fuzz='^FuzzSchemaUsage$' -fuzztime=60s -fuzzminimizetime=100ms -parallel=2
go test ./internal/core/specification -run='^$' -bench='.' -benchmem -benchtime=200ms -count=3
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -version
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Final review on 2027-01-01 reproduced the HEAD counts and coverage in a separate archive. The corrected tree passed backend-check, all four packages uncached including race detection, 20 specification runs, formatting and module checks. The specification suite reported 64 top-level tests, 130 subtests, two fuzz targets with 33 seeds and 89.9% statement coverage. The pinned source scan reported no vulnerabilities. The scanner and [official database index](https://vuln.go.dev/index/db.json) still reported 2026-12-16 21:59:06 UTC. Coverage after that timestamp remains unverified.

The implementation record reports that the clean baseline passed backend-check and the regular Go commands with 56 top-level tests, 100 subtests and 88.7% statement coverage. Before final review the same checks passed with 61 top-level tests, 117 subtests, two additional fuzz targets, 28 seed cases and 89.1% coverage. Both include full uncached tests, race detection and 20 specification runs. Static checks, build and module consistency passed. The scanner found no vulnerabilities using its 2026-12-16 21:59:06 UTC database. Newer advisories remain unverified. Sandbox cache and DNS restrictions required authorized retries. Local listener access was authorized for the offline tests.

### Fuzz evidence

The [two targets](../backend/internal/core/specification/fuzz_test.go) exercise complementary boundaries. FuzzSpecification starts with six fixture files plus 15 synthetic inputs including malformed, alias, duplicate, unsupported version, external destination, recursive, numeric and Unicode cases. FuzzSpecification checks repeatable parse results or error categories, graph links, empty results on failure, byte and document immutability, analysis stability including limit outcomes, site restrictions and context lookups. FuzzSchemaUsage uses twelve seeds to keep a recursive or shared graph reachable while mutating IDs, direction and escaped tokens. It checks invalid associations, deduplication, sensitive markers, pointer ceilings and URI round trips. The implementation campaigns used 19 and nine seeds respectively. No test recovery was added. The public parser still sanitizes recoverable panics, so the runs cannot prove absence of internal panics.

| Run | FuzzSpecification executions and package time | FuzzSchemaUsage executions and package time |
| --- | --- | --- |
| Initial 30 s without minimization override | 789 in 31.335 s | 20,123 in 31.329 s |
| Follow-up 10 s with 100 ms minimization | 80,259 in 10.312 s | 229,583 in 10.362 s |
| Implementation 30 s after initial correction, same flags except duration | 359,102 in 30.450 s | 707,310 in 30.334 s |
| Review 60 s after schema corrections | 890,215 in 60.332 s | 1,468,957 in 60.325 s |
| Final 60 s after operation corrections | 1,087,188 in 60.745 s | 1,455,421 in 60.317 s |

The first review pair added 527 and eight interesting inputs. The final pair started with 1,349 and 135 corpus entries including the cache and added 212 and five respectively. All completed campaigns passed. A sandbox cache write failure interrupted an earlier attempt and required an authorized retry. Initial counters plateaued after three seconds. Progress resumed with shorter minimization windows. The cause is unproven and slow inputs remain possible. Fuzz cache contents, timing and coverage vary. No failing corpus case was produced. The schema defect came from directed tests. These samples cannot establish exhaustive safety.

## Phase 4 technical readiness

**READY WITH DOCUMENTED NON-BLOCKING LIMITATIONS** for development against successfully normalized documents. Operations expose effective inputs, requiredness, request media, responses and headers. Schema links, capabilities, sites and diagnostic context support independent planning. No technical defect found blocks consuming those interfaces. The future application gate and limitations of source locations remain as described above. Process isolation remains a prerequisite before hostile multi-user imports.

Owner review of Phase 3, the [support matrix](schema-capabilities.md) and [generation budgets](adr/0003-deterministic-test-generation.md) is outstanding. Future generation must check satisfiability, record omissions, distinguish conditional from established coverage and report unsupported features. An invalid input predicts no particular status, including 400. Use documented responses or explicit assertions. No capability level authorizes execution. Future execution requires destination controls at connection time and separate explicit consent for mutations. No Phase 4 implementation, hosted approval or merge follows from this assessment.
