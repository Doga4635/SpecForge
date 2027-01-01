# Security gates and exceptions

**Approved exceptions: none.** [Task 006 proposals](postgres-findings.md#task-006-proposed-exceptions) await individual review and have no effect on CI. The [PostgreSQL review](postgres-findings.md) records open findings. It grants no waiver.

## Decision rules

| Evidence | Required result |
| --- | --- |
| govulncheck source scan | Fail on a reachable finding or tool/database failure. Review package-only notices separately. A static call path is evidence for triage, not proof of exploitability. |
| npm audit | Report the full installed tree including development dependencies. Repeat with dev dependencies omitted. High or critical production findings block. Development-only findings are advisory but deserve immediate review if they affect builds or CI. |
| Trivy | Block any high or critical finding in any service, including unfixed findings. Keep all severities and unknowns visible. No ignore file is loaded. |
| Lower or unknown severity | Review the owning component, reachability, fix availability and next patch window. Record follow-up in the review or issue tracker. |
| Scanner failure or unavailable database | Fail the job. Mark the result incomplete. Inspect network, tool version, database timestamp and logs, then rerun. Never call it clean. |

A clean scan completed with zero reported findings in its scope. A passing policy check with advisory findings is distinct from a clean scan. An approved exception would represent explicitly accepted temporary risk. It must leave the underlying finding visible.

## Request and approval

Prefer a supported fixed package or image and a tested upgrade. Propose an exception only when immediate remediation is impractical and there is evidence that residual exposure is bounded. Neither an unpublished port nor the absence of an upstream fix suffices.

Submit one record per finding and affected identity in a reviewed change. Include all of the following.

- Exact CVE or Go advisory, scanner and database timestamp, severity, advisory links and evidence report.
- Exact package and installed version, runtime scope, platform, image digest or lockfile identity and affected service.
- Use of the affected code, prerequisites, reachability evidence, uncertainty, potential impact, risk justification and tested compensating controls.
- Available fixed versions, alternatives considered, remediation plan, accountable person and linked tracking issue.
- Proposal date, next review and hard expiration in UTC. Review within 14 days and expire within 30 days of approval at the latest.
- Status (proposed, approved, rejected, revoked or expired), project owner identity, explicit approval date and durable link to approval.

Until the owner approves, the finding blocks under the rules above. Reassess on every changed digest, dependency version, advisory, exposure or available fix. Revoke outdated records immediately. Expiration restores blocking automatically in any future implementation. Renewal requires new evidence and explicit approval.

There is no bypass mechanism today. Before applying a first approval, add a reviewed machine-readable record and tests for exact matching, wrong versions, changed digests, missing approvals and expiration. Keep raw findings in the report and show the specific approval in the decision. Never create package-wide, image-wide or indefinite exclusions. Protect workflow and policy edits through owner review.
