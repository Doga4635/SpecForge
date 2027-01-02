package generation

import (
	"encoding/json"
	"encoding/json/jsontext"
	"io"
	"strings"
	"unicode/utf8"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

// check receives strict JSON from normalization or NewValue. UseNumber
// preserves every numeric token through nested instance traversal.
func (r *run) check(id spec.SchemaID, raw string, depth int, membership bool) problem {
	if p := r.charge(1 + len(raw)/256); p != "" {
		return p
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var v any
	if dec.Decode(&v) != nil {
		return badInput
	}
	return r.evaluate(id, v, depth, membership)
}

func (r *run) evaluate(id spec.SchemaID, v any, depth int, membership bool) problem {
	r.definition = id
	if p := r.charge(3); p != "" {
		return p
	}
	n := &r.doc.Schemas.Nodes[id-1]
	if on(n.ReadOnly) && on(n.WriteOnly) {
		return blocked
	}
	if membership && n.Enum != nil {
		if p := r.member(n, v); p != "" {
			return p
		}
	}
	if v == nil {
		if on(n.Nullable) {
			return ""
		}
		return mismatch
	}
	switch *n.Type {
	case "boolean":
		if _, ok := v.(bool); !ok {
			return mismatch
		}
	case "integer", "number":
		token, ok := v.(json.Number)
		if !ok {
			return mismatch
		}
		b, p := r.bounds(n)
		if p != "" {
			return p
		}
		if p = r.charge(1 + len(token)/64); p != "" {
			return p
		}
		x, p := parseDecimal(string(token))
		if p != "" {
			return p
		}
		if p = r.charge(4); p != "" {
			return p
		}
		if !b.accepts(x.Rat) {
			return mismatch
		}
	case "string":
		s, ok := v.(string)
		if !ok {
			return mismatch
		}
		length := uint64(utf8.RuneCountInString(s))
		if length < minimum(n.MinLength) || above(length, n.MaxLength) {
			return mismatch
		}
		if n.Format != nil && s != sample(*n.Format) {
			return uncertain
		}
	case "array":
		a, ok := v.([]any)
		if !ok {
			return mismatch
		}
		if depth >= r.depth {
			return depthLimit
		}
		if uint64(len(a)) < minimum(n.MinItems) || above(uint64(len(a)), n.MaxItems) {
			return mismatch
		}
		for _, item := range a {
			if p := r.evaluate(n.Items.ID, item, depth+1, true); p != "" {
				return p
			}
		}
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			return mismatch
		}
		if depth >= r.depth {
			return depthLimit
		}
		return r.checkObject(n, obj, depth+1)
	default:
		return blocked
	}
	return ""
}

func (r *run) checkObject(n *spec.SchemaNode, obj map[string]any, depth int) problem {
	size := uint64(len(obj))
	if size < minimum(n.MinProperties) || above(size, n.MaxProperties) {
		return mismatch
	}
	required, p := r.required(n)
	if p != "" {
		return p
	}
	found := 0
	for _, prop := range n.Properties {
		if p = r.charge(2 + len(prop.Name)/256); p != "" {
			return p
		}
		value, present := obj[prop.Name]
		child := &r.doc.Schemas.Nodes[prop.Schema.ID-1]
		if on(child.ReadOnly) && on(child.WriteOnly) {
			r.definition = child.ID
			return blocked
		}
		if r.omitted(child) {
			if present {
				return uncertain
			}
			continue
		}
		if !present {
			if required[prop.Name] {
				return mismatch
			}
			continue
		}
		found++
		if p = r.evaluate(child.ID, value, depth, true); p != "" {
			return p
		}
		r.definition = n.ID
	}
	if found < len(obj) && n.AdditionalProperties.Allowed != nil && !*n.AdditionalProperties.Allowed {
		return mismatch
	}
	return ""
}

// Compare ordered token streams after canonical key sorting. Numeric tokens
// retain their source spellings, so compare those by rational value.
func (r *run) member(n *spec.SchemaNode, v any) problem {
	data, err := json.Marshal(v)
	if err != nil {
		return badInput
	}
	if p := r.charge(1 + len(data)/256); p != "" {
		return p
	}
	candidate, p := ordered(data)
	if p != "" {
		return p
	}
	for _, item := range n.Enum {
		if p = r.charge(1); p != "" {
			return p
		}
		if len(item) > 128<<10 {
			return byteLimit
		}
		if p = r.charge(1 + len(item)/256); p != "" {
			return p
		}
		other, p := ordered([]byte(item))
		if p != "" {
			return p
		}
		same, p := r.equal(candidate, other)
		if p != "" {
			return p
		}
		if same {
			return ""
		}
	}
	return mismatch
}

func ordered(data jsontext.Value) (string, problem) {
	if data.Format(jsontext.ReorderRawObjects(true)) != nil {
		return "", badInput
	}
	return string(data), ""
}

func (r *run) equal(a, b string) (bool, problem) {
	if p := r.charge(1 + len(a)/256 + len(b)/256); p != "" {
		return false, p
	}
	x := jsontext.NewDecoder(strings.NewReader(a))
	y := jsontext.NewDecoder(strings.NewReader(b))
	for {
		if p := r.charge(1); p != "" {
			return false, p
		}
		u, e := x.ReadToken()
		v, f := y.ReadToken()
		if e == io.EOF || f == io.EOF {
			return e == f, ""
		}
		if e != nil || f != nil {
			return false, badInput
		}
		if u.Kind() != v.Kind() {
			return false, ""
		}
		if u.Kind() != '0' {
			if u.String() != v.String() {
				return false, ""
			}
			continue
		}
		if p := r.charge(3 + len(u.String())/64 + len(v.String())/64); p != "" {
			return false, p
		}
		first, p := parseDecimal(u.String())
		if p != "" {
			return false, p
		}
		second, p := parseDecimal(v.String())
		if p != "" {
			return false, p
		}
		if first.Cmp(second.Rat) != 0 {
			return false, ""
		}
	}
}
