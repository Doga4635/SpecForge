package generation

import (
	"context"
	"errors"
	"strings"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

// ValueInput binds one document-local schema to either an explicit Value
// or a request for its deterministic witness. Exactly one must be set.
type ValueInput struct {
	Schema   spec.SchemaID
	Value    Value
	Generate bool
}

type ParameterInput struct {
	In, Name string
	ValueInput
}

// RequestInput borrows unordered bindings for this call. Omit an optional
// parameter by leaving it out. A nil Body requires an empty MediaType.
type RequestInput struct {
	Operation  Operation
	Parameters []ParameterInput
	Body       *ValueInput
	MediaType  string
}

// Field holds one encoded query pair or one literal header field.
type Field struct{ Name, Value string }

// RequestResult contains logical values and separate serialized components.
// Only Generated carries a request. It conveys no execution authority.
type RequestResult struct {
	Status         CandidateStatus
	Request        Request
	Path           string
	Query, Headers []Field
	Origins        []Origin
	Diagnostic     Diagnostic
	Definition     spec.SchemaID
	Reason         spec.Reason
}

const (
	missingInput    problem = problem(MissingInput)
	invalidValue    problem = problem(InvalidValue)
	unsafeEncoding  problem = problem(UnsafeEncoding)
	conflict        problem = problem(ConflictingInput)
	unsupportedWire problem = problem(UnsupportedSerialization)
	invariant       problem = problem(InternalInvariant)
	serializedLimit problem = "serialized_limit"
	headerDenied    problem = "header_not_allowed"
	witnessGap      problem = "unencodable_witness"
)

type requestBuilder struct {
	run
	op                            spec.Operation
	sites                         []spec.Site
	scope                         Diagnostic
	result                        RequestResult
	logical, encoded, originBytes int
}

// BuildRequest uses the same sequential session and zero-based operation
// index as Generate. All normalized parameter positions survive omission.
func (g *Generator) BuildRequest(ctx context.Context, index int, in RequestInput) RequestResult {
	if g == nil || g.work == nil {
		return RequestResult{Status: Inconsistent, Reason: "invalid_input"}
	}
	b := requestBuilder{run: run{Generator: g, ctx: ctx}}
	if p := b.construct(index, in); p != "" {
		c := b.failure(Candidate{}, b.scope, p)
		return RequestResult{Status: c.Status, Diagnostic: c.Diagnostic, Definition: c.Definition, Reason: c.Reason}
	}
	b.result.Status = Generated
	return b.result
}

func (b *requestBuilder) construct(index int, in RequestInput) problem {
	if p := b.charge(1); p != "" {
		return p
	}
	if index < 0 || index >= len(b.doc.Operations) {
		return badInput
	}
	b.op = b.doc.Operations[index]
	b.sites = b.analysis.Operations[index].Sites
	op := Operation{Path: b.op.Path, Method: b.op.Method}
	b.scope.Operation = op
	if p := b.charge(1 + len(op.Path)/256); p != "" {
		return p
	}
	if in.Operation != op {
		return badInput
	}
	if p := b.reserve(len(op.Method)); p != "" {
		return p
	}
	b.result.Request.Operation = op
	if p := b.parameters(in.Parameters); p != "" {
		return p
	}
	b.scope.Site, b.definition, b.finding = 0, 0, 0
	if p := b.body(in.Body, in.MediaType); p != "" {
		return p
	}
	if p := b.charge(1); p != "" {
		return p
	}
	// All three amounts were checked incrementally under a single owner.
	// Nothing retained is charged for a failed or interrupted construction.
	if b.originBytes > 0 {
		if err := b.origins.Consume(b.originBytes); err != nil {
			return originLimit
		}
	}
	if b.logical > 0 {
		if err := b.output.Consume(b.logical); err != nil {
			return byteLimit
		}
	}
	if err := b.serialized.Consume(b.encoded); err != nil {
		return serializedLimit
	}
	return ""
}

func (b *requestBuilder) reserve(n int) problem {
	if n < 0 || n > *b.serialized.remaining-b.encoded {
		return serializedLimit
	}
	b.encoded += n
	return ""
}

type parameterKey struct{ in, name string }

func (b *requestBuilder) parameters(inputs []ParameterInput) problem {
	params := b.op.Parameters
	if len(inputs) > maxRecords {
		return badInput
	}
	if p := b.charge(1 + len(params) + len(inputs)); p != "" {
		return p
	}
	positions := make(map[parameterKey]int, len(params))
	headers := make(map[string]bool)
	for i, param := range params {
		b.locate(i)
		if p := b.charge(1 + len(param.Name)/256); p != "" {
			return p
		}
		positions[parameterKey{param.In, param.Name}] = i
		if param.In == "header" {
			if !headerToken(param.Name) {
				return unsafeEncoding
			}
			name := strings.ToLower(param.Name)
			if headers[name] {
				return conflict
			}
			headers[name] = true
		}
	}
	slots := make([]*ValueInput, len(params))
	b.scope.Site, b.definition = 0, 0
	for i := range inputs {
		item := &inputs[i]
		if len(item.In) > 6 || len(item.Name) > spec.DefaultMaxBytes {
			return badInput
		}
		if p := b.charge(1 + len(item.Name)/256); p != "" {
			return p
		}
		pos, ok := positions[parameterKey{item.In, item.Name}]
		if !ok {
			return badInput
		}
		if slots[pos] != nil {
			b.locate(pos)
			return conflict
		}
		slots[pos] = &item.ValueInput
	}
	b.result.Request.Parameters = make([]Value, len(params))
	paths := make(map[string]pathValue)
	for i, param := range params {
		b.locate(i)
		if p := b.charge(1); p != "" {
			return p
		}
		if slots[i] == nil {
			if param.Required {
				return missingInput
			}
			continue
		}
		value, p := b.value(*slots[i])
		if p != "" {
			return p
		}
		b.result.Request.Parameters[i] = value
		if p = b.parameter(param, value, slots[i].Generate, paths); p != "" {
			return p
		}
	}
	b.scope.Site, b.definition = 0, 0
	return b.path(paths)
}

// Preparation guarantees exactly one site per effective parameter, followed
// by one site per normalized request media type, then response sites.
func (b *requestBuilder) locate(pos int) {
	b.scope.Site = pos + 1
	b.definition = b.sites[pos].ID
	b.finding = 0
}

func (b *requestBuilder) body(input *ValueInput, media string) problem {
	body := b.op.RequestBody
	if input == nil {
		if media != "" {
			return badInput
		}
		if body != nil && body.Required {
			// Analysis also supplies one missing-schema site for empty content.
			if len(body.Content) <= 1 {
				b.locate(len(b.op.Parameters))
			}
			return missingInput
		}
		return ""
	}
	if body == nil {
		return badInput
	}
	selected := -1
	for i, m := range body.Content {
		if p := b.charge(1 + len(m.Name)/256); p != "" {
			return p
		}
		if media != "" && media != m.Name {
			continue
		}
		if media == "" && !jsonMedia(m.Name) {
			continue
		}
		if selected >= 0 {
			return conflict
		}
		selected = i
	}
	if selected < 0 {
		if media != "" {
			return badInput
		}
		if len(body.Content) <= 1 {
			b.locate(len(b.op.Parameters))
		}
		return unsupportedWire
	}
	b.locate(len(b.op.Parameters) + selected)
	name := body.Content[selected].Name
	if !jsonMedia(name) {
		return unsupportedWire
	}
	if p := b.reserve(len(name)); p != "" {
		return p
	}
	v, p := b.value(*input)
	if p != "" {
		return p
	}
	if p = b.reserve(len(v.raw)); p != "" {
		return p
	}
	b.result.Request.Body, b.result.Request.MediaType = v, name
	return ""
}

func jsonMedia(name string) bool {
	return len(name) == len("application/json") && strings.EqualFold(name, "application/json")
}

func (b *requestBuilder) value(input ValueInput) (Value, problem) {
	s := b.sites[b.scope.Site-1]
	if s.Target != spec.RequestGeneration {
		return Value{}, invariant
	}
	if input.Schema != s.ID || input.Generate == (input.Value.raw != "") {
		return Value{}, badInput
	}
	if _, err := s.Context(b.doc); err != nil {
		if errors.Is(err, spec.ErrLimit) {
			return Value{}, locationLimit
		}
		return Value{}, invariant
	}
	if p := b.policy(s); p != "" {
		if p == blocked && b.finding > 0 && s.Diagnostics[b.finding-1].ID == 0 {
			return Value{}, unsupportedWire
		}
		return Value{}, p
	}
	left := min(128<<10, *b.output.remaining-b.logical)
	v := input.Value
	reason := spec.Reason("supplied_value")
	if input.Generate {
		reason = "schema_witness"
		var p problem
		v, p = b.witness(s, left)
		if p != "" {
			return Value{}, p
		}
	} else {
		if len(v.raw) > left {
			return Value{}, byteLimit
		}
		if p := b.charge(1 + len(v.raw)/256); p != "" {
			return Value{}, p
		}
		// Check depth even for unconstrained additional properties.
		if _, err := boundedValue(v.raw, b.depth); err != nil {
			if errors.Is(err, ErrLimit) {
				return Value{}, depthLimit
			}
			return Value{}, badInput
		}
		if p := b.check(s.ID, string(v.raw), 0, true); p != "" {
			if p == mismatch {
				return Value{}, invalidValue
			}
			return Value{}, p
		}
	}
	b.definition = s.ID
	if p := b.charge(1); p != "" {
		return Value{}, p
	}
	size := len(reason) + len("type")
	if size > *b.origins.remaining-b.originBytes {
		return Value{}, originLimit
	}
	b.originBytes += size
	b.logical += len(v.raw)
	b.result.Origins = append(b.result.Origins, Origin{Site: b.scope.Site, Rule: "type", Reason: reason})
	return v, ""
}
