# Testing strategy

The backend currently tests configuration, HTTP liveness routing and cancellation during serving. Run `make test` at the repository root. The frontend shell has the regression checks below. Engine, persistence and end-to-end product suites remain planned. Map each test to a [requirement](requirements.md) or specific regression. Keep fast tests independent of PostgreSQL, containers, live DNS and public services.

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
- govulncheck 1.11.0 identified GO-2026-7052, GO-2026-7038 and GO-2026-6859 in standard-library call paths with Go 1.27.3. That scan failed. The 1.27.5 toolchain passed module checks, vet, tests, race detection, build and source scan. Keep the module minimum unchanged and use the patched toolchain. Static paths do not demonstrate exploitability.
- Node 26.13.1 and npm 11.20.0 passed npm ci, lint, type checking, formatting, build and the lockfile check. Full and production audits reported zero findings. The container build exercised Node 26.15.1.
- Docker 29.9.3 and Compose 5.7.1 passed quiet validation, both builds, pull, health and actual runtime checks. The disposable Linux ARM64 project passed the API, Overview, eleven static assets and TCP PostgreSQL checks before and after the lifecycle script. The high-severity gate returned status 2. The local failure-path cleanup removed both temporary projects and their disposable volumes only.
- Trivy 0.77.0 with the December 31, 2026 database reported 3 high, 6 medium and 3 low findings in each application image. The three high rows per image represent CVE-2026-124747 across related Alpine BusyBox packages. PostgreSQL had 1 critical, 32 high, 38 medium, 7 low and 1 unknown. Trivy warned that Alpine 3.25 was absent from its EOL list. See the [per-advisory review](postgres-findings.md).
- actionlint 1.7.12 validated the YAML and Actions syntax. Bash syntax checks passed. Each pinned action was checked against the upstream release, tag reference and action metadata. The Linux scanner archive checksum was verified. Hosted execution, hosted cache behavior, artifact upload, scheduling and branch protection remain unverified. No new browser run was required for this task.

## CI and future work

As each component lands, add GitHub Actions checks for formatting, static analysis, type checks, unit tests, deterministic snapshots and builds. Run isolated integration jobs with disposable services and browser tests once available. Use minimal permissions, no external target credentials and sanitized artifacts. Report skipped jobs explicitly. Require applicable checks before release. Repository CI is independent of post-MVP consumer integrations.

During MVP verification, record fixture sizes, runner details, repeated timings, memory and allocations for import and generation. Establish budgets only after reviewing variance. Review all FR and NFR rows against test results or manual evidence, including accessibility and dependency direction.

Later, add bounded fuzzing and property-based checks for parser termination, normalization stability, valid baseline generation, mutation intent and never dialing denied destinations. Keep minimized, sanitized failures as regression fixtures.
