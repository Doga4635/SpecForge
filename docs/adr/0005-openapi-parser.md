# ADR 0005 — Offline OpenAPI 3.0 parsing

## Status

Implemented for Task 008 on the independent engine branch. Parser choice and initial limits await owner review. [ADR 0004](0004-openapi-version-support.md) governs versions. Phase 2 remains blocked.

## Context

The [specification package](../../backend/internal/core/specification) needs an in-memory model, internal reference resolution and document validation without granting network or file access. The first consumer needs ordered operation metadata. We reviewed module source, READMEs, licenses, release metadata and the Go advisory index on 2027-01-01. Both candidates handle OpenAPI 3.0 JSON and YAML and require Go 1.26, compatible with our Go 1.27.5.

## Decision

Pin [kin-openapi v0.154.0](https://github.com/getkin/kin-openapi/tree/v0.154.0) (MIT, released 2026-12-08) and [go.yaml.in/yaml/v4 v4.0.0](https://pkg.go.dev/go.yaml.in/yaml/v4@v4.0.0) (Apache-2.0, released 2026-11-04). YAML v4 is already a dependency of kin-openapi. Direct use provides a node tree and parser depth checks before alias expansion or mapping conversion. Go's JSON syntax checker rejects duplicate names and malformed Unicode. Only checked JSON reaches the typed model.

Use a fresh [Loader](https://github.com/getkin/kin-openapi/blob/v0.154.0/openapi3/loader.go) for ResolveRefsIn with no base location. Reject nonlocal references before resolution. A custom reader supersedes the library's external-reference flag, so ours always denies access. Validate the document using T.Validate. Keep third-party types private, return safe errors and sort metadata independently of library traversal. See the [security limits](../security.md#offline-specification-parser).

## Alternatives considered

[libopenapi v0.46.0](https://github.com/pb33f/libopenapi/tree/v0.46.0) (MIT, released 2026-12-20) offers indexed references, circular reference diagnostics, source information and ordered models. Its [configuration](https://github.com/pb33f/libopenapi/blob/v0.46.0/datamodel/document_config.go) defaults remote and file references off. Avoid BasePath and explicit file or remote permissions to maintain that boundary. Its model and index are useful for later editing and diagnostics. [Full validation](https://pb33f.io/libopenapi/validation/) requires another module. Its go.mod lists six direct requirements including a YAML fork, JSONPath and ordered maps, compared with five for kin-openapi including its validator. These are upstream manifest counts including test dependencies. Both need explicit sorting for equivalent inputs in different source orders. The smaller integration surface and built-in coded validation errors favor kin-openapi. No performance comparison was conducted.

## Trade-offs

- The [backend graph](../../backend/go.mod) adds two direct and four indirect modules to the parser build. JSON Pointer, swag/jsonname and jsonschema/v6 carry Apache-2.0 licenses. x/text carries BSD-3-Clause. Preserve applicable licenses, notices and attribution before redistribution. No project distribution license has been selected.
- The [Go advisory index](https://vuln.go.dev/index/modules.json) listed historical kin-openapi issues with fixes through v0.149.0 and returned no exact entries for the other candidate or YAML v4. The initial graph brought x/text v0.14.0 with module-only [GO-2026-5970](https://pkg.go.dev/vuln/GO-2026-5970) and [GO-2026-6629](https://pkg.go.dev/vuln/GO-2026-6629). Pin v0.41.0 to cover both. The final govulncheck 1.11.0 scan reported no findings against its 2026-12-16 database. Newer issues may be absent. The alternative's full graph was not scanned.
- Preflight adds allocations. Library validation is structural and incomplete. Disable example and default instance checks and schema pattern compilation to limit work on user data. Validation success grants no execution capability. Preserve composition in the input without promising generation support.

## Consequences

The parser stays inside the backend module and is reusable by its future CLI and services. Callers retain the original bytes if needed. No upload endpoint, storage or normalized schema graph is introduced. Track module checksums and repeat the [parser regression tests](../testing-strategy.md#task-008-parser-checks) on updates.

## Revisit when

Before exposing import, measure CPU and memory, address isolation, add located diagnostics and review reference coverage. Reassess the library for dialect changes, new advisories or unresolved validation gaps.
