# ADR 0001 — Modular monolith with a reusable engine

## Status

Approved architecture. Package names and execution scheduling remain proposals.

## Context

The dashboard and future CLI need identical contract semantics. Early work must be testable before persistence or UI exists.

## Decision

Use one Go backend with cohesive specification, generation, execution, validation and reporting packages. Application services coordinate use cases. Keep handlers, PostgreSQL, UI, application authentication and external AI dependencies outside the engine. Follow the [dependency directions](../architecture.md).

## Alternatives considered

- Separate services could isolate expensive workloads but add deployment, network and consistency concerns at each stage.
- A handler-centric application would simplify initial wiring but couple reuse and unit tests to REST and storage.

## Trade-offs

In-process calls simplify debugging and data exchange. Shared memory and failure domains demand explicit resource limits and dependency discipline.

## Consequences

Check imports and exercise the core independently. Keep transactions short and preserve run state across failures. Evaluate synchronous execution first against cancellation and recovery needs.

## Revisit when

Measured contention, independent scaling needs, deployment constraints or mandatory process isolation justify a boundary change. Obtain owner approval before changing the architecture.
