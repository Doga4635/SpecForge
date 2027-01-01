package specification

import (
	"context"
	"fmt"
	"strings"
)

// NotApplicable means there are no declared inputs or response schema
// checks in scope. Baseline tests and status checks may still apply.
const NotApplicable Support = 0

// Alternatives report coverage. Limited can be conditional even if no
// branch is Supported. Unknown and Unsupported alone never imply coverage.
func alternatives(a, b Support) Support {
	if a == NotApplicable {
		return b
	}
	if b == NotApplicable || a == b {
		return a
	}
	if a <= Limited || b <= Limited {
		return Limited
	}
	return Unknown
}

func input(level Support, required bool) Support {
	if !required && level > Limited {
		return Limited
	}
	return level
}

type operationReview struct {
	OperationAnalysis
	*assessment
}

// Consume Task 011 associations in inventory order, checking correspondence
// so a change of traversal order cannot silently attach a different schema.
func (r *operationReview) site(ctx context.Context, pos sitePosition, location string, schema *Schema, required bool) (*Site, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target := RequestGeneration
	if pos.response != 0 {
		target = ResponseValidation
	}
	u := SchemaUse{Operation: r.Operation, Location: location, Target: target, Level: Unknown}
	if schema != nil || pos.media != 0 {
		if r.cursor >= len(r.result.Uses) {
			return nil, ErrGraph
		}
		expected := r.result.Uses[r.cursor]
		r.cursor++
		if schema != nil {
			u.ID = schema.ID
		}
		u.Level = expected.Level
		if u != expected {
			return nil, ErrGraph
		}
	}
	r.Sites = append(r.Sites, Site{SchemaUse: u, Eligibility: u.Level, Required: required, position: pos})
	site := &r.Sites[len(r.Sites)-1]
	if u.ID != 0 {
		if err := r.locate(ctx, site); err != nil {
			return nil, err
		}
	} else if err := r.rule(site, "schema", "missing_schema", Unknown, "Supply a schema to assess this declaration."); err != nil {
		return nil, err
	}
	return site, nil
}

func (r *operationReview) rule(s *Site, feature Feature, reason Reason, level Support, message string) error {
	s.Eligibility = max(s.Eligibility, level)
	return r.emit(s, Diagnostic{Feature: feature, Reason: reason, Level: level, Explanation: message})
}

func (r *operationReview) content(ctx context.Context, pos sitePosition, base string, media []MediaType, required bool) (Support, error) {
	var level Support
	for i, m := range media {
		pos.media = i + 1
		site, err := r.site(ctx, pos, fmt.Sprintf("%s/content/%d", base, i), m.Schema, required)
		if err != nil {
			return 0, err
		}
		switch {
		case pos.parameter != 0 || pos.header != 0:
			err = r.rule(site, "content", "content_encoding", Unsupported, "Content-based parameter and header encoding is outside the subset.")
		case len(m.Name) != len("application/json") || !strings.EqualFold(m.Name, "application/json"):
			err = r.rule(site, "media", "media_outside_scope", Unsupported, "Assess a declared application/json alternative separately.")
		}
		if err != nil {
			return 0, err
		}
		level = alternatives(level, site.Eligibility)
	}
	return level, nil
}

func (r *operationReview) parameter(ctx context.Context, i int, p Parameter) (Support, error) {
	pos := sitePosition{parameter: i + 1}
	base := fmt.Sprintf("/parameters/%d", i)
	if len(p.Content) > 0 {
		if p.Schema != nil {
			return 0, ErrGraph
		}
		return r.content(ctx, pos, base, p.Content, p.Required)
	}
	site, err := r.site(ctx, pos, base, p.Schema, p.Required)
	if err != nil {
		return 0, err
	}
	simple := (p.In == "path" || p.In == "header") && p.Style == "simple"
	form := p.In == "query" && p.Style == "form" && !p.AllowReserved
	if !simple && !form {
		err = r.rule(site, "parameter", "parameter_encoding", Unsupported, "Use a simple path or header scalar, or a form query scalar without reserved expansion.")
	} else if p.Schema != nil {
		typ := r.nodes[p.Schema.ID-1].Type
		if typ != nil && (*typ == "array" || *typ == "object") {
			err = r.rule(site, "parameter", "structured_parameter", Unsupported, "Structured parameter serialization is outside the scalar subset.")
		}
	}
	return site.Eligibility, err
}

func (r *operationReview) response(ctx context.Context, i int, res Response) (Support, error) {
	pos := sitePosition{response: i + 1}
	base := fmt.Sprintf("/responses/%d", i)
	level, err := r.content(ctx, pos, base, res.Content, false)
	if err != nil {
		return 0, err
	}
	var mandatory Support
	for j, h := range res.Headers {
		pos.header = j + 1
		header := fmt.Sprintf("%s/headers/%d", base, j)
		var check Support
		if len(h.Content) > 0 {
			if h.Schema != nil {
				return 0, ErrGraph
			}
			check, err = r.content(ctx, pos, header, h.Content, h.Required)
		} else {
			site, e := r.site(ctx, pos, header, h.Schema, h.Required)
			if e != nil {
				return 0, e
			}
			err = r.rule(site, "header", "header_encoding", Limited, "Check header decoding separately before asserting its schema.")
			check = site.Eligibility
		}
		if err != nil {
			return 0, err
		}
		if h.Required {
			mandatory = max(mandatory, check)
		}
		level = alternatives(level, check)
	}
	// Independent evidence cannot satisfy a mandatory header on this status.
	level = max(level, mandatory)
	if level != NotApplicable && strings.HasSuffix(res.Key, "XX") {
		// Status selection is outside this analysis. Keep the schema evidence.
		site := Site{SchemaUse: SchemaUse{Operation: r.Operation, Location: base, Target: ResponseValidation}, position: sitePosition{response: i + 1}}
		if err := r.rule(&site, "status", "status_range", Unknown, "Range matching requires a response selection policy."); err != nil {
			return 0, err
		}
		r.Sites = append(r.Sites, site)
		level = max(level, Unknown)
	}
	return level, nil
}

func (b *assessment) operation(ctx context.Context, i int, op Operation) (OperationAnalysis, error) {
	r := operationReview{OperationAnalysis: OperationAnalysis{Operation: i}, assessment: b}
	for j, p := range op.Parameters {
		level, err := r.parameter(ctx, j, p)
		if err != nil {
			return OperationAnalysis{}, err
		}
		r.Generation = max(r.Generation, input(level, p.Required))
	}
	if body := op.RequestBody; body != nil {
		level, err := r.content(ctx, sitePosition{}, "/requestBody", body.Content, body.Required)
		if err != nil {
			return OperationAnalysis{}, err
		}
		if len(body.Content) == 0 {
			if _, err := r.site(ctx, sitePosition{}, "/requestBody", nil, body.Required); err != nil {
				return OperationAnalysis{}, err
			}
			level = Unknown
		}
		r.Generation = max(r.Generation, input(level, body.Required))
	}
	for j, res := range op.Responses {
		if err := ctx.Err(); err != nil {
			return OperationAnalysis{}, err
		}
		level, err := r.response(ctx, j, res)
		if err != nil {
			return OperationAnalysis{}, err
		}
		r.Responses = append(r.Responses, level)
		r.Validation = alternatives(r.Validation, level)
	}
	return r.OperationAnalysis, nil
}
