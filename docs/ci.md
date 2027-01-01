# Foundation verification

The [workflow](../.github/workflows/ci.yml) runs on pushes to main, pull requests targeting main, manual dispatch and Mondays at 05:23 UTC. The weekly run refreshes evidence as advisories change. All three jobs start independently on [Ubuntu 24.04 x64 runners](https://docs.github.com/en/actions/reference/runners/github-hosted-runners). Newer runs for the same event and ref cancel superseded work.

| Job | Mandatory work | Timeout |
| --- | --- | --- |
| Backend | Go 1.27.5, gofmt, vet, unit and race tests with native CGO support, tidy diff, module verification, static build, govulncheck 1.11.0 | 15 min |
| Frontend | Node 26.15.1, npm ci, ESLint, strict TypeScript, Prettier, Next build, lockfile check, full and production npm audits | 15 min |
| Containers and image security | Verify runner and engine architecture, build both pinned Dockerfiles, pull PostgreSQL, start, check runtime and HTTP, stop, restart, recheck, scan and clean up | 35 min |

All jobs must pass. The [gate policy](security-exceptions.md) distinguishes blocking and advisory evidence. The workflow has read-only contents permission. Checkout does not persist Git credentials. There are no repository secrets, publication steps, deployment credentials or privileged PR triggers. Review workflow and script changes as executable code before approving a fork run.

The module, CI and builder now require Go 1.27.5 or newer in the approved line. CI and Docker select exactly 1.27.5. No Go dependency cache is needed for the standard-library-only module with no go.sum. Revisit caching when third-party dependencies appear. Node 26 is an [LTS line](https://nodejs.org/en/about/previous-releases) compatible with the declared engine. setup-node caches npm download data keyed to frontend/package-lock.json. Each job has a fresh installation. No service is required by native checks.

## Local reproduction

From the repository root with the [native prerequisites](../README.md), run

```sh
make frontend-install
make check
(cd frontend && npm audit --audit-level=none && npm audit --omit=dev --audit-level=high)
(cd backend && go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...)
```

Use `make backend-check`, `make race-test` or `make frontend-check` for a subset. A Go toolchain change can affect advisories in the standard library. Compare the output of go version with CI. For Docker checks start the [local stack](local-development.md), then run

```sh
make smoke-test
bash scripts/ci/scan-images.sh "$(mktemp -d)/reports"
make docker-down
```

The smoke check needs Python 3, Docker and a running project. It never stops services or removes data. The optional local scan requires Bash, jq, Trivy 0.77.0 and access to the advisory database. Run down even if the gate fails. Native ARM64 results do not certify Linux AMD64.

## Containers and evidence

The CI project is scoped to a numeric run ID and attempt. It disables implicit .env loading, masks a fresh random hex password and shares it only within the container job. Compose sends it only to PostgreSQL. The smoke check reads the actual runtime settings and PID 1 status, checks single loopback bindings, rejects bind mounts, verifies database storage and tests PostgreSQL over TCP using the container's own credentials. No credential appears in a command argument or report.

The lifecycle check stops only an explicitly disposable project. Docker enforces the API grace period. A shutdown log and zero exit are required. Next.js may return 143 on SIGTERM. The restarted stack must pass the same smoke checks. Cleanup runs even after failures and removes only that hosted project's resources, including its disposable volume. Ordinary local down retains data.

Compose creates all containers before the isolated Node preflight. A failed preflight, startup or restart still fails the job. After successful creation, Trivy runs even after functional failure unless cancelled. It scans local image IDs including stopped services. When the container manifest architecture differs from the default image variant, the script exports just that platform to temporary storage and verifies the scanned config digest against the selected manifest. This path needs Docker image save with platform support and an OCI archive. Only filtered JSON leaves the runner. The scanner release archive is SHA-256 verified. A shared database snapshot is downloaded before scanning. The gate checks report identity and architecture and retains all severities, including unfixed findings. The seven-day image artifact contains scanner metadata and filtered service JSON with digest information, package versions, advisory IDs, sources, fix versions and counts. No raw image configuration or environment is uploaded. A finding exits the image script with status 2. Scanner and setup failures also fail CI. Check the failed step and completeness of all three reports before interpreting counts.

To diagnose failures, inspect the first failing step, service state, exit, OOM, health, image ID and architecture. The preflight filters both streams and propagates the command status. Diagnostics classify loader, relocation, executable, permission and module failures using fixed labels only. Input is limited to 40 log lines and 64 KiB per service, plus 4 KiB of daemon error. Labels are hints and untrusted text can trigger them. No arbitrary message is safe to echo. Run `bash scripts/ci/test-diagnostics.sh` to check filtering and failure propagation. Check Docker connectivity, free ports, registry limits, database download errors and the platform reported by the runner. Reproduce locally with matching pins. Keep raw inspection data and logs private. Do not bypass a failure by disabling an audit or changing severity thresholds.

## Maintenance and hosted verification

- For actions, compare the official release and Git tag with the commit in the upstream repository. Peel annotated tags and review action metadata and changes. Update the full SHA and release comment together. Validate with actionlint.
- Refresh the official multi-platform image index pins as described in [ADR 0002](adr/0002-technology-stack.md). Evaluate the Go builder, CI patch, native minimum and race support together. Check Node support, package engines and both native and Alpine builds. Review intentional npm manifest and lockfile changes together and verify with npm ci.
- Verify govulncheck against its Go module tag and Trivy against the official release and archive digest. Update scanner versions, checksum and report parsing together. Recheck output schemas and a known failure case.
- Dependabot was evaluated for GitHub Actions, gomod, npm and Docker. Defer enabling it until the hosted baseline is reviewed. Weekly grouped patch updates for Actions and npm, separate image updates and Go updates once external modules exist would limit review noise. Check Compose image pins separately. No automatic merging.
- After owner review and separate authorization to publish changes, verify a new run for [PR #1](https://github.com/Doga4635/SpecForge/pull/1) at the reviewed commit. Rerunning the old SHA cannot verify local changes. Inspect all jobs and download the image reports. Manual dispatch requires the workflow on the default branch. After a successful hosted run, consider requiring the three named checks, up-to-date branches, owner review of workflow and policy changes, and dismissal of stale approvals. No settings have been changed.
