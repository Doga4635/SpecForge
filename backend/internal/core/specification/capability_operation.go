package specification

import (
	"context"
	"fmt"
)

type CapabilityTarget string

const (
	RequestGeneration  CapabilityTarget = "request_generation"
	ResponseValidation CapabilityTarget = "response_validation"
)

// SchemaUse points into the normalized operation slices, not the source.
// A declared media type with no schema has ID zero and Unknown support.
type SchemaUse struct {
	Operation int
	Location  string
	ID        SchemaID
	Target    CapabilityTarget
	Level     Support
}

func (a *analysis) operationUses(ctx context.Context, index int, op Operation) error {
	if err := a.charge(ctx, 1); err != nil {
		return err
	}
	add := func(target CapabilityTarget, location string, s *Schema) error {
		u := SchemaUse{Operation: index, Location: location, Target: target, Level: Unknown}
		if s != nil {
			if err := a.link(ctx, -1, *s); err != nil {
				return err
			}
			u.ID = s.ID
		}
		a.result.Uses = append(a.result.Uses, u)
		return nil
	}
	content := func(target CapabilityTarget, base string, media []MediaType) error {
		for i, m := range media {
			if err := a.charge(ctx, 1); err != nil {
				return err
			}
			if err := add(target, fmt.Sprintf("%s/content/%d", base, i), m.Schema); err != nil {
				return err
			}
		}
		return nil
	}
	for i, p := range op.Parameters {
		if err := a.charge(ctx, 1); err != nil {
			return err
		}
		base := fmt.Sprintf("/parameters/%d", i)
		if p.Schema != nil {
			if err := add(RequestGeneration, base, p.Schema); err != nil {
				return err
			}
		}
		if err := content(RequestGeneration, base, p.Content); err != nil {
			return err
		}
	}
	if op.RequestBody != nil {
		if err := content(RequestGeneration, "/requestBody", op.RequestBody.Content); err != nil {
			return err
		}
	}
	for i, r := range op.Responses {
		if err := a.charge(ctx, 1); err != nil {
			return err
		}
		base := fmt.Sprintf("/responses/%d", i)
		if err := content(ResponseValidation, base, r.Content); err != nil {
			return err
		}
		for j, h := range r.Headers {
			if err := a.charge(ctx, 1); err != nil {
				return err
			}
			header := fmt.Sprintf("%s/headers/%d", base, j)
			if h.Schema != nil {
				if err := add(ResponseValidation, header, h.Schema); err != nil {
					return err
				}
			}
			if err := content(ResponseValidation, header, h.Content); err != nil {
				return err
			}
		}
	}
	return nil
}
