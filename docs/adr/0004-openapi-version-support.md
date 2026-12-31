# ADR 0004 — Start with OpenAPI 3.0.x

## Status

Approved version boundary and JSON/YAML inputs. Detailed schema subset and parser selection remain proposed.

## Context

Different specification versions and schema dialects can assign different meanings to similar fields. Incorrectly accepted constraints can produce misleading verdicts.

## Decision

Accept OpenAPI 3.0.x JSON and YAML for the MVP. Check the declared version before normalization. Support internal references only. Reject unsupported versions explicitly without attempting conversion. Separate basic document validity from executable support as described in the [matrix](../requirements.md).

## Alternatives considered

Supporting 3.1 immediately expands the conformance matrix. Accepting only JSON simplifies input handling but excludes required YAML workflows. Automatic conversion may lose semantics and hide incompatibilities.

## Trade-offs

A narrow initial dialect makes fixtures and diagnostics tractable. Users with newer contracts or external document graphs must wait or supply a compatible self-contained document.

## Consequences

Keep dialect handling inside the specification boundary. Test accepted patch versions, escaped pointers, cyclic references, nullability, exclusive bounds and unsupported composition. Block remote and filesystem resolution even when a parser offers it.

## Revisit when

After MVP verification, review demand for 3.1, dialect-aware validation and migration fixtures. Any external resolution proposal needs an independent security review.
