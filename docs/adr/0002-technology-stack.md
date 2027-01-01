# ADR 0002 — Technology stack and repository

## Status

Approved stack and backend and frontend foundations. Remaining backend candidates are open for review.

## Context

SpecForge needs bounded HTTP execution, relational history, a technical web UI and reproducible local verification. The owner has selected the stack.

## Decision

Use a monorepo with Go, Next.js and TypeScript, PostgreSQL, Tailwind CSS and shadcn/ui, Docker and Docker Compose, and GitHub Actions. Keep AI post-MVP. Repository checks can start during foundation. Customer-facing CI/CD integrations follow the MVP.

Task 002 approves a single Go 1.27 module at `github.com/Doga4635/SpecForge/backend`, environment configuration, net/http routing, log/slog logging and testing with net/http/httptest. These standard packages cover the current liveness service without external dependencies.

### Task 003 frontend selection

Use the stable npm release of Next.js 16.5.3 evaluated for this task, React and React DOM 19.3.1 and strict TypeScript 6.0.3. The installed Node.js 26.13.1 satisfies the Next minimum of 20.9 and ESLint 10 requirements. npm 11.20.0 produced the [lockfile](../../frontend/package-lock.json). Use npm ci after checkout. No global toolchain change is required.

- Tailwind CSS and its PostCSS adapter 4.3.5 use CSS-first tokens. The [manual shadcn/ui setup](https://ui.shadcn.com/docs/installation/manual) uses [Tailwind v4 and React 19](https://ui.shadcn.com/docs/tailwind-v4), local component source and components.json. No runtime shadcn package or CLI is required. Radix Dialog 1.3.8 underpins Sheet. clsx 2.1.1 and tailwind-merge 3.7.3 compose classes.
- Lucide React 1.98.0 supplies icons. next-themes 0.4.6 handles persistence. Fontsource variable Inter and JetBrains Mono 6.0.2 supply local files to next/font/local without contacting a font CDN during builds.
- ESLint 10.17.0 runs the Next 16.5.3 Core Web Vitals plugin, typescript-eslint 8.79.0 and React Hooks 7.1.1 directly. The bundled Next preset pulled plugins declaring support only through ESLint 9. The direct configuration avoids incompatible peers and the unsupported ESLint 9 release. TypeScript 7 exceeded the lint tooling's supported range of versions below 6.1. Prettier 3.10.3 handles formatting separately.
- Keep [next-env.d.ts](https://nextjs.org/docs/app/api-reference/config/typescript) generated and ignored. Framework agent file generation and experimental upgrade reminders are disabled to preserve the repository's own instructions. The local npm server and build scripts disable Next telemetry.

### Task 004 local image selection

The Dockerfiles and Compose file pin official multi-platform index digests alongside tags. An index lets Docker resolve Linux ARM64 or AMD64 without forcing emulation. Pins prevent tag drift but also delay security fixes until reviewed. Refresh the tag and index together, rebuild, rescan and repeat the local checks. Do not reuse a database volume across unreviewed major or locale changes.

| Role | Tag | Reason |
| --- | --- | --- |
| Go build | golang:1.27.5-alpine | Patched 1.27 builder after Scout flagged the initial 1.27.3 standard library. Task 006 aligns the module minimum with this patch. |
| API runtime base | alpine:3.25 | CA bundle and BusyBox wget for the existing health endpoint. No compiler or extra probe executable. |
| Node build and runtime | node:26.15.1-alpine | [Node 26 LTS](https://nodejs.org/en/about/previous-releases) and matching musl environments for the locked native packages. |
| Database | postgres:18-alpine | Official initialization and versioned PGDATA. The initial Debian variant had substantially more Scout findings. |

The API build caches module downloads and Go compilation, disables cgo and trims local paths. A scratch or distroless runtime would omit shell tooling but require a separate HTTP probe or application change. Debian slim offers glibc compatibility and wider system tooling at a larger footprint. Alpine uses musl, so future native libraries and database collation requirements need reevaluation.

The Node image installs the lockfile with npm ci before copying application sources. The container build alone sets NEXT_STANDALONE=1 to enable [Next.js standalone output](https://nextjs.org/docs/app/api-reference/config/next-config-js/output). Task 006 uses a fresh stage from the same official Node base for the traced server, dependencies, local assets and public directory. Manually extending the smaller Alpine copy list would require tracking architecture-specific dependencies across releases. The official image owns the loader and libraries. Remove npm and npx from the runtime filesystem because the standalone server does not use them and bundled packages added high findings. Lower image layers still cost space. Both application runtimes pin three signed Alpine BusyBox packages until the official indexes contain the fix. Exact revisions can disappear from mirrors, in which case builds fail and require a reviewed refresh. Recheck the Alpine versions, ldd output and browser assets when updating the Node pin. Native development and preview retain next dev and next start on loopback. No application dependency versions changed.

### Task 005 verification tooling

Use [GitHub-hosted Ubuntu 24.04 x64](https://docs.github.com/en/actions/reference/runners/github-hosted-runners) and the same Go 1.27.5 and Node 26.15.1 versions as the builders. Task 006 raises only the Go minimum. [GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052) and [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038) require 1.27.5 and [GO-2026-6859](https://pkg.go.dev/vuln/GO-2026-6859) requires 1.27.4 on this line. Automatic selection may obtain a newer toolchain. Use GOTOOLCHAIN=local with the installed CI patch to verify the minimum offline. The existing app has no third-party Go dependencies. Disable setup-go caching until there is a checksum file. Cache npm downloads using the frontend lockfile.

Use [govulncheck](https://go.dev/doc/security/vuln/) for Go call-path evidence and npm audit for both production and development dependencies. [Trivy](https://github.com/aquasecurity/trivy/releases/tag/v0.77.0) supports a checksum-pinned Linux AMD64 CLI, local Docker image IDs, a public database and JSON output without a paid account. Docker Scout remains useful for comparison. Different severity sources and package matching make counts non-interchangeable. One workflow shares build and scan work in the same disposable runner without publishing images. See [maintenance guidance](../ci.md) for refresh and review.

## Alternatives considered

Separate repositories enable independent releases but complicate coordinated contract changes. A single-language TypeScript implementation could reduce toolchains but would replace the approved Go engine. File storage could simplify a demo but adds a second persistence model.

### Candidate evaluation for owner review

| Need | Starting point | Alternative and decision test |
| --- | --- | --- |
| Routing | Standard library net/http | Evaluate Chi if route grouping or middleware becomes difficult to maintain. |
| OpenAPI | Evaluate kin-openapi behind the specification package | Compare another maintained parser if offline resolution, bounded parsing, diagnostics or 3.0.x fidelity fail fixture tests. A custom parser increases conformance work. |
| PostgreSQL | Evaluate pgx for direct access | Compare database/sql with a compatible driver if portability is important. Verify cancellation and transaction behavior. |
| Queries | Begin with explicit parameterized SQL | Consider sqlc when recurring mapping errors justify generated code and an extra build step. |
| Migrations | Evaluate golang-migrate | Compare a controlled SQL runner on ordering, failure recovery and CI reproducibility. |
| CLI | Defer Cobra evaluation to phase 11 | Standard flag handling may suffice for a small command surface. |
| Logs | Prefer log/slog with allowlisted fields | Consider a different structured logger only for demonstrated integration or performance gaps. |
| Tests | Prefer testing and net/http/httptest | Add helpers only for repeated unmet needs. Compare Testcontainers with Docker Compose for PostgreSQL isolation, startup cost and cleanup. |

## Trade-offs

One repository eases coordinated changes. Two language toolchains and container-based tests add build and maintenance cost. Explicit SQL improves visibility while requiring careful mapping tests.

## Consequences

Evaluate candidates in their owning phase. Record maintenance, licensing, security, compatibility and test evidence before adoption. Track manifests, checksums and lockfiles. Backend library candidates remain unversioned. No additional broker, cache cluster or orchestration platform is planned.

## Revisit when

Evidence shows a required capability, security standard, support lifecycle or operating constraint cannot be met economically. Stack changes require explicit owner approval.
