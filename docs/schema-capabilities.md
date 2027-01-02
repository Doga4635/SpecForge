# Schema capability policy

Task 011 evaluates compatibility with the [planned MVP](requirements.md#proposed-initial-support-matrix) for OpenAPI 3.0.x. Parsing checks document structure. Normalization preserves declarations and relationships. The separate [classifier](../backend/internal/core/specification/capability.go) evaluates that graph for two future consumers. No level proves a valid instance exists, a request can be sent or a response passes.

## Levels and findings

- **Supported (S)** means the feature fits the proposed subset for that target.
- **Limited (L)** means a known condition, budget, precision decision or context check remains.
- **Unknown (?)** means the available declaration or policy cannot establish the feature's meaning or applicability.
- **Unsupported (X)** means the feature is explicitly outside this target's current subset.

Read `result.Schemas[id-1]` for a document-local schema. Its Findings describe local features in [policy order](../backend/internal/core/specification/capability_policy.go). Each supplies a stable Feature and Reason, a constant explanation and separate Generation and Validation levels. Use the ID and feature as the diagnostic location. There are no original source coordinates. Do not use explanations as identifiers.

## Matrix

G means planned request generation and V means planned response validation. Rows describe local contributions before aggregation. Absent keywords contribute nothing unless explicitly covered. False flags have no active effect except the boolean additional properties rule.

| Feature or condition | G | V | Reason code and policy |
| --- | --- | --- | --- |
| string, integer, number, boolean, object, array | S | S | `known_type` identifies the type family only. Values and combinations remain unchecked. |
| Missing or unrecognized type | ? | ? | `unclear_type` avoids inferring a type from other keywords. |
| Constraint lacks its matching local type | ? | ? | `scalar_mismatch` or `container_mismatch` flags uncertain applicability. |
| Nullable with a local type | L | L | `conditional_null` requires compatible constraints, including enum membership. Without a local type the flag has no effect and `unclear_type` still applies. |
| Nonempty enum | L | L | `enum_selection` needs compatible members and exact equality. No values are inspected. |
| Empty enum if represented | ? | ? | `empty_enum` provides no member to assess. |
| Default or example, including explicit null | L | S | `default_hint` or `example_hint` requires checking before use. An annotation alone imposes no response assertion. |
| Read-only | L | S | `omit_request` flags a request-side property omission decision. |
| Write-only | S | L | `omit_response` flags a response-side property omission decision. |
| Integer minimum or maximum in signed 64-bit integer spelling, including zero | S | S | `integer_bound` fits the bounded integer policy. Neighbor arithmetic and range consistency remain unchecked. |
| Other bounds, including number, large integers, fractions and exponents | L | L | `exact_arithmetic` needs precision and step rules. No float conversion. |
| Active exclusive minimum or maximum | S | S | `exclusive_bound` excludes the endpoint. The bound's own classification still applies. |
| Active exclusivity without its endpoint | ? | ? | `missing_bound` lacks a comparison value. |
| multipleOf | X | X | `multiple_outside_scope` defers exact divisibility. |
| Minimum or maximum length | L | S | `unicode_length` needs bounded generation and Unicode code point counting. |
| Pattern | X | X | `pattern_outside_scope` defers dialect and execution safety. |
| String date, date-time, uuid | L | L | `known_format` needs compatible fixed samples and explicit assertion rules. |
| Other formats, including numeric hints | ? | ? | `unknown_format` has no selected semantics. |
| Named required and optional properties, nested objects | S | S | `named_properties` and `required_names` allow baseline presence and omission. Every child contributes. |
| Required name without a named property | ? | S | `undeclared_required` leaves generation ambiguous. Presence can be checked. |
| Minimum or maximum properties | L | S | `property_count` needs sufficient names and a generation budget. |
| Boolean additionalProperties | S | S | `boolean_map` permits or forbids extra names. Omission adds no constraint. |
| Schema-valued additionalProperties | X | X | `schema_map` defers typed maps. The child remains visible. |
| Single item schema, nested or referenced | S | S | `item_schema` allows homogeneous arrays subject to child results. |
| Array missing items if represented | ? | ? | `missing_items` leaves the element contract unspecified. |
| Minimum or maximum items | L | S | `item_count` needs bounded generation. |
| Unique items | X | X | `uniqueness_outside_scope` defers deep equality. |
| allOf, anyOf, oneOf, not, discriminator | X | X | `composition_outside_scope` defers merging, branch selection, negation and dispatch. Each keyword gets its own finding. |
| Multiple incoming links, including roots | S | S | `shared_target` permits reuse. Single internal links simply inherit their destination. |
| Cycle member | X | L | `recursive_target` requires a proven generation stopping rule and bounded validation. Optional edges receive no exemption. |

Under the [OpenAPI 3.0.4 Schema Object rules](https://spec.openapis.org/oas/v3.0.4.html#schema-object), readOnly and writeOnly apply to properties. A required read-only property is required only in responses and should be omitted from requests. A required write-only property is required only in requests and should be omitted from responses. Omission is a recommendation. The classifier flags declarations conservatively even on shared nodes used outside properties. It checks whether required names are declared without projecting required lists by direction. Restrictions on optional or potentially omitted children still propagate to both targets.

The integer policy deliberately distinguishes `1` from `1.0` and `1e0` on integer bounds despite mathematical equality. See [normalization limitations](architecture.md#normalized-schemas) for upstream rounding and rejected inputs. No satisfiability, exact decimal comparison, pattern matching, enum selection or instance checking occurs. Unrepresented keywords, ignored reference siblings, extensions and distinctions lost in normalization cannot produce findings. Task 013 rejects empty or null composition and required lists, non-string required entries and null structural relationships on normalized nodes before they can disappear from the graph. An explicit empty enum retains a non-nil slice. Task 014 extends [source checks](import-diagnostics.md) to unused supported components without changing graph roots or capability findings. External references remain prohibited at import.

## Aggregation and use

For each target take the strongest restriction over all local and reachable findings, in descending precedence X, ?, L, S. Retain all local findings even when another dominates. Follow all represented schema links conservatively, including optional, directional and composition branches. Discriminator strings are inert. To trace a restriction inspect child results by ID with a visited set.

Tarjan's algorithm groups mutually reachable nodes. Only a multi-node group or a self-edge is recursive. Each group combines local findings with already completed outgoing groups. All members receive the same Overall pair. Output follows node ID order independently of traversal order.

For V nodes and E schema links, Tarjan traversal takes O(V + E) time. Aggregation revisits each outgoing link and local finding once. Indexing and policy checks also scan the charged metadata records and name bytes, with expected constant-time map operations apart from string hashing and comparison. Operation association work includes scanning declarations, formatting normalized locations and assigning a level per use. The classifier performs no sorting. Parsing and normalization costs, including sorting, precede this analysis.

[SchemaUse](../backend/internal/core/specification/capability_operation.go) lists zero-based Operation indexes in document order. Location uses zero-based normalized slice positions, for example `/parameters/0`, `/requestBody/content/1` or `/responses/2/headers/0/content/0`. Read the corresponding operation for parameter location, status key, header and media type. Direct schemas and content of path, query, header and cookie parameters and request bodies use Generation. Response content and headers use Validation. A declared media type without a schema gets ID 0 and Unknown. Bodyless responses contribute no body use.

A future generator or validator should inspect the relevant target and explicitly handle every restriction before claiming coverage. Classify alone does not assess serialization, media support, response matching, authentication, target authorization, mutation consent or operation executability. See [analysis limits](security.md#schema-capability-analysis).

## Operation eligibility

Task 012 adds `specification.Analyze(ctx, doc)`. It returns the complete Task 011 Capabilities and one OperationAnalysis per normalized operation. Check the error before reading either. Generation and Validation use the four policy levels independently. NotApplicable (zero) means there are no declarations to assess within that direction's scope. Generation covers request parameters and body inputs. A GET without inputs may still admit a future baseline test. Validation and the ordered Responses levels cover body schemas and header checks. A 204 response with neither still permits future status and body absence checks. Consumers must not use NotApplicable as a reason to skip the entire operation.

| Dimension | Assessment |
| --- | --- |
| Site | Level preserves the target's schema aggregate. Eligibility takes the strongest restriction from Level and the operation rules below. A missing schema is Unknown (`missing_schema`). |
| Parameters | Simple path and header scalars and form query scalars without reserved expansion are candidates. Cookie, other styles and reserved expansion are Unsupported (`parameter_encoding`). Object and array serialization is Unsupported (`structured_parameter`). Content-based parameters and headers are Unsupported (`content_encoding`). |
| Request and response body media | Only bare application/json, ignoring ASCII case, is a candidate. Other media, ranges, suffixes and parameterized variants are Unsupported (`media_outside_scope`). No content negotiation occurs. |
| Alternatives and independent checks | Ignore NotApplicable. Identical levels stay unchanged. A mix containing Supported or Limited yields Limited. Mixing only Unknown and Unsupported yields Unknown. Limited may mean only conditional coverage. Only a Supported site establishes an in-scope alternative without further policy conditions. Inspect individual sites before selecting a strategy. |
| Request inputs | Combine a body's media as alternatives. A required parameter or body keeps its level. An optional Unknown or Unsupported input contributes Limited because omission may allow a restricted strategy. Each site retains its own restriction. Take the strongest contribution over all inputs. A declared empty body content map is Unknown before optionality. |
| Nested properties | Task 011 still includes every reachable child, even optional or directional properties. Only whole optional operation inputs receive the omission rule. No schema projection or satisfiability analysis occurs. |
| Response checks | Combine body media as alternatives. Direct header checks are at least Limited (`header_encoding`) because decoding needs separate evidence. Aggregate independent evidence for partial coverage, then apply the strongest required header restriction to that status. A supported body cannot compensate for a required unsupported header. A different documented status remains independent. A response without content or headers contributes NotApplicable. A declared JSON representation without a schema contributes Unknown. |
| Response statuses | Exact codes and default keep their assessment. A class range with applicable checks is at least Unknown (`status_range`) because selection remains undecided. Combine response levels as alternatives. No response is selected. |

Limited expresses conditional or partial coverage only. For example, in the operations fixture GET has Supported generation and Limited validation. PUT has Unsupported generation because the required body offers a recursive JSON schema and text/plain. Its response checks remain Limited. A required request restriction never changes response capability. No level establishes trusted servers, credentials, method authorization, consent, safety, implemented serialization, valid instances or actual service behavior.

### Locations and diagnostic identity

Sites follow the effective operation inventory in parameter, request body and response order. Within a response visit content, headers and then any status rule. Content follows normalized media order. Each Site carries the zero-based Operation index, normalized Location, Target, schema ID, Required flag, original Level, Eligibility and ordered Diagnostics. Required describes the enclosing parameter, request body or header. It has no meaning for response media or status rules. ID zero denotes a site without a schema, including a status-only rule.

A Diagnostic gives Feature, stable Reason code, Level, constant Explanation and the originating schema ID and Definition. A rule about the use itself has zero diagnostic ID and an empty Definition. For schema findings the canonical definition fragment addresses the normalized graph with a zero-based node index. For example, schema ID 1 is `#/schemas/nodes/0`, even when reached through an alias. Inline definitions use the same convention. This avoids disclosing names and preserves identity when parameter order changes. These are logical normalized pointers, independent of Go serialization and original source coordinates.

For display, call `site.Context(doc)` on the same unchanged document. It returns method, path, applicable parameter location and name, status, header, media type and an effective usage fragment. For example, `/requestBody/content/0` on PUT in the operations fixture addresses `#/paths/~1items~1%7Bid%7D/put/requestBody/content/application~1json/schema`. The named view expands referenced containers and uses normalized parameter indexes. Pointer tokens escape tilde and slash before URI fragment encoding. The lookup returns ErrGraph for missing positions or inconsistent normalized locations, targets, requiredness or schema links. It cannot verify document identity or detect all same-shaped edits. Use the original Site and unchanged Document together. The [pointer limit](security.md#located-analysis-limits) applies separately to this lookup. Treat every returned identifier as untrusted.

Each operation index, site location and target defines a separate traversal. Visit the root and then children breadth first in graph order. Within a node retain Task 011 policy order, emitting only restrictions for the selected target. Append operation rules after schema restrictions. Diagnostic identity adds originating ID, Feature and Reason to the site identity. Each rule contributes once. Mark nodes when enqueued so diamonds, repeated paths and cycles yield one copy per site. No path enumeration occurs. Separate media types, parameters, headers, statuses and operations retain their own findings. Equivalent normalized inputs give equal results. Numeric spelling distinctions remain in force. See [analysis budgets](security.md#located-analysis-limits).
