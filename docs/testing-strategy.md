# Testing strategy

The backend currently tests configuration, HTTP liveness routing and cancellation during serving. Run `make test` at the repository root. The frontend shell has the regression checks below. Core checks are listed below. Persistence and end-to-end product suites remain planned. Map each test to a [requirement](requirements.md) or specific regression. Keep fast tests independent of PostgreSQL, containers, live DNS and public services.

## Local container regression checks

Use a fresh Compose project name and a private environment file outside both build contexts. Use only disposable test credentials. Follow the [local workflow](local-development.md). Never attach a verification project to an existing user volume.

1. Verify missing and empty passwords fail quiet configuration validation. Check that alternate port numbers retain host_ip 127.0.0.1. Review filtered contexts and image history without printing credentials.
2. Run backend unit and race tests, vet, formatting and build. Exercise the default native listener, wildcard rejection with production mode, the explicit IPv4 wildcard exception, malformed opt-ins and unauthorized addresses.
3. Run the native frontend checks below, including a preview with npm run start. Build the two container images. Start frontend alone with `docker compose up -d --wait --wait-timeout 120 frontend`. Verify the Overview and static resources independently. Repeat browser checks on the packaged app.
4. Start the full stack and inspect real container health, port mappings, service DNS, PID 1 user IDs, mounts, privileges and dropped capabilities. Confirm no application receives database credentials. Verify GET /healthz and HEAD / from the host.
5. Test PostgreSQL authentication over service DNS with a valid and invalid password. Run SELECT 1 and check current_database(), data_directory and the volume mount. Record the result of `SELECT system_identifier FROM pg_control_system()` privately. This identifies the initialized cluster without creating a table.
6. Restart and wait for health. Stop the services and inspect backend shutdown logs, PostgreSQL shutdown and exit codes. Run down, verify the volume remains and bring the stack up again. Check the cluster identifier has not changed and repeat authenticated SQL. Finish with down without deleting volumes.
7. Run npm audit and scan the final local images with Docker Scout when available. Record architecture and severity counts. Scanner findings require review of affected packages, available patches and runtime exposure.

### Task 004 verification record

Verified on macOS 27.3.1 ARM64 with Docker Desktop Engine and CLI 29.9.3, Compose v5.7.1 and Linux ARM64 images. The manifests include AMD64. An AMD64 runtime and a separate Compose v2 binary were not tested.

- Go 1.27.3 tests, race detection, vet, formatting and compilation passed. The native process listened only on loopback. Node 26.13.1 and npm 11.20.0 passed clean installation, lint, type checking, formatting and build. Native dev and preview returned HTTP 200 on loopback. The Node 26.15.1 container build installed the unchanged dependency set with npm ci.
- Quiet validation rejected missing and empty passwords. Alternate ports kept the loopback address. The filtered build contexts contained only the expected four Go/module files and fifteen frontend source/configuration files. No test password appeared in image histories or application environments.
- Both images built. The standalone frontend served HTTP 200 with the other services stopped. Chrome loaded CSS, both fonts and the inline SVG. Theme persistence, sidebar toggling, skip navigation and drawer keyboard behavior worked at the tested sizes with no console errors, hydration warnings or failed assets.
- All services became healthy. The host received HTTP 200 and the expected JSON from the API. Runtime inspection confirmed fixed loopback publication, no PostgreSQL publication, working service DNS, no privileged or host-mounted containers and read-only application roots. PID 1 ran as UID 65532, 1000 and 70 for backend, frontend and PostgreSQL respectively.
- PostgreSQL 18.7 rejected a wrong password and accepted an authenticated TCP query returning 1 and the expected database. The cluster identifier survived recreation and down/up with the same named volume. No test tables were needed.
- Restart restored health. Docker delivered SIGTERM to both applications. The API logged graceful shutdown and exited 0. Next.js exited 143, its installed server's explicit SIGTERM cleanup status. PostgreSQL handled SIGINT and exited 0. The verification projects were brought down without deleting volumes.
- The final cached build took 4.25 seconds on this host. Docker image inspect reported 27.9 MB for backend, 276.2 MB for frontend and 439.9 MB for PostgreSQL, using decimal units. These observations are not performance targets.
- npm audit found zero known vulnerabilities. Docker Scout 1.28.0 found none in the final ARM64 application images. The pinned PostgreSQL image had 4 critical, 33 high, 26 medium and 3 low findings. Scout associated them with the Go standard library and x/sys in the official gosu layer. Track upstream image updates, review and rescan before wider use. The scan alone does not establish exploitability or security.

## Frontend shell regression checks

After `npm ci` in `frontend/`, run `npm run lint`, `npm run typecheck`, `npm run format:check`, `npm run build` and `npm audit`. Start `npm run dev` with a fresh browser profile at [the local address](http://127.0.0.1:3000/). No Go process or target service is needed.

1. At 1440×900 expect dark mode, the Overview heading and one current navigation link. Verify that the six planned items offer no actions. Collapse the sidebar and expand it again.
2. Tab to the skip link and press Enter. Focus must reach the main landmark. Toggle the theme with the keyboard and reload. Check that light mode persists and that focus remains visible in each theme.
3. At 768×1024 and 390×844 the sidebar yields to a menu button. Open the drawer with Enter. Focus should start at Close navigation, cycle inside the drawer with Tab and return to the trigger after Escape.
4. Check for horizontal document overflow, clipped text, browser errors and hydration warnings. Emulate reduced motion and inspect transition duration. Compare foreground and background luminance for normal text, highlights and focus outlines after token changes.

### Task 003 verification record

The clean install, lint, type check, formatting check, production build and backend Make checks passed. npm audit reported zero known vulnerabilities. A temporary Chrome DevTools Protocol check exercised the development server at the three sizes above. Dark default, light persistence, sidebar resizing, skip navigation, keyboard theme selection, mobile focus containment, Escape and focus restoration worked. The final pass recorded no document overflow, console errors or hydration warnings. A reduced-motion button reported zero transition duration.

The focus outline measured 2px in both themes. Calculated contrast exceeded 6:1 for muted text and highlights on their shell surfaces and 6.6:1 for the tested focus ring pairs. This is a spot check. Other browser engines, physical touch devices and screen readers remain unverified. No browser runner is installed in the repository.

## Unit and fixture tests

Use table-driven Go tests beside the package under test. Assert typed outcomes, stable diagnostic codes and document pointers. Check user-facing text separately where wording matters. Exercise application services with small controlled substitutes for storage and time. Test REST mapping through local handlers. Test frontend loading, empty, partial, denied and failure states through visible behavior and accessible names.

Keep private inputs in package testdata and shared synthetic fixtures under the proposed tests/fixtures path. Pair inputs with reviewed inventories, cases, observations or expected findings. Include equivalent YAML and JSON, malformed files, escaped and cyclic pointers, path overrides and unsupported rules. Record why each fixture exists. Never refresh snapshots automatically during verification. Review changes alongside generator and schema policy changes.

## Determinism and boundaries

- Repeat generation in fresh processes with fixed source, generator version, configuration and seed. Compare ordered canonical cases, provenance and diagnostics. Vary map insertion order, serialization and worker scheduling. Exclude only runtime metadata.
- Change one recorded input at a time. Verify replay from saved provenance and confirm a seed change cannot affect operations that use no randomness.
- Check minimum and maximum values, immediate neighbors, exclusive edges, equal bounds, impossible domains, zero lengths, Unicode lengths, empty arrays, enum membership, missing versus null and nested optional recursion. Use independent expected values to avoid testing a generator solely against itself.
- Verify each intended negative rule actually fails. Test below, at and above every generation budget. Confirm truncation is visible and stable. Distinguish timed interruption from deterministic truncation.

## Contract and reporting tests

| Controlled observation | Expected evidence |
| --- | --- |
| Documented status, compatible JSON media type with parameters and valid body | Pass with matching response definition |
| Unlisted status without fallback | Status violation |
| Exact and default responses both available | Exact match takes priority |
| Wrong media type or missing required body | Located contract failure |
| Malformed documented JSON or wrong nested type | Distinct decoding or schema finding with safe location |
| Documented bodyless response with no body | No invented schema assertion |
| Negative input with multiple documented outcomes and no rejection rule | Check applicable contract rules and mark rejection indeterminate |
| Unsupported assertion with no definitive failure | Skipped with diagnostic |
| Connection timeout or truncated response | Error without a fabricated contract verdict |

Combine pass, fail, error and skipped cases. Check totals, precedence, preserved findings, stable ordering and report sanitization. Confirm errors do not expose payloads.

## Integration and end-to-end

1. Exercise the full core against local HTTP fixtures with the explicit [local profile](security.md). Capture encoded requests and simulate slow headers, streaming, disconnects, cancellation and redirects. Verify deadlines and resource cleanup.
2. Use disposable PostgreSQL databases for clean migrations, upgrades, rollback on failed writes, project scoping and restart recovery. Evaluate Compose and Testcontainers before selecting orchestration. Never use developer or production data.
3. Drive REST import through saved results. Simulate a write failure after dispatch and verify no automatic replay. Ensure invalid versions cannot be selected for execution.
4. From a clean Compose environment, use the dashboard to import, inspect, generate, authorize and run against a disposable fixture. Verify a known pass and mismatch, reload saved evidence and tear down isolated state. Repeat keyboard navigation in both themes and check narrow screens, visible focus and screen-reader labels.

## Security regression suite

Use injected DNS answers and recording dialers. Never contact real metadata endpoints or public targets. Assert zero prohibited connections and zero unauthorized requests, including after a policy change.

- Cover IPv4, IPv6, mapped addresses, mixed DNS results, rebinding, local exceptions, redirects, encoded path escapes, proxy settings and forged headers. Verify the actual dial address and TLS hostname.
- Reject absent, stale or mismatched grants, unapproved mutations and attempts to enable local policy through uploads. Count requests at the target.
- Exercise oversized uploads, YAML aliases, deep graphs, excessive candidate attempts, slow responses, decompression limits and concurrent run ceilings with bounded synthetic fixtures.
- Seed fake secrets in nested input, headers, URLs, errors and responses. Search logs, traces, reports and browser output for markers. Confirm hostile markup stays inert and foreign project identifiers cannot retrieve data.

## Task 005 local verification

The [CI guide](ci.md) covers job details, local reproduction and maintenance. Phase 2 awaits owner review, security decisions and the first successful hosted Linux AMD64 run.

- On macOS ARM64, Go 1.27.3 passed formatting, vet, tests, race checks, module consistency and build. An isolated unformatted file and a deliberately failing test both caused nonzero Make exits. No go.sum was generated.
- govulncheck 1.11.0 identified GO-2026-7052, GO-2026-7038 and GO-2026-6859 in standard-library call paths with Go 1.27.3. That scan failed. The 1.27.5 toolchain passed module checks, vet, tests, race detection, build and source scan. Task 006 supersedes the original minimum. Static paths do not demonstrate exploitability.
- Node 26.13.1 and npm 11.20.0 passed npm ci, lint, type checking, formatting, build and the lockfile check. Full and production audits reported zero findings. The container build exercised Node 26.15.1.
- Docker 29.9.3 and Compose 5.7.1 passed quiet validation, both builds, pull, health and actual runtime checks. The disposable Linux ARM64 project passed the API, Overview, eleven static assets and TCP PostgreSQL checks before and after the lifecycle script. The high-severity gate returned status 2. The local failure-path cleanup removed both temporary projects and their disposable volumes only.
- Trivy 0.77.0 with the December 31, 2026 database reported 3 high, 6 medium and 3 low findings in each application image. The three high rows per image represent CVE-2026-124747 across related Alpine BusyBox packages. PostgreSQL had 1 critical, 32 high, 38 medium, 7 low and 1 unknown. Trivy warned that Alpine 3.25 was absent from its EOL list. See the [per-advisory review](postgres-findings.md).
- actionlint 1.7.12 validated the YAML and Actions syntax. Bash syntax checks passed. Each pinned action was checked against the upstream release, tag reference and action metadata. The Linux scanner archive checksum was verified. Hosted execution, hosted cache behavior, artifact upload, scheduling and branch protection remain unverified. No new browser run was required for this task.

## CI and future work

As each component lands, add GitHub Actions checks for formatting, static analysis, type checks, unit tests, deterministic snapshots and builds. Run isolated integration jobs with disposable services and browser tests once available. Use minimal permissions, no external target credentials and sanitized artifacts. Report skipped jobs explicitly. Require applicable checks before release. Repository CI is independent of post-MVP consumer integrations.

During MVP verification, record fixture sizes, runner details, repeated timings, memory and allocations for import and generation. Establish budgets only after reviewing variance. Review all FR and NFR rows against test results or manual evidence, including accessibility and dependency direction.

Task 013 adds [bounded parser fuzzing](phase-3-review.md#fuzz-evidence) and normalization checks. Later, add property-based checks for valid baseline generation, mutation intent and never dialing denied destinations. Keep minimized, sanitized failures as regression fixtures.

## Task 006 verification

The owner's Foundation CI #1 record for [PR #1](https://github.com/Doga4635/SpecForge/pull/1) shows backend and frontend success. The container job built images and reached healthy API and PostgreSQL, then frontend exited 127 at startup. Restart, Trivy and retention were skipped. Cleanup succeeded. A new native hosted AMD64 run and owner decisions remain required.

### Reproduce the original fault

From the repository root at the Task 006 working tree, use an unused diagnostic tag on a Docker engine with AMD64 support. The original Dockerfile at 195d416 used plain Alpine, copying Node, libgcc and libstdc++.

```sh
git show 195d416:frontend/Dockerfile | docker build --platform linux/amd64 -f - -t sf006-original:amd64 frontend
docker run --rm --platform linux/amd64 --network none --read-only sf006-original:amd64 sh -c 'command -v node; ls -l server.js; ldd /usr/local/bin/node; node --version'
docker run --rm --platform linux/amd64 --network none --read-only sf006-original:amd64
```

Under Docker Desktop emulation the executable and /app/server.js existed. The musl loader emitted `Error loading shared library libatomic.so.1: No such file or directory (needed by /usr/local/bin/node)` and `Error relocating /usr/local/bin/node: __atomic_compare_exchange: symbol not found`. The default command exited 127 before JavaScript could load. Original ARM64 ldd did not require libatomic and Node started. The official AMD64 base resolves it under /usr/lib. This confirms the local defect and explains the hosted symptom. The filtered hosted logs cannot independently identify the missing file.

### Results on 2026-12-31

- macOS ARM64, Go 1.27.5, Node 26.13.1 and npm 11.20.0 passed the [native checks](ci.md#local-reproduction) including race, static build, govulncheck 1.11.0 and both audits with zero reported vulnerabilities. No browser interaction retest. UI, fonts and lockfile unchanged.
- Docker Desktop Engine 29.9.3 and Compose 5.7.1 passed quiet configuration, builds, preflight, Node v26.15.1, health, runtime isolation, Overview HTTP 200, 11 local assets, API and authenticated SQL before and after restart on native Linux ARM64 and emulated Linux AMD64. Verified manifest architectures. API and database exited 0, frontend 143, no OOM. Both isolated stacks and volumes were removed. An AMD64 APK transfer failed initially and succeeded on retry. A local rebuild left stale container IDs, so verification used fresh projects with matching images.
- Docker image inspect sizes in decimal MB went from 276.2 to 310.9 on ARM64 and 267.7 to 303.2 on AMD64. Keeping npm in the official runtime produced 23 high, 14 medium and 5 low ARM64 findings including bundled tar and promzard. Removing the unused tools fixed those runtime findings. Lower layers retain their size.
- Trivy 0.77.0 used the still-valid 2026-12-31 07:08 UTC snapshot, next update January 1 at 07:08 UTC. Fresh mirror and GHCR downloads failed. Trivy warned Alpine 3.25 was absent from its EOL list. Original frontend on both platforms and Task 005 ARM64 backend each had 3 high, 6 medium and 3 low. No original AMD64 backend baseline. [Alpine SecDB](https://secdb.alpinelinux.org/v3.25/main.json) lists CVE-2026-124747 fixed at 1.38.0-r12. Both official application base indexes still shipped r9. Verified r13 availability for x86_64 and aarch64 and pinned busybox, busybox-binsh and ssl_client. Both rebuilt applications reported zero findings on both architectures.
- The initial local Docker index lookup selected ARM64 for emulated PostgreSQL. After correcting platform selection, stopped-container scans returned status 2 on both architectures. PostgreSQL alone had 1 critical, 32 high, 38 medium, 7 low and 1 unknown per platform. See [individual proposals](postgres-findings.md#task-006-proposed-exceptions). No bypass is authorized.
- actionlint 1.7.12, Bash syntax and synthetic secret filtering checks passed. Hosted artifact handling, cleanup after the new failure paths and native hosted AMD64 remain pending.

### Repeat in an isolated project

Run the native checks in the CI guide. Then use Bash from the repository root with Docker, Python 3, jq, Trivy 0.77.0 and a current database. Repeat with amd64 on a capable host. Review the printed reports directory even when the final gate fails.

```bash
(
  set -euo pipefail
  export DOCKER_DEFAULT_PLATFORM=linux/arm64
  export COMPOSE_PROJECT_NAME="sf-ci-$(date +%s)-$$" COMPOSE_DISABLE_ENV_FILE=1
  export COMPOSE_FILE=docker-compose.yml SPECFORGE_DISPOSABLE=1
  export FRONTEND_PORT=0 BACKEND_PORT=0
  POSTGRES_PASSWORD=$(openssl rand -hex 32)
  export POSTGRES_PASSWORD
  reports=$(mktemp -d)/reports
  echo "$reports"
  trap 'docker compose down --volumes --remove-orphans' EXIT
  bash scripts/ci/test-diagnostics.sh
  make docker-config
  make docker-build
  docker compose pull postgres
  docker compose create --no-build
  bash scripts/ci/diagnose.sh preflight
  make docker-up
  make smoke-test
  bash scripts/ci/lifecycle.sh
  bash scripts/ci/scan-images.sh "$reports"
)
```

## Task 007 hosted verification

On 2027-01-01 [PR #1 run 53115846068](https://github.com/Doga4635/SpecForge/actions/runs/53115846068) tested head `cfc5098130392d6cfd1867481213a04bf744deb8` on Ubuntu 24.04 Linux AMD64. Checkout logged synthetic merge `ade143f` into `d9f064f`. Backend and frontend jobs passed, including Go formatting, vet, tests, race, module checks, build and govulncheck, npm ci, lint, type checking, formatting, build, lockfile and audits.

The [container job](https://github.com/Doga4635/SpecForge/actions/runs/53115846068/job/164479805299) passed architecture, diagnostics, configuration, pinned builds, Node preflight, service health, HTTP, runtime controls, authenticated SQL, shutdown and restart checks. The AMD64 startup regression is resolved for these builds. The image gate exited 2. Artifact upload and disposable cleanup passed.

Downloaded [artifact 18392570591](https://github.com/Doga4635/SpecForge/actions/runs/53115846068/artifacts/18392570591) (ZIP SHA-256 `b2be36ce8c8d7eaa17bef734241f1d8c1ad6399cd884bac702f065d9cac81b10`, seven-day retention). Each report had architecture amd64 and matching image and scanned IDs. Application repository digests were null. The PostgreSQL index matched Compose and the AMD64 manifest referenced the reported config.

| Service | Hosted config SHA-256 | Findings |
| --- | --- | --- |
| Backend | `c7a1eaf64f89045eba5e2381ceb69cfd46650238b8e4031e9a27f3e608f8a79b` | 0 |
| Frontend | `b2945bb667340df7289f0b836c3ef0fa5e1806d2a40a0eec483aeeafa8dcb777` | 0 |
| PostgreSQL | `3489980cd9c3fb65e251bedfaf4d04da2c088b63580c2c161c03bca50c589938` | 79 including 33 blockers |

Trivy 0.77.0 downloaded schema 2 at 2027-01-01 08:55:35 UTC. UpdatedAt was 2026-12-31 07:08:14 UTC and NextUpdate was 2027-01-01 07:08:14 UTC. The download was already 1 h 47 min past the advertised refresh time. The script checks version and presence of UpdatedAt, without comparing NextUpdate to scan time. Treat this as dated evidence only. Require a current snapshot and repeat all gates before sign-off. See the [individual comparison](postgres-findings.md#task-007-owner-review).

Task 007 reused the hosted application checks and Task 006 cross-platform builds because no application, build or workflow input changed. Locally, actionlint, Bash syntax, diagnostic filtering, quiet Compose validation, relative Markdown links and proposal coverage checks passed. The [eight PostgreSQL scans and lifecycle tests](postgres-findings.md#official-image-comparison-on-2027-01-01) used disposable projects and the same dated DB for comparison. No new application scan or hosted run was triggered.

## Task 008 parser checks

From backend run `go test -count=5 -cover ./internal/core/specification` and from the root run `make backend-check`. On 2027-01-01 both passed locally with Go 1.27.5 including race detection. The targeted run reported 88.0% statement coverage. See [dependency scan limitations](adr/0005-openapi-parser.md#trade-offs). No Task 008 hosted result is claimed.

- [Synthetic fixtures](../backend/internal/core/specification/testdata) compare JSON and YAML against the same expected metadata, including an empty path and multiple operations. Tests cover patch versions, escaped internal pointers, recursion, composition, nullability and exclusive bounds.
- Negative cases include invalid syntax, duplicate keys, missing fields, unsupported versions, invalid operations, unresolved references, YAML tags, merges, aliases and multiple documents. Check sentinel errors, zero results and absence of synthetic secret markers.
- Check byte, nesting, value and reference caps and pre-cancelled contexts. Loopback HTTP and TLS listeners count connections and requests while processing references and server metadata. Exercise the loader's deny-all reader directly with network and file targets including a readable temporary file. This tests the policy boundary without tracing OS-level file access.
- Before public import, add adversarial memory and time measurements, process-level isolation tests, broader reference graph fixtures and diagnostic location snapshots.

## Task 009 operation checks

The [operation tests](../backend/internal/core/specification/operation_test.go) compare differently ordered [JSON](../backend/internal/core/specification/testdata/operations.json) and [YAML](../backend/internal/core/specification/testdata/operations.yaml) against the same complete inventory. Parallel parses check stable ordering and independent metadata for shared responses. Cases cover all parameter locations, inheritance, replacement, serialization defaults and overrides, content parameters, optional bodies, status ranges, headers, recursive schema markers, alias chains and escaped pointers.

Negative cases cover malformed templates, duplicate parameters, invalid responses, reference type mismatches, ambiguous Path Items, cycles, prohibited external references and sensitive error markers. Reused responses separately exercise record and string limits. The Task 008 pre-cancellation, loopback and file policy tests remain in the suite. Mid-call interruption of third-party code is unverified.

On Go 1.27.5 darwin/arm64, `go test -count=20 ./internal/core/specification` passed and `go test -cover ./internal/core/specification` reported 87.0% statement coverage. Full backend tests, race, vet, build, formatting, module verification, tidy diff and `make backend-check` passed locally. govulncheck 1.11.0 reported no findings using a database dated 2026-12-16 21:59:06 UTC. Coverage of newer advisories remains unverified.

## Task 010 schema graph checks

The [schema tests](../backend/internal/core/specification/schema_test.go) compare reordered [JSON](../backend/internal/core/specification/testdata/schemas.json) and [YAML](../backend/internal/core/specification/testdata/schemas.yaml) to one expected graph. Parallel parses mutate returned values independently. Operation and catalog fixtures now assert node IDs, immediate references and exact graphs. Tests check edge bounds, unused components, shared aliases, escaped tokens, distinct inline sources, recursive objects, arrays and composition, arbitrary values, exact numbers and all additionalProperties states.

[Regression tests](../backend/internal/core/specification/schema_validation_test.go) cancel synchronously during graph traversal and check for a zero document. They compare numeric spellings across JSON and YAML, exercise float64 rejection, check pointer identity and mutate one of two independent results. Boundary tests cover exact and excess node, link, depth, alias, pointer and encoded value limits, including repeated source charges. Negative cases include reference-only cycles, wrong targets, secret markers and pre-cancellation. Loopback connection counters and the file policy tests include external discriminator destinations. No mid-library cancellation or production memory guarantee is inferred.

Local Go 1.27.5 verification passed for `make backend-check`, full tests, uncached race tests, vet, build, module verification, tidy diff, formatting, targeted graph and security checks and 20 specification suite runs. Package statement coverage was 86.0%. govulncheck 1.11.0 reported no findings with its 2026-12-16 21:59:06 UTC database. Newer advisories and hosted CI remain unverified.

## Task 011 schema capabilities

The [capability tests](../backend/internal/core/specification/capability_test.go) compare the [policy](schema-capabilities.md) against synthetic declarations and existing JSON and YAML fixtures. They check reason order, target differences, private markers, exact numeric spelling, operation associations, repeated independent results and input immutability. Shared children, self-edges, mutual recursion with a late restriction and reversed child order exercise aggregation. Invalid links, exact and excess budgets and synchronous cancellation before and during traversal must return an empty result.

Local Go 1.27.5 verification passed backend-check, uncached race tests, 20 specification runs, module verification, tidy diff and formatting. Final review added inactive flag, directional property, connected cycle, repeated name, operation association and parser-accepted finding boundary cases. Specification package statement coverage was 88.1%. Hosted CI was not evaluated.

## Task 012 located analysis

[Location tests](../backend/internal/core/specification/diagnostics_test.go) compare existing JSON and YAML fixtures, verify classifier parity and inspect parameter, media, status and header contexts. Synthetic inputs exercise escaped tokens, percent encoding, inline definitions, shared diamonds, recursion, private markers, concurrent reads, cancellation and empty failure results. One thousand uses of a graph with 19 child links consume exactly 20,000 steps. Another fixture repeats eight restrictions 1,024 times. Each test adds one more unit and requires ErrLimit.

[Eligibility tests](../backend/internal/core/specification/eligibility_test.go) check independent directions, optional omission, required blockers, alternative media and statuses, missing schemas, bodyless declarations and unsupported nested properties against the [operation policy](schema-capabilities.md#operation-eligibility).

Local backend-check, verbose specification tests, uncached race tests, 20 specification runs, module verification, tidy diff and formatting passed. Final review covered mandatory headers, mixed alternatives, absent inputs, status-only responses, mismatched sites, escaped Unicode identifiers, operation diagnostics and display pointer boundaries. Specification package statement coverage reached 88.7% after review, compared with 88.3% initially and 88.1% for Task 011. Hosted CI remains unverified.

## Task 013 specification hardening

See the [acceptance matrix](phase-3-review.md), [reproduction commands](phase-3-review.md#local-verification), [boundary tests](phase-3-review.md#limit-evidence) and [allocation measurements](phase-3-review.md#performance-baseline). Run fuzz campaigns individually with bounded workers. Seed cases run in ordinary Go tests. No timing threshold is enforced.

## Task 014 import diagnostics

Run the [diagnostic tests](../backend/internal/core/specification/import_error_test.go) alongside the existing successful pipeline, offline and budget suites. Compare exact pointers across encodings, syntax marks, sensitive keys, chained references, cancellation, unused declarations and escaped pointer limits. FuzzSpecification compares diagnostic copies and private pointers, checks bounds and fails on recovered panics. See the [local review](phase-3-review.md#task-014-verification) for commands and results.

## Task 015 generation contracts

From backend run `go test -v ./internal/core/generation`, repeat both core packages with `-count=20` and run `go test -race -count=1 ./...`. Run `make backend-check` at the root. The [tests](../backend/internal/core/generation) compare JSON and YAML preparation, operation restrictions, normalized sites, rejected imports, exact values, diagnostic safety, expectations, outcomes and counter boundaries. Rejecting a zero document exercises only the parser and preparation boundaries. Full FR-02 needs application selection tests. Fresh-process case snapshots, independent validity checks and integrated truncation tests await strategies and assembly.

## Task 016 schema values

Use the commands above and the [schema value policy](schema-values.md). Pipeline tests compare inline JSON and YAML documents, including shared references, direction and fixed expected outputs. Exercise each observed cancellation checkpoint on representative successful paths. Check exact decimal arithmetic independently of public capability gates. From backend run each target separately.

```sh
go test ./internal/core/generation -run='^$' -fuzz='^FuzzDecimal$' -fuzztime=30s -parallel=2
go test ./internal/core/generation -run='^$' -fuzz='^FuzzGenerate$' -fuzztime=60s -parallel=2
go test ./internal/core/generation -run='^$' -bench=. -benchmem -count=3
```

Generation benchmarks exclude preparation and restore capacities between iterations. Arithmetic includes a fresh work counter. Record the environment and all samples. Fuzzing, statement coverage and microbenchmarks leave application gates, suite costs and peak memory open.

## Task 017 request construction

Run the backend regressions above. From backend run `go test ./internal/core/generation -run='^$' -fuzz='^FuzzRequest$' -fuzztime=60s -parallel=2`. For a diagnostic control repeat with `-fuzztime=30s` and `-fuzzminimizetime=0s`. Record starting corpus sizes separately. Then run the three-sample generation benchmark command separately. BenchmarkRequest measures scalar, mixed-location, JSON object body and encoding-heavy construction with prepared sessions and restored allowances.

The [request tests](../backend/internal/core/generation/request_test.go) compare independently specified output for normalized JSON and YAML operations. The [serialization tests](../backend/internal/core/generation/serialize_test.go) cover malformed inputs, omissions, injection, unsupported styles, exact limits, shared capacity and interruption. FuzzRequest checks repeated path segments and query round trips with standard decoders, verifies header bytes and predicts failures independently for valid UTF-8 strings up to 4096 bytes. See the [review evidence](task-017-final-review.md) for campaign limitations. This evidence covers the offline [matrix](request-construction.md#serialization-matrix). Application import gating, destination checks, peak memory and full serialization conformance remain open.
