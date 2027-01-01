package specification

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// Operation is identified by Path and Method. Ref fields retain the first
// declared pointer at a use site, even when the target is another reference.
type Operation struct {
	Path, Method, ID, Summary, Description string
	PathItemRef                            string
	Tags                                   []string
	Deprecated                             bool
	Parameters                             []Parameter
	RequestBody                            *RequestBody
	Responses                              []Response
}

type Parameter struct {
	Name, In, Description, Ref          string
	Required, Deprecated, AllowReserved bool
	// Style and Explode apply only to schema parameters.
	Style   string
	Explode bool
	Schema  *Schema
	Content []MediaType
}

// A nil *Schema means absent. An empty Ref means inline.
type Schema struct{ Ref string }

type MediaType struct {
	Name   string
	Schema *Schema
}

type RequestBody struct {
	Description, Ref string
	Required         bool
	Content          []MediaType
}

type Response struct {
	// Key preserves an exact status, a class such as 2XX, or default.
	Key, Description, Ref string
	Headers               []Header
	Content               []MediaType
}

type Header struct {
	Name, Description, Ref string
	Required, Deprecated   bool
	Schema                 *Schema
	Content                []MediaType
}

// Count repeated uses even when Go shares the underlying string storage.
const (
	maxMetadataItems = 20_000
	maxMetadataBytes = 4 << 20
)

type normalizer struct {
	items, bytes int
}

func (n *normalizer) charge(ctx context.Context, fields ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	n.items++
	for _, s := range fields {
		n.bytes += len(s)
	}
	if n.items > maxMetadataItems || n.bytes > maxMetadataBytes {
		return fmt.Errorf("%w: normalized metadata exceeds budget", ErrLimit)
	}
	return nil
}

func normalize(ctx context.Context, spec *openapi3.T, refs map[string]string) (Document, error) {
	var n normalizer
	d := Document{
		OpenAPI: spec.OpenAPI, Title: spec.Info.Title, Version: spec.Info.Version,
		Description: spec.Info.Description, Paths: spec.Paths.Keys(),
	}
	if err := n.charge(ctx, d.OpenAPI, d.Title, d.Version, d.Description); err != nil {
		return Document{}, err
	}
	for _, path := range d.Paths {
		if err := n.charge(ctx, path); err != nil {
			return Document{}, err
		}
		item := spec.Paths.Value(path)
		ops := item.Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			op, err := n.operation(ctx, path, method, refs[path], item.Parameters, ops[method])
			if err != nil {
				return Document{}, err
			}
			d.Operations = append(d.Operations, op)
		}
	}
	return d, nil
}

func (n *normalizer) operation(ctx context.Context, path, method, pathRef string, inherited openapi3.Parameters, src *openapi3.Operation) (Operation, error) {
	op := Operation{
		Path: path, Method: method, ID: src.OperationID, Summary: src.Summary, Description: src.Description,
		Deprecated: src.Deprecated, PathItemRef: pathRef,
	}
	if err := n.charge(ctx, path, method, op.ID, op.Summary, op.Description, op.PathItemRef); err != nil {
		return Operation{}, err
	}
	for _, tag := range src.Tags {
		if err := n.charge(ctx, tag); err != nil {
			return Operation{}, err
		}
		op.Tags = append(op.Tags, tag)
	}
	var err error
	op.Parameters, err = n.parameters(ctx, inherited, src.Parameters)
	if err != nil {
		return Operation{}, err
	}
	if err := checkTemplate(path, op.Parameters); err != nil {
		return Operation{}, err
	}
	if r := src.RequestBody; r != nil {
		if r.Value == nil {
			return Operation{}, ErrReference
		}
		body := r.Value
		if err := n.charge(ctx, r.Ref, body.Description); err != nil {
			return Operation{}, err
		}
		content, err := n.content(ctx, body.Content)
		if err != nil {
			return Operation{}, err
		}
		op.RequestBody = &RequestBody{Description: body.Description, Ref: r.Ref, Required: body.Required, Content: content}
	}
	if src.Responses == nil {
		return Operation{}, fmt.Errorf("%w: operation responses required", ErrInvalid)
	}
	for _, key := range src.Responses.Keys() {
		response, err := n.response(ctx, key, src.Responses.Value(key))
		if err != nil {
			return Operation{}, err
		}
		op.Responses = append(op.Responses, response)
	}
	return op, nil
}

// Each list was independently checked for duplicate (in,name) pairs by
// validation. A local definition replaces the entire inherited parameter.
func (n *normalizer) parameters(ctx context.Context, inherited, local openapi3.Parameters) ([]Parameter, error) {
	type identity struct{ in, name string }
	effective := make(map[identity]*openapi3.ParameterRef)
	for _, list := range []openapi3.Parameters{inherited, local} {
		for _, r := range list {
			if r == nil || r.Value == nil {
				return nil, ErrReference
			}
			effective[identity{r.Value.In, r.Value.Name}] = r
		}
	}
	keys := slices.SortedFunc(maps.Keys(effective), func(a, b identity) int {
		return cmp.Or(cmp.Compare(a.in, b.in), cmp.Compare(a.name, b.name))
	})
	var out []Parameter
	for _, key := range keys {
		r := effective[key]
		p := r.Value
		param := Parameter{
			Name: p.Name, In: p.In, Ref: r.Ref, Description: p.Description,
			Required: p.Required, Deprecated: p.Deprecated,
			AllowReserved: p.In == "query" && p.AllowReserved,
		}
		if p.Schema != nil {
			param.Style = p.Style
			if param.Style == "" {
				param.Style = "simple"
				if p.In == "query" || p.In == "cookie" {
					param.Style = "form"
				}
			}
			param.Explode = param.Style == "form"
			if p.Explode != nil {
				param.Explode = *p.Explode
			}
		}
		if err := n.charge(ctx, p.Name, p.In, r.Ref, p.Description, param.Style); err != nil {
			return nil, err
		}
		var err error
		param.Schema, err = n.schema(ctx, p.Schema)
		if err != nil {
			return nil, err
		}
		param.Content, err = n.content(ctx, p.Content)
		if err != nil {
			return nil, err
		}
		out = append(out, param)
	}
	return out, nil
}

func (n *normalizer) schema(ctx context.Context, r *openapi3.SchemaRef) (*Schema, error) {
	if r == nil {
		return nil, nil
	}
	if r.Value == nil {
		return nil, ErrReference
	}
	if err := n.charge(ctx, r.Ref); err != nil {
		return nil, err
	}
	return &Schema{Ref: r.Ref}, nil
}

func (n *normalizer) content(ctx context.Context, src openapi3.Content) ([]MediaType, error) {
	var out []MediaType
	for _, name := range slices.Sorted(maps.Keys(src)) {
		if err := n.charge(ctx, name); err != nil {
			return nil, err
		}
		schema, err := n.schema(ctx, src[name].Schema)
		if err != nil {
			return nil, err
		}
		out = append(out, MediaType{Name: name, Schema: schema})
	}
	return out, nil
}

func validResponseKey(key string) bool {
	if key == "default" {
		return true
	}
	if len(key) != 3 || key[0] < '1' || key[0] > '5' {
		return false
	}
	return key[1:] == "XX" || (key[1] >= '0' && key[1] <= '9' && key[2] >= '0' && key[2] <= '9')
}

func (n *normalizer) response(ctx context.Context, key string, r *openapi3.ResponseRef) (Response, error) {
	if !validResponseKey(key) {
		return Response{}, fmt.Errorf("%w: expected status, uppercase status range or default", ErrInvalid)
	}
	if r == nil || r.Value == nil {
		return Response{}, ErrReference
	}
	src := r.Value
	res := Response{Key: key, Ref: r.Ref, Description: *src.Description}
	if err := n.charge(ctx, key, r.Ref, res.Description); err != nil {
		return Response{}, err
	}
	var err error
	res.Content, err = n.content(ctx, src.Content)
	if err != nil {
		return Response{}, err
	}
	seen := make(map[string]bool)
	for _, name := range slices.Sorted(maps.Keys(src.Headers)) {
		folded := strings.ToLower(name)
		if seen[folded] {
			return Response{}, fmt.Errorf("%w: duplicate response header", ErrInvalid)
		}
		seen[folded] = true
		ref := src.Headers[name]
		if ref == nil || ref.Value == nil {
			return Response{}, ErrReference
		}
		h := ref.Value
		if err := n.charge(ctx, name, ref.Ref, h.Description); err != nil {
			return Response{}, err
		}
		header := Header{Name: name, Description: h.Description, Ref: ref.Ref, Required: h.Required, Deprecated: h.Deprecated}
		header.Schema, err = n.schema(ctx, h.Schema)
		if err != nil {
			return Response{}, err
		}
		header.Content, err = n.content(ctx, h.Content)
		if err != nil {
			return Response{}, err
		}
		res.Headers = append(res.Headers, header)
	}
	return res, nil
}
