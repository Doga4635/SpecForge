# Security model

These controls are design requirements. The native API defaults to loopback binding and enforces finite timeouts. Offline specification analysis and generation input checks exist. Target execution remains planned. No security audit has been performed. Treat uploaded documents, generated values, browser inputs, DNS answers and target responses as untrusted.

## CI trust boundary

Use the [read-only verification workflow](../.github/workflows/ci.yml) for untrusted PR code on isolated hosted runners. Do not supply deployment keys or repository secrets. Mask the random PostgreSQL password before exporting it for the job. Keep unfiltered Docker inspection, resolved configuration, raw scan inputs and environment files out of artifacts. The seven-day reports contain filtered findings and image identity. Protect workflow changes through review. No CI result authorizes outbound test execution or substitutes for the future SSRF controls.

The [gate and exception policy](security-exceptions.md) applies to Go, npm and container checks. Review [PostgreSQL and shared base findings](postgres-findings.md) before accepting Phase 2. Scanner disagreement requires investigation. No image, component or unfixed advisory is exempt.

## Local container boundary

- The API accepts only loopback addresses by default. The literal IPv4 wildcard requires both HTTP_HOST=0.0.0.0 and HTTP_ALLOW_NON_LOOPBACK=true. Do not use that pair in a native shell. APP_ENV changes no permissions. Other non-loopback literals, DNS names except localhost, IPv6 zones and invalid boolean strings are rejected.
- Compose explicitly authorizes wildcard listeners inside the application containers. The bridge allows peer access. Fixed host_ip entries publish only to 127.0.0.1. PostgreSQL has no published port. The project network allows outbound traffic by default. Listener consent never authorizes a test target or provides SSRF protection.
- Run the API and Next.js as non-root with all capabilities dropped, no-new-privileges and read-only root filesystems. Only Next receives limited temporary writable mounts at /tmp and /app/.next/cache. No container receives a socket, host source tree, host networking or privileged mode. Preserve the official database entrypoint and its storage permissions. It needs to initialize writable storage and drop privileges itself.
- CPU, memory and process ceilings are deferred until representative local workloads can be measured. The tmpfs sizes limit those mounts only. This setup does not isolate mutually hostile workloads or provide production hardening.
- Only PostgreSQL receives the local initialization password. Environment values can be read by Docker administrators. Treat .env, Compose interpolation output and full container inspection as sensitive. Use quiet validation. This is not production secret management.
- Build contexts are scoped to individual services. Keep secrets outside source and public assets, review changes to both ignore files and rescan images when updating pinned indexes. A passing npm audit does not cover base image packages.

## Assets and boundaries

Protect the operator's network, test services, credentials, project data and service availability. A malicious author can embed URLs, recursive graphs or sensitive samples. A target can redirect requests, return oversized data or reflect secrets. A caller can attempt to reuse another project's IDs or approvals.

- Browser to API crosses a permission boundary. Validate type, size, origin and project access server-side. Protect cookie-authenticated writes against CSRF if cookies are adopted.
- Parser to engine crosses a data boundary. No document field may grant network, filesystem or execution privileges.
- Executor to network crosses an egress boundary. Enforce policy at dispatch and connection time. See the [OWASP SSRF guidance](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html).
- Storage, logs and reports outlive requests. Restrict access and minimize retained evidence.

## Import and resource controls

Apply a byte limit before buffering uploads, including chunked data. Reject compressed uploads unless expanded size is bounded. Accept a single JSON-compatible document. Reject duplicate keys, unsafe YAML tags, alias expansion, excessive nesting and ambiguous input. Bound parser work before constructing large trees. Do not deserialize arbitrary objects.

Disable external references by default and keep them disabled throughout the MVP, including files, relative documents and remote URLs. Resolve fragment pointers only within the submitted document. Limit nodes, reference traversals, recursion depth, validation time and generated cases. Track active paths to detect cycles. Stop safely with a located diagnostic. Ignore server URLs, examples, callbacks and links as authority.

## Default remote execution policy

1. Start with no approved destinations. Require verified permission to test a configured non-production environment. Bind approval to project, version, case selection, target origin, path scope, methods and run lifetime. Reject missing, expired or changed grants. Never run on upload or preview.
2. Require separate explicit user authorization for state-changing or destructive operations in an approved disposable environment. Show methods, paths and request counts. Deny unknown methods and method overrides. Even read operations require approval. Exclude production from the default policy.
3. Propose HTTPS only for remote runs with certificate and hostname verification. Parse and canonicalize once. Match exact scheme, normalized hostname, port and permitted path segments against a trusted allowlist. Reject userinfo, fragments, ambiguous encodings, scope escapes, absolute operation URLs and authority overrides. Encode parameters by location.
4. Resolve all IPv4 and IPv6 answers using a controlled resolver. Normalize IPv4-mapped addresses. Reject the whole answer set on mixed safety, resolution failure or any non-public destination, including loopback, private, link-local, unspecified, multicast, reserved, shared and metadata addresses. Deny provider metadata names and endpoints explicitly.
5. Prevent DNS rebinding by connecting directly to a checked IP while retaining the approved host for TLS and HTTP. Never resolve the name again inside the dialer. Revalidate each new connection and isolate connection pools by policy and origin. Disable ambient proxies and uncontrolled retries. Apply independent egress firewall restrictions where available.
6. Disable redirect following. Validate the original 3xx response as received. Future redirect support requires per-hop approval, fresh address checks, a hop limit and credential stripping before any new request.
7. Disallow generated Host, authorization, cookie, proxy, forwarding, framing and hop-by-hop overrides. Reject header injection. Use a narrow header allowlist and reject CR/LF. Do not inherit browser cookies or machine credentials.

## Explicit local exception

Use a separate opt-in development or integration configuration on an isolated network. Bind only named fixture services to exact schemes, ports, paths and expected IPs or narrowly scoped fixture addresses. Permit HTTP or loopback only for those entries. Check resolved addresses against that mapping and pin connections. Never allow a whole private network, host gateway or metadata access. Keep all approval, mutation, redirect and budget controls. Fail closed when the profile is absent or conflicting. Uploaded data and browser requests cannot activate this profile. Remote deployments must reject it.

## Execution budgets and failure behavior

Require finite trusted ceilings for upload bytes, decoded request and response bytes, header size, compressed and expanded response size, DNS resolution, connection, TLS handshake, response headers, whole request and whole run duration. Limit cases, total outbound attempts, request rate and concurrent work per run and globally. Include redirects and retries in any future attempt budget. Cap generated material before allocation. Propagate cancellation, close streams and stop scheduling when exhausted. Classify truncation as incomplete evidence, never a passing schema check. Numeric defaults require fixture measurements and owner review.

## Secrets, privacy and isolation

- Never commit credentials, tokens, API keys or real environment files. Use synthetic fixtures and secret-free example files. Inject approved secrets at runtime from restricted configuration or a secret store. Grant minimal scope, rotate exposed values and bind credentials to the exact approved target.
- Assume specifications, URLs, examples and payloads contain secrets. Reject embedded credentials where detectable. Do not persist runtime credentials. Restrict and encrypt retained sensitive snapshots, backups and database connections. Decide retention and deletion before storing real data.
- Allowlist log fields such as run ID, stage, duration, counts and error code. Exclude raw bodies, cookies, authorization headers, query values and secrets from logs, traces, reports and errors. Redact nested values before formatting. Escape control characters and render untrusted text inertly in the dashboard.
- Scope every read and write to an authorized project, including indirect case and run lookups. Before multi-user deployment require authenticated identities, server-side membership checks, isolated caches and negative access tests. Opaque IDs alone confer no authority.
- No specifications, credentials or response payloads may go to external AI services during the MVP.

## Residual risks and verification

An approved service may itself proxy requests or mutate state on GET. Authorization cannot guarantee safe behavior. Use disposable data, restricted egress and least privilege. Parser dependencies and incomplete redaction remain risks. A shared process magnifies resource exhaustion.

Before enabling execution, exercise the [security test suite](testing-strategy.md) with controlled resolvers, fake dialers and disposable services. Record rejected connections, budget cutoffs and sanitized outputs. Repeat after policy, parser or HTTP client changes. Require a separate deployment review for multi-user or production use.

## Offline specification parser

[Task 008](adr/0005-openapi-parser.md) accepts uncompressed UTF-8 bytes. Proposed development ceilings are 1 MiB before decoding (Parser.MaxBytes may lower it), depth 64 counting the root as one, 20,000 values including containers and 256 literal $ref fields. These are conservative initial caps for small fixtures, without a measured capacity claim. Future upload handlers must also limit bytes before buffering.

- A leading object or array delimiter selects strict JSON. Use block-style YAML at the root or a YAML document marker for flow syntax. Reject duplicate names, extra documents, YAML anchors, aliases, merges, complex keys and explicit tags. Integer YAML keys become strings for response codes. Quote numeric metadata.
- Check every literal $ref including inside extensions and example data. This deliberately rejects some literal data. Require a fragment beginning with `#/`. The library resolves recognized references. It does not validate arbitrary strings as references. A second deny-all URI reader blocks both files and networks. Server URLs are inert.
- Input bytes are checked before decoding. YAML depth is checked during loading. JSON trees and YAML nodes may allocate before traversal limits apply. Counts limit source values and references, without bounding expanded graph cost, validation time or peak memory. Recursive schema properties can be valid. Do not expand them during metadata extraction.
- Check context before work, during traversal and between stages. Synchronous library calls can outlast deadlines. No worker goroutine is left behind. Recoverable panics become generic invalid-document errors. Fatal runtime failures and memory exhaustion require stronger isolation before hostile multi-user workloads.
- During schema normalization reject null structural links, empty composition or required lists, non-string required entries, null titles or descriptions and malformed discriminator fields that typed decoding could erase. Explicit null defaults and examples remain inert values. See the [hardening evidence](phase-3-review.md#task-013-hardening).
- Return fixed messages and codes. [Import pointers](import-diagnostics.md) are restricted to authorized source inspection. Exclude them from logs and reports. Extracted metadata can still contain secrets. Keep it out of logs, telemetry and external processing.

### Operation normalization limits

Task 009 keeps the literal $ref policy. A field in a vendor extension or example may contain ordinary data, but an internal pointer can also target such a subtree. Skipping those subtrees by key alone could miss active references. Before narrowing the policy, classify reference positions by dialect and resolved target type, retain the independent deny-all reader and add tests for both inert data and redirected references.

A separate per-parse budget caps normalized output at 20,000 records and 4 MiB of string bytes. Count the document, each path, operation, tag, effective parameter, request body, response, header, media type and present schema, including repeated uses of shared definitions. Exceeding either budget returns ErrLimit and no partial document. These development ceilings bound logical output, excluding Go allocation overhead, intermediate sorting, reference resolution and validation. Context checks occur on Path Item hops and each output charge. They cannot interrupt synchronous third-party work. The metadata remains untrusted.

### Schema graph limits

Task 010 preserves the input ceilings and shares the operation budget of 20,000 charges and 4 MiB of strings across operations, graph nodes, links, names, annotations and source lookups. Lookups charge each pointer, including repeated alias hops. The following additional development limits apply to one parse.

| Limit | Purpose |
| --- | --- |
| 1,024 unique nodes | Bound retained definitions, including unused component schemas |
| 2,048 links | Count every schema use, including roots, properties, composition children, repeated and recursive targets |
| 32 active new nodes and 32 alias hops per lookup | Bound construction stack and source-chain work independently |
| 8,192 bytes per source lookup pointer | Limit temporary pointer parsing and indexing |
| 128 KiB combined encoded defaults, examples and enum entries | Bound retained arbitrary JSON, including nested arrays and objects |

The seven-node schema fixture and nine-node operation fixture fit well below these ceilings. The limits allow larger catalogs while separately constraining reuse. For example, 20 operations sharing 110 schema-bearing headers produce 2,200 links from just 110 targets. An exceeded ceiling returns ErrLimit and no partial document. Preflight, loading, validation, temporary pointer assembly and JSON encoding can allocate before accounting. Context checks between lookups, nodes, values and links cannot interrupt synchronous library work. These are logical limits, without a production CPU or memory guarantee.

YAML numeric scalars must use JSON number syntax to avoid lossy conversion. Quote numeric-looking strings. Preflight rejects external-looking discriminator mapping destinations containing path or URI delimiters unless they start with `#/`. This excludes otherwise valid mappings to other documents, including relative references such as `./pets.yaml#/components/schemas/Cat` and absolute URLs. Local fragments must have valid percent escapes and JSON Pointer syntax after decoding. They are kept verbatim without checking the target or following it. A bare token like `pets.yaml` is indistinguishable from a component name and stays inert. Never open a mapping as a resource. The conservative scan can reject literal data in examples or extensions. The independent deny-all URI reader remains in place. Treat the entire graph, including arbitrary values and mapping strings, as potentially sensitive.

### Schema capability analysis

[Classification](schema-capabilities.md) accepts normalized documents only. It performs no I/O, reference resolution, pattern compilation or value execution. It checks one-based IDs, link ranges, internal reference prefixes and mutually exclusive map representations. It does not revalidate the source. Findings and operation locations contain policy constants and normalized indexes only.

Each call allows 1,024 nodes, 2,048 links including roots, 20,000 records across required names, operations, parameters, responses, headers and media entries, and 4 MiB of required and property names. Each operation use consumes a parameter, header or media record. The 8,192 local finding limit allows eight findings per node on average at maximum size, independently bounding diagnostic output. A dense but parseable graph can exceed it. A regression fixture with 1,024 schemas and eight findings each succeeds. Adding one pattern causes classification to return ErrLimit and an empty result after successful parsing. The classifier constructs at most one additional node’s fixed set of local findings before detecting excess. Depth-first analysis can visit up to 1,024 distinct nodes on its stack. It never unfolds cycles. Cancellation is cooperative between records, links and nodes. Errors discard the result. These logical bounds do not guarantee process memory or CPU ceilings.

### Located analysis limits

Analyze inherits every classifier budget. Separate counters reuse the existing 20,000 record and 8,192 finding ceilings for expansion. Count each site root and each examined child link, including repeated and recursive links, against 20,000 traversal steps across the document. Count all emitted schema and operation diagnostics against 8,192. Each graph walk queues at most 1,024 unique nodes and has no recursive calls. Operation and media scans are bounded by the prior inventory checks. No extra caller-controlled limits are accepted.

Cancellation is checked during classification, operation and site processing, node visits and link examination. An exceeded counter returns ErrLimit. Failures return an empty Analysis. A document may classify successfully and exceed the separate expansion limits. These logical budgets provide no exact memory or CPU guarantee.

Only indexes, fixed messages and policy codes enter located diagnostics. Context is a separate, on-demand lookup. It enforces the existing 8,192-byte limit on the effective JSON Pointer including token escapes before URI encoding. The encoded representation can expand to three times that size plus the fragment marker. A long name with no schema may have bypassed source lookup at parse time. An oversized display pointer returns ErrLimit and an empty UsageContext even if analysis succeeded. Callers should bound batches of lookups and rendered output. Context reads identifiers from the caller's document. Its escaped fragments can still contain sensitive strings. Redact before logging, escape for the rendering context and never fetch a fragment or treat it as a trusted destination. Analysis performs no file or network I/O and executes no schema content.

## Offline generation foundation

[Task 015](adr/0007-generation-domain.md#limits-and-cancellation) adds finite configuration, strict logical values and local counters. Keep documents immutable and check parse errors before preparation. Treat cases, policy IDs, pointers and operation identifiers as sensitive. Allowlist validated diagnostic codes only. No authorization, target lookup, credentials or outbound I/O occurs. The [schema generator](schema-values.md#limits-and-interruption) checks graph restrictions, numeric expansion, nesting, bytes and work before publication. Keep the same counters for repeated calls. The application import gate and execution policy remain open.

## Offline request construction

[BuildRequest](request-construction.md) rejects ambiguous traversal, unsafe field names and values, and case-insensitive header collisions. It permits only a small set of metadata headers. Cookies and execution-controlled headers are unavailable. Treat the result, including serialized text and identifiers, as sensitive. Only fixed codes and messages are suitable for logging. No URL resolution or outbound authorization occurs. A later execution adapter must enforce the [remote execution policy](#default-remote-execution-policy) at the actual destination and prevent reinterpretation of encoded components.
