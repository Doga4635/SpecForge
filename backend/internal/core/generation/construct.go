package generation

import (
	"encoding/json/jsontext"
	"strings"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

func on(b *bool) bool { return b != nil && *b }

func minimum(v *uint64) uint64 {
	if v == nil {
		return 0
	}
	return *v
}

func above(count uint64, v *uint64) bool { return v != nil && count > *v }

func sample(format string) string {
	switch format {
	case "date":
		return "2000-01-01"
	case "date-time":
		return "2000-01-01T00:00:00Z"
	case "uuid":
		return "00000000-0000-4000-8000-000000000000"
	}
	return ""
}

func (r *run) build(id spec.SchemaID, depth, left int) (string, problem) {
	r.definition = id
	if p := r.charge(3); p != "" {
		return "", p
	}
	n := &r.doc.Schemas.Nodes[id-1]
	if on(n.ReadOnly) && on(n.WriteOnly) {
		return "", blocked
	}
	var raw string
	var p problem
	switch {
	case n.Enum != nil:
		raw, p = r.selectEnum(n, depth)
	case on(n.Nullable):
		raw = "null"
	case *n.Type == "boolean":
		raw = "false"
	case *n.Type == "integer" || *n.Type == "number":
		raw, p = r.number(n)
	case *n.Type == "string":
		raw, p = r.text(n, left)
	case depth >= r.depth:
		return "", depthLimit
	case left < 2:
		return "", byteLimit
	case *n.Type == "array":
		raw, p = r.array(n, depth+1, left)
	case *n.Type == "object":
		raw, p = r.object(n, depth+1, left)
	default:
		return "", blocked
	}
	if p != "" {
		return "", p
	}
	r.definition = id
	if len(raw) > left {
		return "", byteLimit
	}
	return raw, ""
}

func (r *run) selectEnum(n *spec.SchemaNode, depth int) (string, problem) {
	for _, raw := range n.Enum {
		r.definition = n.ID
		if p := r.charge(1); p != "" {
			return "", p
		}
		if len(raw) > 128<<10 {
			return "", byteLimit
		}
		// Membership follows from position here. Recheck after formatting.
		switch p := r.check(n.ID, string(raw), depth, false); p {
		case "":
			r.definition = n.ID
			// Include unconstrained additional values in the depth check.
			if p := r.charge(1 + len(raw)/256); p != "" {
				return "", p
			}
			v, err := boundedValue(raw, r.depth-depth)
			if err == ErrLimit {
				return "", depthLimit
			}
			if err != nil {
				return "", badInput
			}
			return string(v.raw), ""
		case mismatch:
			continue
		default:
			return "", p
		}
	}
	r.definition = n.ID
	return "", emptyDomain
}

func (r *run) text(n *spec.SchemaNode, left int) (string, problem) {
	size := minimum(n.MinLength)
	if above(size, n.MaxLength) {
		return "", emptyDomain
	}
	if n.Format != nil {
		s := sample(*n.Format)
		if s == "" || uint64(len(s)) < size || above(uint64(len(s)), n.MaxLength) {
			return "", uncertain
		}
		return `"` + s + `"`, ""
	}
	if left < 2 || size > uint64(left-2) {
		return "", byteLimit
	}
	if p := r.charge(1 + int(size)/256); p != "" {
		return "", p
	}
	return `"` + strings.Repeat("a", int(size)) + `"`, ""
}

func (r *run) array(n *spec.SchemaNode, depth, left int) (string, problem) {
	size := minimum(n.MinItems)
	if above(size, n.MaxItems) {
		return "", emptyDomain
	}
	if size > uint64((left-1)/2) {
		return "", byteLimit
	}
	var buf strings.Builder
	buf.WriteByte('[')
	for i := uint64(0); i < size; i++ {
		if p := r.charge(1); p != "" {
			return "", p
		}
		if i > 0 {
			buf.WriteByte(',')
		}
		raw, p := r.build(n.Items.ID, depth, left-buf.Len()-1)
		if p != "" {
			return "", p
		}
		buf.WriteString(raw)
		r.definition = n.ID
	}
	buf.WriteByte(']')
	return buf.String(), ""
}

func (r *run) omitted(n *spec.SchemaNode) bool {
	return !r.response && on(n.ReadOnly) || r.response && on(n.WriteOnly)
}

func (r *run) required(n *spec.SchemaNode) (map[string]bool, problem) {
	names := make(map[string]bool)
	for _, name := range n.Required {
		if p := r.charge(1 + len(name)/256); p != "" {
			return nil, p
		}
		names[name] = true
	}
	return names, ""
}

func (r *run) object(n *spec.SchemaNode, depth, left int) (string, problem) {
	required, p := r.required(n)
	if p != "" {
		return "", p
	}
	count := uint64(0)
	for _, prop := range n.Properties {
		if p = r.charge(1 + len(prop.Name)/256); p != "" {
			return "", p
		}
		child := &r.doc.Schemas.Nodes[prop.Schema.ID-1]
		if on(child.ReadOnly) && on(child.WriteOnly) {
			r.definition = child.ID
			return "", blocked
		}
		if required[prop.Name] && !r.omitted(child) {
			count++
		}
	}
	goal := max(count, minimum(n.MinProperties))
	if above(goal, n.MaxProperties) {
		return "", emptyDomain
	}
	var buf strings.Builder
	buf.WriteByte('{')
	written := uint64(0)
	// Required first, then optional names in normalized order. NewValue
	// canonicalizes the combined object before publication.
	for _, mandatory := range []bool{true, false} {
		for _, prop := range n.Properties {
			if written == goal {
				break
			}
			if p = r.charge(2 + len(prop.Name)/256); p != "" {
				return "", p
			}
			if required[prop.Name] != mandatory || r.omitted(&r.doc.Schemas.Nodes[prop.Schema.ID-1]) {
				continue
			}
			if len(prop.Name) > left-buf.Len() {
				return "", byteLimit
			}
			key, err := jsontext.AppendQuote(nil, prop.Name)
			if err != nil {
				return "", badInput
			}
			available := left - buf.Len() - len(key) - 2
			if written > 0 {
				available--
			}
			if available < 1 {
				return "", byteLimit
			}
			raw, p := r.build(prop.Schema.ID, depth, available)
			if !mandatory && (p == emptyDomain || p == uncertain) {
				r.definition = n.ID
				continue
			}
			if p != "" {
				return "", p
			}
			if written > 0 {
				buf.WriteByte(',')
			}
			buf.Write(key)
			buf.WriteByte(':')
			buf.WriteString(raw)
			r.definition = n.ID
			written++
		}
	}
	if written < goal {
		r.definition = n.ID
		return "", uncertain
	}
	buf.WriteByte('}')
	return buf.String(), ""
}
