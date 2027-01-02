package specification

import (
	"context"
	"encoding/json/jsontext"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

const (
	maxSchemaNodes  = 1024
	maxSchemaEdges  = 2048
	maxSchemaDepth  = 32
	maxValueBytes   = 128 << 10
	maxPointerBytes = 8192
)

type graphBuilder struct {
	root              map[string]any
	graph             SchemaGraph
	ids               map[jsontext.Pointer]SchemaID
	edges, valueBytes int
}

// source locates the original metadata behind an already resolved object.
// Only local JSON Pointers in the preflighted tree are eligible. Alias-only
// loops have no concrete schema and cannot become graph back edges.
func (n *normalizer) source(ctx context.Context, p jsontext.Pointer) (jsontext.Pointer, map[string]any, error) {
	seen := map[jsontext.Pointer]bool{}
	for {
		if seen[p] {
			return "", nil, ErrReference
		}
		if len(p) > maxPointerBytes || len(seen) > maxSchemaDepth {
			return "", nil, ErrLimit
		}
		if err := n.charge(ctx, string(p)); err != nil {
			return "", nil, err
		}
		seen[p] = true
		if !p.IsValid() {
			return "", nil, ErrReference
		}
		obj, err := sourceObject(n.root, p)
		if err != nil {
			return "", nil, err
		}
		ref, alias := obj["$ref"].(string)
		if !alias {
			return p, obj, nil
		}
		if !strings.HasPrefix(ref, "#/") {
			return "", nil, ErrExternal
		}
		fragment, err := url.PathUnescape(ref[1:])
		if err != nil {
			return "", nil, ErrReference
		}
		p = jsontext.Pointer(fragment)
	}
}

// Array indexes must have a unique spelling because the pointer is the
// graph identity. Object keys such as "00" remain literal names.
func sourceObject(root map[string]any, p jsontext.Pointer) (map[string]any, error) {
	return lookupSource(root, p, nil)
}

func lookupSource(root map[string]any, p jsontext.Pointer, role *declaration) (map[string]any, error) {
	var value any = root
	for token := range p.Tokens() {
		if role != nil {
			obj, _ := value.(map[string]any)
			if _, alias := obj["$ref"]; alias && role.reference() {
				*role = ""
			} else {
				*role = role.child(token)
			}
			if *role == "additional" {
				*role = "schema"
			}
		}
		switch parent := value.(type) {
		case map[string]any:
			value = parent[token]
		case []any:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(parent) || strconv.Itoa(i) != token {
				return nil, ErrReference
			}
			value = parent[i]
		default:
			return nil, ErrReference
		}
	}
	obj, ok := value.(map[string]any)
	if !ok {
		return nil, ErrReference
	}
	return obj, nil
}

func (n *normalizer) components(ctx context.Context, c *openapi3.Components) error {
	if c == nil {
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(c.Schemas)) {
		if err := n.charge(ctx, name); err != nil {
			return err
		}
		p := jsontext.Pointer("/components/schemas").AppendToken(name)
		edge, err := n.schema(ctx, c.Schemas[name], p, 1)
		if err != nil {
			return err
		}
		if edge == nil {
			return ErrInvalid
		}
		n.graph.Components = append(n.graph.Components, NamedSchema{Name: name, Schema: *edge})
	}
	return nil
}

// Reserve an ID before descending. An edge to a reserved node closes a
// cycle or shares a previous definition without copying its subtree.
func (n *normalizer) schema(ctx context.Context, r *openapi3.SchemaRef, p jsontext.Pointer, depth int) (*Schema, error) {
	if r == nil {
		return nil, nil
	}
	if r.Value == nil {
		return nil, ErrReference
	}
	n.edges++
	if n.edges > maxSchemaEdges {
		return nil, ErrLimit
	}
	if err := n.charge(ctx, r.Ref); err != nil {
		return nil, err
	}
	location, raw, err := n.source(ctx, p)
	if err != nil {
		return nil, err
	}
	if id, ok := n.ids[location]; ok {
		return &Schema{ID: id, Ref: r.Ref}, nil
	}
	if depth > maxSchemaDepth || len(n.graph.Nodes) >= maxSchemaNodes {
		return nil, ErrLimit
	}
	id := SchemaID(len(n.graph.Nodes) + 1)
	n.ids[location] = id
	n.graph.Nodes = append(n.graph.Nodes, SchemaNode{})
	node, err := nodeFields(raw, r.Value)
	if err != nil {
		return nil, err
	}
	node.ID = id
	typ, _ := raw["type"].(string)
	pattern, _ := raw["pattern"].(string)
	format, _ := raw["format"].(string)
	if err := n.charge(ctx, node.Title, node.Description, typ, pattern, format, string(node.Minimum), string(node.Maximum), string(node.MultipleOf)); err != nil {
		return nil, err
	}
	if err := n.annotations(ctx, &node, raw, r.Value); err != nil {
		return nil, err
	}
	if err := n.children(ctx, &node, r.Value, location, depth+1); err != nil {
		return nil, err
	}
	n.graph.Nodes[id-1] = node
	return &Schema{ID: id, Ref: r.Ref}, nil
}

func (n *normalizer) children(ctx context.Context, node *SchemaNode, s *openapi3.Schema, p jsontext.Pointer, depth int) error {
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		if err := n.charge(ctx, name); err != nil {
			return err
		}
		edge, err := n.schema(ctx, s.Properties[name], p.AppendToken("properties").AppendToken(name), depth)
		if err != nil {
			return err
		}
		if edge == nil {
			return ErrInvalid
		}
		node.Properties = append(node.Properties, NamedSchema{Name: name, Schema: *edge})
	}
	var err error
	node.AdditionalProperties.Schema, err = n.schema(ctx, s.AdditionalProperties.Schema, p.AppendToken("additionalProperties"), depth)
	if err != nil {
		return err
	}
	node.Items, err = n.schema(ctx, s.Items, p.AppendToken("items"), depth)
	if err != nil {
		return err
	}
	node.Not, err = n.schema(ctx, s.Not, p.AppendToken("not"), depth)
	if err != nil {
		return err
	}
	for _, group := range []struct {
		key  string
		refs openapi3.SchemaRefs
		out  *[]Schema
	}{
		{"allOf", s.AllOf, &node.AllOf}, {"anyOf", s.AnyOf, &node.AnyOf}, {"oneOf", s.OneOf, &node.OneOf},
	} {
		for i, r := range group.refs {
			edge, err := n.schema(ctx, r, p.AppendToken(group.key).AppendToken(strconv.Itoa(i)), depth)
			if err != nil {
				return err
			}
			if edge == nil {
				return ErrInvalid
			}
			*group.out = append(*group.out, *edge)
		}
	}
	return nil
}
