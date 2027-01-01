# ADR 0006 — A finite schema graph per document

## Status

Implemented on the Phase 3 branch for Task 010. The owner provisionally approved the design pending final verification. [ADR 0004](0004-openapi-version-support.md) and [ADR 0005](0005-openapi-parser.md) still govern version support and offline parsing.

## Context

Operation metadata must retain inline definitions, immediate references, shared targets and recursion. Equivalent inputs can order parameter arrays differently. A source index alone would then change the visible identity. The typed model also loses some explicit zero values and represents numeric bounds as floating point.

## Decision

Return one [SchemaGraph](../../backend/internal/core/specification/schema.go) in Document.Schemas. Include all named component schemas, even unused ones, and schemas reached through effective parameters, media types and response headers in the operation inventory. Other unused component kinds and callbacks are outside these roots.

Use the checked source tree for field presence, exact numeric spellings and document-local JSON Pointer locations. The offline loader resolves and validates typed references first. The [builder](../../backend/internal/core/specification/schema_graph.go) walks standard-library JSON Pointer tokens to find original data behind those resolved objects, including chains. Array indexes require canonical decimal spelling so that a second spelling cannot duplicate a node. Object keys retain their literal spelling. It never opens a URI. Use the final pointer internally to recognize repeated definitions. Keep the immediate declared Ref on each link. Separate inline locations retain separate IDs even if their contents match.

Assign positive integer IDs on first encounter in a fixed depth-first walk. Reserve a node before following children. A link to a reserved or finished node reuses its ID. A chain of references with no concrete target fails. Any failure discards the whole result. The ID indexes Nodes at ID minus one. Only compare IDs within a document or across equivalent inputs processed with the same normalization rules.

1. Visit components by ascending name, then operations in [inventory order](../architecture.md#operation-inventory). Within an operation visit effective parameters, request content, then responses with content before headers.
2. Within a schema visit properties by ascending name, schema-valued additionalProperties, items, not, allOf, anyOf and oneOf. Preserve each alternative list's order.
3. Sort required names and discriminator mapping keys by byte order. Keep enum and arbitrary array order. Encode arbitrary objects with sorted keys.

## Alternatives considered

- Public source pointers simplify tracing but expose parameter positions and can amplify long strings. Retain the original source for future located diagnostics.
- Content hashes would conflate identical declarations with different origins and require special treatment for cycles.
- Repeated tree copies amplify shared subgraphs and cannot represent recursion without truncation.

## Trade-offs

Unused named components cost work and can exhaust [budgets](../security.md#schema-graph-limits). Including them enables inspection of the whole schema catalog. Generated IDs are compact and deterministic but may shift after edits. Traversal depth measures new nodes on the active construction path. It does not bound every possible walk through the returned graph.

## Consequences

Consumers must track visited IDs and impose their own work limits. Never infer generation eligibility, successful validation or safe execution from graph construction. No new module or service is needed. See the [representation matrix](../requirements.md#schema-representation).

## Revisit when

Review before persistent cross-revision identity, source diagnostics, new schema dialects or execution support. Measure representative and hostile inputs before exposing an import endpoint.
