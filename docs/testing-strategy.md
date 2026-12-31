# Testing strategy

The backend currently tests configuration, HTTP liveness routing and cancellation during serving. Run `make test` at the repository root. The frontend shell has the regression checks below. Engine, persistence and end-to-end product suites remain planned. Map each test to a [requirement](requirements.md) or specific regression. Keep fast tests independent of PostgreSQL, containers, live DNS and public services.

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

## CI and future work

As each component lands, add GitHub Actions checks for formatting, static analysis, type checks, unit tests, deterministic snapshots and builds. Run isolated integration jobs with disposable services and browser tests once available. Use minimal permissions, no external target credentials and sanitized artifacts. Report skipped jobs explicitly. Require applicable checks before release. Repository CI is independent of post-MVP consumer integrations.

During MVP verification, record fixture sizes, runner details, repeated timings, memory and allocations for import and generation. Establish budgets only after reviewing variance. Review all FR and NFR rows against test results or manual evidence, including accessibility and dependency direction.

Later, add bounded fuzzing and property-based checks for parser termination, normalization stability, valid baseline generation, mutation intent and never dialing denied destinations. Keep minimized, sanitized failures as regression fixtures.
