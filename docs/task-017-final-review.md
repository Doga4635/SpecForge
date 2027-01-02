# Task 017 final review

## 1. Executive summary

Local review on January 2, 2027 covered the complete offline construction change against the Task 017 contract, AGENTS.md, requirements, architecture, security model, roadmap, testing strategy, relevant ADRs, Phase 3 evidence and Tasks 015–016. I traced prepared inputs through publication and compared the code with [the construction contract](request-construction.md). The review found diagnostic defects and test gaps. Corrections preserve the supported encodings, successful outputs and resource limits. No open blocking defect was identified. Owner approval is pending.

## 2. Repository state

Branch `feat/test-case-generation-engine` and local `origin/feat/test-case-generation-engine` both resolve to `3cebeba98f10a16d1b1e54fcb16a774e6606783a`, “feat(core): implement deterministic schema value generation and exact constraint arithmetic”. The next two log entries were 694fc02 and 3b1034e. No remote refresh. The initial review inventory matched all 13 expected files with an empty index. The final inventory adds only this report. Section 19 gives both states.

## 3. Findings

Locations refer to backend/internal/core/generation. No Critical or High finding.

| Severity | Location and evidence | Impact and resolution |
| --- | --- | --- |
| Medium | serialize.go parameter and path, generator.go failure. Generating an unconstrained path string returned an empty witness. Nullable query generation chose null. TestRequestWitnessGaps reproduced caller-error or unsupported classifications even with valid alternatives. | Could wrongly exclude an eligible site or blame the caller. Classify failed witness selection separately and retain the responsible site. Fixed, including mixed dot segments. |
| Low | serialize.go parameter. TestHeaderEligibility found the same generic reason for an unlisted scalar header and unsupported representations. | Consumers could miss a policy restriction. Keep the rejection and expose a fixed header-specific reason. Fixed. |
| Low | request.go body and serialize.go path. TestRequestFailureLocation reproduced a lost unique body site and a literal suffix budget failure attributed to the previous parameter. | Incorrect diagnostic scope. Locate a unique site and clear the slot for literal failures. Fixed. |
| Low | serialize_test.go FuzzRequest omitted paths and permitted arbitrary safe-value rejection. TestRequestLimits compared a diagnostic with itself. | False confidence in behavior. Added independent success and rejection predictions, repeated substitutions and exact codes. Fixed. |
| Informational | specification eligibility and serialize.go allowedHeader. Required X-Tenant-ID can be eligible yet unconstructible. | Documented policy boundary. Keep the narrow list pending any separate expansion decision. |

## 4. Header allowlist

Phase 3 checks simple scalar serialization. It does not assign trust to a header name. TestHeaderEligibility covers required and optional headers, allowed case variants, X-Tenant-ID, Host and Authorization. An absent optional slot is safe. Missing required input fails. An included otherwise valid unlisted field fails with UnsupportedSerialization and reason `header_not_allowed`, distinct from UnsupportedCapability and a schema finding. Earlier input or schema failures can take precedence.

Only X-Trace, X-Trace-ID, X-Request-ID, X-Correlation-ID and X-Client-Version can be emitted. The token check precedes lowercase comparison, so case folding here is ASCII. Binding still uses the exact declaration. All declarations participate in collision detection, including omitted fields. Invalid tokens, nonprintable or non-ASCII values and edge spaces fail. No blanket X- exception. The security model calls for a narrow allowlist. These particular names are a conservative offline choice, with no assurance about their meaning at a target.

## 5. Resource accounting

[ADR 0007](adr/0007-generation-domain.md) limits aggregate logical JSON. Generate charges a returned value once. BuildRequest charges each included logical value once, supplied or generated. Internal run.witness has no publication debit. Passing a previously published Generate result into a request creates another output. A repeated path binding occupies one logical slot.

The second shared TotalBytes allowance counts method, every expanded path occurrence, each encoded query pair with two separators, each header with four formatting bytes, media label and JSON body. Both counters independently default to 1 MiB and cap at 4 MiB. The combined representations may exceed one allowance. The original logical ceiling is preserved. This excludes borrowed metadata, temporary storage, Go overhead and transport framing. It gives no peak memory guarantee.

Copies share pointer-backed budgets. Under single-owner sequential use, construct accumulates local costs against remaining capacity by subtraction. The per-value 128 KiB bound, bounded document strings, 20,000 binding cap and at most three encoded bytes per source byte keep intermediate lengths within int range even on 32-bit systems. Component expansion is reserved before writing. Each logical addition fits its remaining window. Origin text has a separate 4 MiB cap. Work and diagnostics are finite and consumed as performed. After the last context check the three positive debits have already been proved affordable and no nested caller intervenes. The defensive Consume failures would require a broken invariant. There is no lock or concurrent transaction. Cancellation after the last check can race with success.

TestMixedRequestDebits independently totals a POST with repeated path, two query pairs, header, generated body and media label at one below, exact and one above. Copies and later Generate calls see the same balances. TestRequestSharedResources exercises the reverse order, diagnostic and origin exhaustion. TestRequestLimits interrupts at each observed checkpoint. Failures publish nothing, preserve output balances and retain work.

## 6. Future strategy compatibility

Task 018 can request witnesses or supply a checked NewValue, including a safe alternative to an empty path string. Task 020 can supply valid endpoints. TestStrictStrategyBoundary accepts 2 and rejects an omitted required query, a missing JSON property, 1 outside the enum, -1 and 3 outside bounds and a quoted number of the wrong type. Strict construction cannot currently emit these intentional violations.

Task 019 will need explicit identification of the intended omission at parameters or body, or a targeted evaluation exception at value/check, including nested properties. Preserve identity, unrelated checks, shape and capability gates, parameter, component, path and publication. Invalid path structure and unsafe headers remain forbidden even for negative cases. No bypass, strategy or execution permission was added.

## 7. URI encoding and path safety

Templates are URI syntax. Leading //, raw query or fragment syntax, backslash, malformed escapes, invalid UTF-8, controls and escaped separators, percent or dots fail. Safe literal %3F and %23 remain encoded. Decoding and reparsing them could introduce delimiters. Repeated interior slashes and trailing slash are preserved. Preparation associates required placeholders. Substitution rejects empty and separator values and checks complete segments for . and .. after concatenation. TestMixedDotSegment covers two adjacent slots.

Logical path and query data use uppercase escapes outside the unreserved set. Query slash becomes %2F, text %2F becomes %252F, space becomes %20 and the plus in 1.2500e+01 becomes %2B. TestParameterStyles, TestUnsafeComponents and TestBuildRequest check literal expectations including Unicode, delimiters, empty query and repeated expansion. Execution must preserve these boundaries, avoid extra decoding or normalization, and recheck actual destination and scope. This is no SSRF guarantee.

## 8. Eligibility and constructability

Parse normalizes effective declarations. Prepare checks associations and derives fresh analysis. Site policy gates included values. Eligibility describes represented capabilities. It guarantees neither a suitable witness nor sufficient capacity. Structured parameters, cookies and unsupported media fail on inclusion. A nullable schema can allow a JSON null body while explicit parameter null has no encoding. An emitted witness that cannot fit the location is inconclusive. Explicit unsafe input is inconsistent. Unsupported required representations cannot silently disappear. Exhaustion is separate. A caller planning coverage must still inspect aggregate restrictions and omitted sites.

## 9. Correctness and architecture

The index and exact template/method identify an operation in one immutable successful parse. Location/name pairs bind unordered inputs to normalized positions. The builder enforces schema IDs and exactly one source. Zero slots preserve absence. A nil body precludes a media selector. Automatic selection requires one bare JSON representation. Explicit selectors match declared spelling. A trial with Application/JSON and application/json failed upstream with content-keys-overlap. No fabricated document was needed.

Compared with HEAD, witness retains build, work charge, NewValue and request-direction check in order. Standalone Generate still owns final charging and publication. Arithmetic code is unchanged. TestBuildRequest reverses bindings, compares costs and snapshots, then mutates returned slices and rebuilds. Map iteration never determines output. Ordinary result copies can share slices. Never mutate the borrowed graph or share a generator concurrently. Core imports flow toward specification with standard library URL decoding only in the new serializer.

## 10. Security

No HTTP client, DNS, target, credential retrieval, storage or application dependency was added. POST is data only. Cookie input has no emission path. Header allowlisting excludes authentication, framing, routing and override fields. No caller data enters fixed diagnostic messages. Operation identity, logical values, query strings and permitted headers may contain sensitive information and must stay out of logs. Bounded prepared metadata, explicit value checks, work charges and cancellation constrain amplification. Future connection authorization, redirect policy, credential isolation and mutation consent remain mandatory.

## 11. Corrections

Added the fixed reasons `header_not_allowed` and `unencodable_witness`. The latter maps to Inconclusive and StrategyLimitation. Preserved explicit unsafe and unsupported classifications. Corrected site attribution for generated dots, unique missing bodies and literal path suffixes. No change to Phase 3, supported names, arithmetic, allowances or execution scope.

## 12. Regression tests

Seven additional named tests supplement the eleven original Task 017 tests. TestHeaderEligibility, TestRequestWitnessGaps, TestRequestFailureLocation and TestMixedDotSegment cover the diagnostic corrections. TestStrictStrategyBoundary and TestMixedRequestDebits check strict input and accounting. TestRequestDefensiveLimits covers nil and zero sessions, oversized names and late reservation failures for query, header, media and path. Strengthened TestRequestLimits, TestUnsafeComponents and FuzzRequest. The fuzz target checks independent sessions, C0/C1 controls, ASCII restrictions, repeated segments, bounded expansion and standard decoder round trips. It skips invalid UTF-8 and inputs over 4096 bytes. Literal malformed escapes are tested separately.

## 13. Fuzz verification

Go 1.27.5 on darwin/arm64, Apple M4, two workers per run. Section 22 gives commands. The writable Go cache was /private/tmp/specforge016-cache. Baselines include seeds and existing cached inputs. Elapsed times are Go package times including startup and teardown.

| Target | Requested | Elapsed | Baseline | Executions | New interesting | Total corpus | Failures |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| FuzzRequest with fuzzdebug | 60s | 61.370s | 276 | 136,597 | 31 | 307 | 0 |
| FuzzRequest without minimization | 30s | 30.460s | 307 | 567,564 | 67 | 374 | 0 |
| FuzzDecimal | 15s | 15.386s | 246 | 404,648 | 12 | 258 | 0 |
| FuzzGenerate | 15s | 16.265s | 264 | 99,163 | 4 | 268 | 0 |

The primary count stopped advancing from the 12s report through shutdown. Debug logs show noncrashing inputs 31f7895d and d153b40d queued for minimization near 11s, with results only after stop, each reporting zero minimization time. This is consistent with outstanding minimization work or worker reporting delays. It does not measure time inside BuildRequest. The control advanced at each full interval. Different starting corpora, debug logging and overlapping backend checks prevent a causal comparison. Neither regression campaign had a sustained flat interval. No failing input, limit bypass or reproducible algorithmic hang was isolated. Historical Task 016 plateau cause remains PARTIALLY VERIFIED. No limit adjustments.

## 14. Benchmarks

Same environment, after all fuzzing, three samples in order. Package elapsed 32.631s. Request benchmarks use prepared sessions and restore allowances per iteration.

| Workload | ns/op | B/op | allocs/op |
| --- | --- | --- | --- |
| BenchmarkExact-10 | 8316, 8258, 8240 | 10752, 10752, 10752 | 80, 80, 80 |
| BenchmarkGenerate/Scalar-10 | 2560, 2559, 2561 | 3110, 3110, 3110 | 77, 77, 77 |
| BenchmarkGenerate/Object-10 | 2263, 2264, 2271 | 4108, 4108, 4107 | 65, 65, 65 |
| BenchmarkGenerate/Array-10 | 15894, 14995, 14939 | 23485, 23485, 23486 | 491, 491, 491 |
| BenchmarkGenerate/Shared-10 | 3820, 3929, 4031 | 5229, 5230, 5229 | 146, 146, 146 |
| BenchmarkRequest/Scalar-10 | 1145, 1132, 1191 | 1606, 1606, 1606 | 32, 32, 32 |
| BenchmarkRequest/Multi-10 | 10380, 9645, 9917 | 14176, 14172, 14176 | 257, 257, 257 |
| BenchmarkRequest/Body-10 | 2952, 2803, 2762 | 4184, 4184, 4184 | 97, 97, 97 |
| BenchmarkRequest/Escaping-10 | 19211, 19001, 20332 | 18804, 18798, 18799 | 52, 52, 52 |

Request median ns/op compared with the implementation report changed from 1101 to 1145 for Scalar, 9493 to 9917 for Multi, 2730 to 2803 for Body and 19011 to 19211 for Escaping. Allocation counts remained 32, 257, 97 and 52 respectively. Byte differences are small. Three local samples show variation and do not establish a significant regression or a performance threshold. These allocations do not measure peak memory.

## 15. Coverage review

Final statement coverage was 94.6% generation and 88.0% specification. The first review profile showed 93.8% generation. Defensive tests raised it to 94.4% and the independent 8192-byte pointer fixture to 94.6%. That fixture deliberately lengthens prepared input metadata before session creation, following the existing Generate regression. It tests the guard without assuming the parser accepts every such document.

BuildRequest, parameters, locate, reserve, jsonMedia, component and literalPath reached 100%. Uncovered construct paths (90.3%) are the post-reservation Consume errors. In body (97.6%) the ambiguous automatic selector is guarded upstream. In value (93.2%) wrong target, inconsistent context and malformed internal Value require violating preparation or the public constructor contract. Parameter (90.6%) retains structured, bad JSON and unknown-location defenses after earlier gates. Path (95.3%) has unmatched-token and missing-map-entry guards after preparation and requiredness. Witness reached 91.7%. These are statement measures only.

## 16. Command outcomes

Section 22 contains the verification commands by directory. All final commands succeeded locally. Initial focused regressions exposed the diagnostic defects in section 3 before correction. A draft case-ambiguity builder test stopped at the parser as described in section 9 and was removed. Focused generation reruns passed. Full backend verification was repeated after the defensive and pointer tests. No production or fuzz target change followed the campaigns.

| Check | Result |
| --- | --- |
| Branch, log, revision pair, status and cached stat | Expected refs, initial and final inventories in sections 2 and 19, nothing staged |
| make backend-check | Passed vet, tests, race, module gates and CGO-disabled trimmed API build |
| Verbose generation, uncached all packages and uncached race | Passed, all five backend packages passed both full runs |
| Both count=20 commands | Passed all repetitions |
| Both cover commands, generation profile and function report | Passed, section 15. Specification coverage reused the Go cache, separate uncached tests also passed |
| Core import listing and generation dependency closure | 230 entries, only generation and specification in the project namespace. No reverse dependency |
| Module verify, tidy diff and gofmt listing | Verified, no tidy diff, no formatting output |
| Four campaigns and three-sample benchmarks | Passed, sections 13–14 |
| Diff checks, tracked stat, untracked enumeration, protected-path comparisons | Clean whitespace, eight tracked changes with 80 insertions and 32 deletions, six untracked files, protected paths unchanged |
| Independent untracked file and documentation checks | Reviewed contents, final newline, whitespace, Go formatting, matrix sequence and local links |

## 17. Acceptance matrix

76 PASS and 3 NOT APPLICABLE. No criterion depends on an unresolved change to policy. Criteria 3 and 4 refer to the observed pre-implementation state, which cannot be recreated from the final dirty tree alone.

| # | Original criterion | Result | Evidence |
| ---: | --- | --- | --- |
| 1 | Correct active branch verified. | PASS | Branch command returned feat/test-case-generation-engine. |
| 2 | Task 016 prerequisite commit verified. | PASS | HEAD and tracking ref both equal 3cebeba98f10a16d1b1e54fcb16a774e6606783a. |
| 3 | Clean initial working tree and staging area verified. | PASS | Pre-implementation status and cached diff were empty. Review started with the expected 13 unstaged files. |
| 4 | Baseline backend verification completed. | PASS | Pre-edit make backend-check passed. Repeated locally after corrections. |
| 5 | Existing generation domain model reused appropriately. | PASS | RequestResult embeds existing logical Request data, Value slots and Origins. |
| 6 | Generation-to-specification dependency direction preserved. | PASS | Core import listing shows generation imports specification in one direction. |
| 7 | No HTTP execution coupling introduced. | PASS | New serializer uses net/url for decoding. No HTTP execution entry point. |
| 8 | No persistence or frontend coupling introduced. | PASS | Project dependencies in the closure are the two core packages only. |
| 9 | No unnecessary third-party dependencies introduced. | PASS | No new external import or module diff. |
| 10 | Previously accepted specification engine preserved. | PASS | Specification directory diff against HEAD is empty. |
| 11 | Structured request construction contract implemented. | PASS | RequestInput and BuildRequest expose typed inputs and terminal RequestResult. |
| 12 | Operation identity preserved. | PASS | TestRequestAssociation rejects wrong method and out-of-range indexes. |
| 13 | Parameter identity and location association validated. | PASS | Same id in query and path binds independently in TestBuildRequest. Wrong site or schema fails. |
| 14 | Missing required values handled explicitly. | PASS | TestRequestAssociation checks absent parameter and body. |
| 15 | Optional omission handled consistently. | PASS | TestUnsupportedParameters preserves the zero slot and omits the pair. |
| 16 | Unexpected or conflicting values rejected. | PASS | Unknown, duplicate, double-source and no-source inputs fail in TestRequestAssociation. |
| 17 | Absent, null, and empty values distinguished appropriately. | PASS | TestRequestBody and TestParameterStyles distinguish null, absent, empty containers and empty text. |
| 18 | Existing schema value generation reused. | PASS | Generate and value both call run.witness. |
| 19 | Future strategy-controlled value input supported by the construction boundary. | PASS | TestStrictStrategyBoundary supplies a checked endpoint explicitly. |
| 20 | No partial request reported as successful. | PASS | rejectRequest asserts zero logical and serialized payload on failures. |
| 21 | Explicit serialization support matrix established. | PASS | The construction guide specifies location, style, explode and restrictions. |
| 22 | Supported path serialization implemented correctly. | PASS | TestParameterStyles checks both simple scalar explode choices. |
| 23 | Path template substitution verified. | PASS | TestBuildRequest substitutes both id occurrences with identical encoded text. |
| 24 | Unresolved mandatory placeholders rejected. | PASS | TestPrepareAssociations rejects missing or renamed slots. Missing bindings fail before expansion. |
| 25 | Supported query serialization implemented correctly. | PASS | TestBuildRequest checks encoded names, values and normalized pair order. |
| 26 | Repeated query keys preserved. | NOT APPLICABLE | Only one pair per supported scalar binding. Structured repetition is unsupported and duplicate bindings conflict. Query uses an ordered slice. |
| 27 | Query explode semantics verified for supported combinations. | PASS | TestParameterStyles checks both form explode settings. |
| 28 | Supported header serialization implemented correctly. | PASS | TestHeaderEligibility and TestParameterStyles check exact literal output and case. |
| 29 | Case-insensitive header collisions handled. | PASS | TestHeaderAndCookiePolicy rejects X-Trace plus x-trace. |
| 30 | Supported cookie serialization implemented correctly. | NOT APPLICABLE | Phase 3 defines no supported cookie representation. No cookie output path exists. |
| 31 | Cookie collisions and unsafe delimiters handled. | PASS | TestHeaderAndCookiePolicy rejects duplicate bindings and delimiter-bearing cookie values. |
| 32 | Unsupported serialization combinations rejected explicitly. | PASS | TestUnsupportedParameters checks content, structured types, styles and allowReserved. |
| 33 | Context-specific encoding implemented. | PASS | TestParameterStyles checks URI escaping separately from raw headers. |
| 34 | Double encoding prevented. | PASS | Literal %20 is preserved and logical %2F becomes %252F with one decoding round trip. |
| 35 | Reserved character handling documented and tested. | PASS | TestUnsafeComponents and the guide cover escaped separators, query delimiters and percent syntax. |
| 36 | Supported JSON request body construction implemented. | PASS | TestBuildRequest checks generated object JSON and readOnly exclusion. |
| 37 | Required and optional body semantics preserved. | PASS | TestRequestAssociation and TestRequestBody cover missing required and omitted optional bodies. |
| 38 | Absent body and JSON null distinguished. | PASS | TestRequestBody distinguishes absent bytes from nullable null. |
| 39 | Media type selection deterministic. | PASS | Automatic JSON selection in mixed media and exact spelling in TestRequestRestrictions. Upstream overlap rejected. |
| 40 | Unsupported media types handled explicitly. | PASS | XML-only and explicit text/plain cases fail without fallback. |
| 41 | Exact numeric values preserved. | PASS | Large integers, long fractions, 1e-400 and 1.2500e+01 retain exact text. |
| 42 | Header injection prevented. | PASS | Token checks, CRLF, control, whitespace and protected-name tests. |
| 43 | Cookie injection prevented. | PASS | No cookie emission. Header policy also blocks Cookie. |
| 44 | Supported path and query encoding prevents unintended structural interpretation. | PASS | Complete segment checks and independent path and query decoding in FuzzRequest. |
| 45 | Relevant resource limits enforced. | PASS | TestRequestDefensiveLimits, TestRequestLimits and TestRequestRestrictions cover metadata, work, depth and byte limits. |
| 46 | Aggregate resource accounting preserved. | PASS | TestMixedRequestDebits and TestRequestSharedResources cover copies and mixed calls. |
| 47 | Encoding expansion accounted for. | PASS | Pre-write sizing and a 100000-space expansion rejection in TestRequestLimits. |
| 48 | Context cancellation propagated. | PASS | Checkpoint sweep verifies interruption without retained debits. |
| 49 | Caller-owned data protected from unexpected mutation. | PASS | TestBuildRequest compares snapshots and mutates independent results. |
| 50 | Deterministic request representation verified. | PASS | Reordered bindings and equivalent YAML and JSON return equal structured output. |
| 51 | Deterministic diagnostic behavior verified. | PASS | TestRequestAssociation compares repeated failures. Location tests check exact site identity. |
| 52 | Successful construction does not imply execution authorization. | PASS | POST fixture returns data without a destination, credentials or consent. |
| 53 | Supported serialization unit tests implemented. | PASS | TestParameterStyles covers all three supported parameter locations. |
| 54 | Independent expected serialization outputs tested. | PASS | TestBuildRequest uses literal expected bytes independent of the implementation. |
| 55 | Unsupported combination regression tests implemented. | PASS | TestUnsupportedParameters asserts UnsupportedSerialization and finding indexes. |
| 56 | End-to-end core integration tests implemented. | PASS | Fixtures parse, prepare, bind, generate and serialize through the core API. |
| 57 | JSON and YAML integration coverage included. | PASS | TestRequestYAML compares referenced schemas across both formats. |
| 58 | Resource boundary and adversarial tests implemented. | PASS | Exhaustion, cancellation, malformed escapes, collisions and repeated expansion tested. |
| 59 | Meaningful native Go fuzz target implemented. | PASS | FuzzRequest predicts success or rejection and checks repeated segments, bounds and determinism. |
| 60 | Bounded fuzz campaigns completed or limitations explicitly reported. | PASS | Four completed campaigns recorded in section 13. |
| 61 | Confirmed fuzz defects addressed or documented as blockers. | NOT APPLICABLE | No confirmed fuzz defect in any campaign. Reporting pauses remain qualified. |
| 62 | Representative benchmarks implemented and executed. | PASS | Nine workloads sampled three times in section 14. |
| 63 | Existing specification and generation tests pass. | PASS | Both core suites passed in backend-check and fresh runs. |
| 64 | Uncached backend tests pass. | PASS | All five packages passed count=1. |
| 65 | Race detection passes or verification limitations are reported. | PASS | All five packages passed race count=1. |
| 66 | Repeated package tests pass. | PASS | Generation and specification passed count=20. |
| 67 | Coverage results reported and meaningful regressions investigated. | PASS | Section 15 inspects residual guards and coverage movement. |
| 68 | Module integrity and formatting checks completed. | PASS | Module verification passed, tidy and gofmt clean. |
| 69 | Relevant documentation updated. | PASS | README, ADR, architecture, roadmap, security, tests and construction guide reviewed. |
| 70 | Supported and unsupported serialization combinations documented. | PASS | Guide matrix explicitly excludes cookies and structured parameters. |
| 71 | Security and execution boundaries documented. | PASS | Guide and security document reserve actual authorization for execution. |
| 72 | Task 016 limitations preserved unless independently resolved. | PASS | Arithmetic, witness limitations and historical plateau caveat retained. |
| 73 | Approved product requirements unchanged. | PASS | Requirements diff against HEAD empty. |
| 74 | PostgreSQL security controls unchanged. | PASS | Compose, pins, findings and security exceptions unchanged. |
| 75 | Infrastructure and CI configuration unchanged. | PASS | No changes to .github, scripts, build files or CI policy. |
| 76 | Phase 4 and Phase 5 scope boundaries preserved. | PASS | No strategies, planner, suite assembly or network execution added. |
| 77 | Local verification distinguished from hosted CI and merge approval. | PASS | Only local checks reported. Hosted CI and integration remain separate. |
| 78 | Final file scope reviewed. | PASS | All tracked changes and untracked contents reviewed against section 19. |
| 79 | No staging, commit, push, merge, or pull request modification performed. | PASS | Empty index, unchanged refs and local-only action history. |

## 18. Documentation

README and architecture describe the offline entry point. ADR 0007 records the extra allowance. Roadmap preserves Phase 4 scope. Security and testing guidance distinguish local construction from execution. Review edits clarify required unlisted headers, witness gaps, site attribution, future extension points and fuzz controls. This document records the independent reassessment.

## 19. Final file inventory

The first eight paths were modified at review start and remain unstaged. The next five were untracked and remain so. The last file is new in this review. Review corrections touched generator.go, all four request and serialization Go files, the guide and testing strategy.

```text
 M README.md
 M backend/internal/core/generation/diagnostic.go
 M backend/internal/core/generation/generator.go
 M docs/adr/0007-generation-domain.md
 M docs/architecture.md
 M docs/roadmap.md
 M docs/security.md
 M docs/testing-strategy.md
?? backend/internal/core/generation/request.go
?? backend/internal/core/generation/request_test.go
?? backend/internal/core/generation/serialize.go
?? backend/internal/core/generation/serialize_test.go
?? docs/request-construction.md
?? docs/task-017-final-review.md
```

## 20. Owner decisions

Existing policy supports narrow header handling, mandatory input checks, separate execution authorization and bounded logical JSON. The precise five names and the same-size independent serialized allowance are implementation choices. I recommend retaining both. Named additions could improve compatibility after owner review of each field's routing and credential risks. A broad denylist would leave unknown privileged fields exposed. Combining both byte budgets would reduce available logical capacity and change the accounting contract. Neither expansion nor a combined ceiling is needed here. No unresolved scope decision prevents review for commit. Owner approval to commit is still required.

## 21. Remaining limitations

No confirmed unresolved Task 017 defect. The supported subset excludes structured parameters, cookies, unlisted headers and non-JSON bodies. A usable witness may require explicit selection. Sessions require immutable revisions and sequential access. Historical plateau attribution is incomplete. Peak memory and wider adversarial analysis belong to Task 022.

Phase 2 Foundation remains blocked by the PostgreSQL container security gate. Reevaluation is planned for January 7, 2027. No vulnerability exception or suppression was introduced. Phase 3 local technical acceptance covers represented core behavior only. Application-level MVP FR-02 remains partially verified. Phase 4 remains open. Hosted CI, integration into main and execution approval are separate and unverified here.

## 22. Manual owner verification

Run from the repository root on the review branch. Use a writable Go cache. The campaigns below use the original review cache location on macOS. Corpus state and timing will vary. Inspect the untracked paths separately because ordinary git diff excludes them.

```sh
set -e
git branch --show-current
git log -3 --oneline --decorate
git rev-parse HEAD '@{u}'
git diff --check
git diff --stat
git status --short
git ls-files --others --exclude-standard
git diff --cached --stat
git diff --exit-code HEAD -- backend/go.mod backend/go.sum
git diff --exit-code HEAD -- backend/internal/core/specification
git diff --exit-code HEAD -- docs/requirements.md
git diff --exit-code HEAD -- .github scripts Dockerfile backend/Dockerfile Makefile docker-compose.yml docs/ci.md docs/task-014-final-review.md docs/task-015-final-review.md docs/task-016-final-review.md docs/phase-3-review.md docs/postgres-findings.md docs/security-exceptions.md
git diff
for file in backend/internal/core/generation/request.go backend/internal/core/generation/request_test.go backend/internal/core/generation/serialize.go backend/internal/core/generation/serialize_test.go docs/request-construction.md docs/task-017-final-review.md
do
  cat "$file"
done
make backend-check
cd backend
go version
go test -v ./internal/core/generation
go test -count=1 ./...
go test -race -count=1 ./...
go test -count=20 ./internal/core/generation
go test -count=20 ./internal/core/specification
go test -cover ./internal/core/generation
go test -cover ./internal/core/specification
go test -coverprofile=/tmp/specforge-generation-task017-review.out ./internal/core/generation
go tool cover -func=/tmp/specforge-generation-task017-review.out
go list -f '{{.ImportPath}}: {{.Imports}}' ./internal/core/...
go list -deps ./internal/core/generation
go mod verify
go mod tidy -diff
gofmt -l .
export GOCACHE=/private/tmp/specforge016-cache
GODEBUG=fuzzdebug=1 go test ./internal/core/generation -run='^$' -fuzz='^FuzzRequest$' -fuzztime=60s -parallel=2
go test ./internal/core/generation -run='^$' -fuzz='^FuzzRequest$' -fuzztime=30s -parallel=2 -fuzzminimizetime=0s
go test ./internal/core/generation -run='^$' -fuzz='^FuzzDecimal$' -fuzztime=15s -parallel=2
go test ./internal/core/generation -run='^$' -fuzz='^FuzzGenerate$' -fuzztime=15s -parallel=2
go test ./internal/core/generation -run='^$' -bench='.' -benchmem -count=3
cd ..
git diff --check
git status --short
git diff --cached --stat
```

## 23. Final verdict

**READY TO COMMIT WITH DOCUMENTED NON-BLOCKING LIMITATIONS, PENDING PROJECT OWNER APPROVAL**

Focused corrections passed regression, race, repeated, fuzz and scope checks. The three inapplicable items reflect the supported subset and absence of confirmed fuzz failures. This verdict is limited to the local Task 017 change. No staging, commit, push, merge, pull request change or Task 018 work occurred.
