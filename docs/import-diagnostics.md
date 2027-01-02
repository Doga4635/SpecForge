# Import diagnostics

[Parser.Parse](../backend/internal/core/specification/parser.go) returns either a normalized document or a zero Document and an error. Check the error first. A zero Document has no validity marker. A future application service must stop before analysis, persistence as usable input or generation on any import error.

## Reading a failure

Use errors.Is for the existing categories. [ImportFailure](../backend/internal/core/specification/import_error.go) returns an ImportDiagnostic by value and a presence flag, even through a wrapping error. All import diagnostics are fatal. Code identifies the rule and Message contains safe text. Cancellation and deadlines remain standard context errors without a diagnostic.

After a failed parse, call `diagnostic, available := specification.ImportFailure(err)`. Only inside an authorized document view, call `pointer, located := specification.SourcePointer(err)`. Check both presence flags independently.

SourcePointer is separate because even a single key may contain a secret. Treat its result as sensitive document data. Never log, report, fetch or forward it. Render only to an authorized reader of that source with appropriate output escaping. For telemetry allowlist the code. Neither Error nor GoString nor the diagnostic copy includes the pointer. No raw third-party error enters the chain.

## Location semantics

- A present pointer is a plain RFC 6901 pointer into the submitted document. Escape tilde as `~0` and slash as `~1`. Array positions start at zero in source order. An empty string with true means the root. False means unavailable, including oversized locations. No partial pointer is returned. This address is independent of [normalized definitions and effective sites](schema-capabilities.md#locations-and-diagnostic-identity).
- Missing declarations point to their existing container. For example, a missing responses map on GET /items yields `/paths/~1items/get`. A malformed schema in a response media entry can yield `/paths/~1items/get/responses/200/content/application~1json/schema`. A broken link in property a/b~ of A yields `/components/schemas/A/properties/a~1b~0/$ref`. If A points to B and B points nowhere, the diagnostic identifies B's use. A malformed concrete component points inside its declaration.
- HasByteOffset distinguishes zero from unknown. Offsets count bytes from zero in the original UTF-8 input, including both CRLF bytes. Invalid UTF-8 points at the first invalid byte. For rejected JSON the strict decoder reports a boundary at or before the error, including a repeated key. Unexpected EOF uses input length. Extra documents use the first non-whitespace byte after the first value. For example, `[1 2]` reports 3. No character column is inferred.
- YAML Line and Column are one-based parser marks or node starts. Zero means unknown. Columns reflect parser character positions, independent of display width. A duplicate uses the later key. A parser may point to the next logical line at EOF or provide no mark, as with some reader failures. No coordinates come from re-encoded JSON or error prose.

## Failure inventory and codes

| Existing boundary | Original evidence and loss | Current result |
| --- | --- | --- |
| ErrEmpty, ErrSyntax | Empty input has no value. A boolean JSON check lost offsets. YAML loader and conversion lost marks. | empty, encoding, json_syntax, yaml_syntax or syntax when no reliable parser detail survives |
| ErrInvalid, ErrVersion | Original root, swagger and openapi are visible before typed decoding. | root or version, including root for absent openapi |
| ErrInvalid during decode, validation or normalization | Objects, lists and fields are available before null, empty and missing declarations collapse. Typed field errors can lose map names and indexes. | invalid_field, missing_field, missing_response, missing_representation, duplicate_header, duplicate_required, path_template or reference_siblings. Contradictory flags use read-only-write-only-mutually-exclusive. |
| Library validation | Some errors carry a fixed rule and section, component, path or operation context. | Pinned library codes such as duplicate-parameter, otherwise structure. Use the closest verified container available. Unstructured decode and validation failures can lack a location. |
| ErrReference, ErrExternal | A reference string alone loses the use site. Literal keys and checked local targets remain available in preflight. | reference_syntax, reference_target, reference_type, reference_cycle or external_reference. Opaque loader failures can fall back to reference without a pointer. |
| ErrLimit, context, recovery | Processing outcomes can have no responsible declaration. | limit, unchanged context error, or internal matching ErrInvalid for a recovered panic. No panic details. |

## Scope and cost

The existing sorted source walk checks root metadata, paths, operations, parameters, request bodies, responses, headers, media and represented schema fields, including nested relationships, required entries, discriminator metadata and numeric types. Explicit null examples and defaults remain data. The same checks cover components.schemas, parameters, headers, requestBodies and responses regardless of use. This closes the unused response allOf gap without adding graph nodes. The [graph roots](adr/0006-schema-reference-graph.md) and analysis policies are unchanged.

Literal reference restrictions and discriminator destination checks apply throughout. Recognized references also get local target, kind and alias checks. Concrete recursive relationships terminate the alias lookup. Extension targets and explicitly selected reference siblings used as declarations are queued once per pointer and role. The deny-all reader remains independent. Callback expressions lead to source checks on their Path Items. Arbitrary examples, unselected reference siblings, encoding details and other unmodeled features have no general structural coverage. Library validation still applies. Discriminator mappings remain inert. This is a structural subset, with no full dialect or payload validation claim.

One failure is returned. Version gates precede the source walk. Security checks and source ceilings retain priority over a saved structural finding. Container checks precede children, map keys use ascending byte order and lists retain source order. Later stages run only on success. Repeated identical inputs are tested with the pinned toolchain. Reordering, different encodings, parser upgrades and cancellation timing can affect which problem surfaces first.

The [input and graph limits](security.md#offline-specification-parser) remain in force. Only rejected JSON needs another strict scan. The token stack follows source depth. The selected pointer shares the 8,192-byte ceiling including escapes with usage lookup. The finite code and message vocabulary fits 128 and 256 bytes respectively, with fixed engine messages and pinned library rule literals. Dependency upgrades require review of those literals and the resulting diagnostic behavior. At most 8,576 bytes of string content enter the diagnostic and pointer together. There is one private wrapper around a safe error. Context is checked per source value and reference hop.

Preflight separately limits reference work to 20,000 hops and 4 MiB of reference spellings combined, 8,192 decoded pointer bytes per lookup and 32 hops per non-path chain. Path Item preparation retains its literal reference bound of 256 and subsequent normalization checks. Redirected subtrees share a second allowance of 20,000 values and 256 reference visits with the same source depth limit. These independent checks can reject excessive chains even outside graph roots. No existing ceiling was raised. Temporary allocations, sorting, third-party calls, caller wrapping and repeated rendering have separate costs. No hard isolation or prompt interruption of synchronous library work is guaranteed.
