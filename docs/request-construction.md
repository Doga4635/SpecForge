# Offline request construction

Task 017 adds [Generator.BuildRequest](../backend/internal/core/generation/request.go) to the sequential [schema value session](schema-values.md#input-and-results). It constructs data for a single operation. It never selects a test strategy, builds an executable destination or sends a request.

## Inputs and results

Use the unchanged successful parse passed to NewGenerator. Supply a zero-based operation index and its exact path template and uppercase method in RequestInput.Operation. The optional OpenAPI operationId is descriptive. Never combine IDs or analysis from different revisions. The same trust, aliasing and single-owner requirements as Generate apply.

For each included parameter provide the effective case-sensitive In and Name, its document-local Schema ID and exactly one of a present NewValue result or Generate set to true. RequestInput.Parameters can be in any order. Duplicate and unknown bindings fail. The prepared declaration supplies requiredness, style, explode and location. Omit optional bindings entirely. Missing required slots fail even if generation could produce a value. Each effective declaration retains one logical Request.Parameters position in normalized location and name order. Absent slots contain zero Value.

For example, given a prepared session g and a normalized operation op with exactly one required schema parameter p, request its deterministic witness as follows.

```go
input := generation.RequestInput{
    Operation: generation.Operation{Path: op.Path, Method: op.Method},
    Parameters: []generation.ParameterInput{{
        In: p.In, Name: p.Name,
        ValueInput: generation.ValueInput{Schema: p.Schema.ID, Generate: true},
    }},
}
result := g.BuildRequest(ctx, index, input)
```

Check result.Status first. Only Generated carries a Request, Path, ordered Query and Headers, and an Origin per included site. Slices are newly owned by the result. Strings and Values are immutable. Ordinary copies of the result still share slice storage. Logical JSON numbers retain their spellings. String parameters decode once to text. Numeric and string values that serialize alike remain distinct in logical slots.

## Serialization matrix

The [Phase 3 policy](schema-capabilities.md#operation-eligibility) gates both supplied and generated values before serialization. Scalar means boolean, integer, number or string. Explode does not change scalar output.

| Location | Style and explode | Supported representation | Rejections |
| --- | --- | --- | --- |
| Path | simple, false by default or true | Required nonempty scalar, repeated template tokens reuse the same value | label, matrix, separators, ambiguous segments |
| Query | form, true by default or false | One ordered encoded name/value pair per present scalar with allowReserved false | allowReserved true, deepObject, pipeDelimited, spaceDelimited |
| Header | simple, false by default or true | One permitted literal ASCII field per present scalar | Invalid names, collisions, protected or unlisted fields, controls and edge spaces |
| Cookie | No supported combination, including form with either explode setting | Optional omission only | Every supplied or requested cookie, including malformed names and delimiter payloads |
| Any parameter | Schema only | Optional omissions leave missing slots | Content, arrays, objects and explicit null have no supported encoding |
| Body | Bare application/json, ASCII case insensitive | One checked JSON Value of a supported shape | Other media, absent schema and unsupported schema capabilities |

Phase 3 rejects structured query serialization. No supported input requires repeated query keys. The ordered slice can preserve repeats without overwriting them. Duplicate bindings remain errors. An empty query string value produces a pair with an empty value. It differs from an omitted pair. The normalized model does not expose allowEmptyValue. No key-only syntax is inferred.

## Encoding and safety

[Serialization](../backend/internal/core/generation/serialize.go) preserves literal path syntax, including safe percent escapes. It rejects leading double slash, query or fragment syntax, malformed escapes, invalid decoded UTF-8, controls, escaped dots, escaped percent signs and escaped separators in literals. Use URI syntax for template literals. Substitution rejects raw slash, backslash and empty values. Each resulting segment is checked for . and .. after joining all of its pieces. No cleaning or slash collapsing occurs.

Path substitutions and query names and values encode UTF-8 bytes outside ASCII letters, digits and -._~ as uppercase percent triplets. Spaces become %20 and literal plus becomes %2B. A supplied %2F is three logical characters and becomes %252F. A supplied slash in a query becomes %2F. Never encode the result again. Control characters fail. Future execution must prevent extra decoding, scope escapes and authority changes at the actual target.

Header names must be ASCII tokens. Reject case-insensitive collisions across all effective declarations, even omitted headers. The local preview allowlist is X-Trace, X-Trace-ID, X-Request-ID, X-Correlation-ID and X-Client-Version, compared without ASCII case. This intentionally narrows Phase 3's simple scalar classification per the [security model](security.md#default-remote-execution-policy). Values may be empty or printable ASCII with no leading or trailing space. No percent encoding applies. Host, Accept, Content-Type, Authorization, cookies, forwarding, framing, proxy, method overrides and other names outside the list cannot be emitted. Header names do not establish that their contents are safe to log.

A required simple scalar X-Tenant-ID can pass Phase 3 analysis and still prevent construction. Omitting it fails requiredness. Including an otherwise valid value returns Unsupported with UnsupportedSerialization and reason `header_not_allowed`. Optional unlisted headers can be omitted. The five names limit offline previews to a small set of correlation and version fields. Even these may carry sensitive data or affect routing in a specific deployment. Execution needs its own policy.

## JSON bodies

A nil Body requires empty MediaType and an optional or absent declaration. To include a body, bind the selected schema ID and a Value or Generate. An empty selector chooses the unique bare JSON declaration in normalized order. A nonempty selector must match the declared spelling exactly. Unsupported selections fail. Preserve the selected spelling in Request.MediaType. Never infer a Content-Type header. Null requires a nullable schema and any applicable enum membership. Empty strings, arrays and objects remain present. Supplied values pass the same request-direction evaluator and container depth checks. A generated nullable scalar can be valid JSON yet lack a parameter encoding. The builder reports the gap without choosing another witness.

## Limits and diagnostics

Config defaults and maxima are unchanged. Prepare limits the inventory and graph. At most 20,000 input bindings are examined. The work counter charges before slot allocation, per binding, name, declaration, media, schema visit, segment, component and origin, with size-based additions per full 256 bytes on text passes. Repeated path substitutions consume work and bytes separately. The [schema limits](schema-values.md#limits-and-interruption) cover arrays, objects, arithmetic and individual JSON values. Explicit values undergo depth checks including unconstrained extra data.

Two session counters each use TotalBytes. The original logical JSON counter counts every present parameter and body once per returned request, including supplied values. Internal witness selection does not separately publish or charge a candidate. A prior standalone Generate call remains a separate output. The serialized counter covers method bytes, the expanded path, query names and values plus two delimiter bytes per pair, header names and values plus four framing bytes per field, and body and media bytes. It bounds expansion independently of logical JSON without redefining its allowance. These are component costs, excluding the original template, metadata, slice overhead, temporary storage and any future transport framing. They are neither peak memory nor a complete wire size estimate.

Check expanded widths before writing. Commit counts for output and origin text only after final cancellation observation. Failed calls retain consumed work and any diagnostic charge. Cancellation is cooperative between bounded operations and within long encoding writes. A cancellation arriving after the last observation can race with success. No partial request escapes. Session copies share counters. Suite-wide accounting remains deferred.

The first terminal issue determines the result subject to [diagnostic capacity and cancellation](schema-values.md#input-and-results). Header declarations are checked in normalized order, incoming binding errors in supplied order, then values in declaration order, path substitution and body selection. Diagnostic.Operation and one-based Site and Finding resolve against the same prepared revision. Definition is a normalized schema ID where available. A missing required body with one possible site retains that site. Ambiguous omissions, unknown bindings and literal path failures can have operation scope only. Use Site.Context for an effective location. Original source coordinates are unavailable.

MissingInput, InconsistentInput, InvalidValue, UnsafeEncoding and ConflictingInput distinguish caller and representation errors. UnsupportedSerialization and UnsupportedCapability distinguish encoding restrictions from schema restrictions. InternalInvariant indicates inconsistent prepared state. Existing limit and strategy codes cover resource and witness failures. Interrupted returns the cancelled reason without a message. Work or message exhaustion can suppress the diagnostic. Never log raw values, operation paths or serialized components.

A generated empty path string, separator, unsafe dot segment, unrepresentable header value or null parameter yields Inconclusive with StrategyLimitation and reason `unencodable_witness` when that is the first failure. This says nothing about other values in the schema. An explicitly supplied unsafe value still yields UnsafeEncoding. Explicit null parameters yield UnsupportedSerialization on otherwise supported sites.

Future strategies can choose which optional bindings to include and provide explicit replacements while reusing the same serializer. Deliberate schema violations and required omissions still fail this strict entry point. A future negative strategy would need to specify an intentional omission or a targeted schema violation at requiredness or evaluation time while retaining site identity, capability checks, encoding safety and shared publication limits. No mutation policy, test case classification, response planning, authentication, destination authorization or execution is implemented.
