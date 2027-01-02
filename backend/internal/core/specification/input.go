package specification

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v4"
	"go.yaml.in/yaml/v4/plugin/loaderlimits"
)

const (
	maxDepth = 64
	maxNodes = 20000
	maxRefs  = 256
)

func decode(data []byte) (map[string]any, []byte, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil, ErrEmpty
	}
	if !utf8.Valid(data) {
		e := failure(ErrSyntax, "encoding")
		for i := 0; i < len(data); {
			r, size := utf8.DecodeRune(data[i:])
			if r == utf8.RuneError && size == 1 {
				e.diagnostic.ByteOffset, e.diagnostic.HasByteOffset = int64(i), true
				break
			}
			i += size
		}
		return nil, nil, e
	}
	var value any
	if trimmed[0] == '{' || trimmed[0] == '[' {
		// Never reinterpret malformed JSON as more permissive flow YAML.
		if !jsontext.Value(data).IsValid() {
			return nil, nil, jsonFailure(data)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		if err := dec.Decode(&value); err != nil {
			return nil, nil, ErrSyntax
		}
	} else {
		var err error
		value, err = decodeYAML(data)
		if err != nil {
			return nil, nil, err
		}
		data, err = json.Marshal(value)
		if err != nil {
			return nil, nil, ErrSyntax
		}
	}
	root, ok := value.(map[string]any)
	if !ok {
		return nil, nil, located(fmt.Errorf("%w: expected an object", ErrInvalid), "root")
	}
	return root, data, nil
}

func decodeYAML(data []byte) (any, error) {
	plugin := loaderlimits.New(loaderlimits.DepthValue(maxDepth))
	loader, err := yaml.NewLoader(bytes.NewReader(data), yaml.WithPlugin(plugin))
	if err != nil {
		return nil, yamlLoadFailure(err)
	}
	var doc, extra yaml.Node
	if err := loader.Load(&doc); errors.Is(err, io.EOF) {
		return nil, ErrEmpty
	} else if err != nil || len(doc.Content) != 1 {
		return nil, yamlLoadFailure(err)
	}
	if err := loader.Load(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, yamlLoadFailure(err)
		}
		return nil, yamlFailure(extra.Line, extra.Column)
	}
	return yamlValue(doc.Content[0], 1)
}

// Convert only JSON-compatible nodes. Never decode an alias or apply YAML merges.
func yamlValue(n *yaml.Node, depth int) (any, error) {
	if depth > maxDepth {
		return nil, ErrLimit
	}
	if n.Style&yaml.TaggedStyle != 0 || n.Anchor != "" {
		return nil, yamlFailure(n.Line, n.Column)
	}
	switch n.Kind {
	case yaml.MappingNode:
		obj := make(map[string]any, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			// Numeric response codes are common in YAML.
			if k.Kind != yaml.ScalarNode || k.Anchor != "" || k.Style&yaml.TaggedStyle != 0 || (k.ShortTag() != "!!str" && k.ShortTag() != "!!int") {
				return nil, yamlFailure(k.Line, k.Column)
			}
			if _, exists := obj[k.Value]; exists {
				return nil, yamlFailure(k.Line, k.Column)
			}
			v, err := yamlValue(n.Content[i+1], depth+1)
			if err != nil {
				return nil, err
			}
			obj[k.Value] = v
		}
		return obj, nil
	case yaml.SequenceNode:
		list := make([]any, len(n.Content))
		for i, child := range n.Content {
			v, err := yamlValue(child, depth+1)
			if err != nil {
				return nil, err
			}
			list[i] = v
		}
		return list, nil
	case yaml.ScalarNode:
		// A number beyond YAML's native numeric range can be tagged as a string.
		// Keep unquoted JSON numbers numeric even in that case.
		if n.Style == 0 && len(n.Value) > 0 && (n.Value[0] == '-' || n.Value[0] >= '0' && n.Value[0] <= '9') && jsontext.Value(n.Value).IsValid() {
			return json.Number(n.Value), nil
		}
		switch n.ShortTag() {
		case "!!str", "!!timestamp":
			return n.Value, nil
		case "!!int", "!!float":
			// Non-JSON numeric syntax has no supported lossless conversion.
			return nil, yamlFailure(n.Line, n.Column)
		case "!!bool", "!!null":
			var v any
			if err := n.Decode(&v); err == nil {
				return v, nil
			}
		}
	}
	return nil, yamlFailure(n.Line, n.Column)
}

type indirectTarget struct {
	p    jsontext.Pointer
	kind declaration
}

type limits struct {
	indirect          []indirectTarget
	seen              map[indirectTarget]bool
	hops, lookupBytes int
	nodes, refs       int
	root              map[string]any
	invalid           error
}

// Prefer the original security and limit failures over structural findings.
// Reuse a depth-bounded token stack, copying only the selected failure.
func (b *limits) check(ctx context.Context, v any, d declaration, tokens []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.nodes++
	if len(tokens) >= maxDepth || b.nodes > maxNodes {
		return ErrLimit
	}
	if d == "additional" {
		if _, ok := v.(bool); ok {
			d = ""
		} else {
			d = "schema"
		}
	}
	if b.invalid == nil {
		b.invalid = d.validate(v, tokens)
	}
	switch x := v.(type) {
	case map[string]any:
		_, alias := x["$ref"]
		var headers map[string]bool
		if d == "headers" {
			headers = make(map[string]bool)
		}
		for _, key := range slices.Sorted(maps.Keys(x)) {
			path := append(tokens, key)
			if key == "discriminator" {
				if err := checkMapping(x[key], path); err != nil {
					return err
				}
			}
			if key == "$ref" {
				b.refs++
				if b.refs > maxRefs {
					return ErrLimit
				}
				ref, _ := x[key].(string)
				if ref != "" && !strings.HasPrefix(ref, "#") {
					return located(ErrExternal, "external_reference", path...)
				}
				if !strings.HasPrefix(ref, "#/") {
					return located(ErrReference, "reference_syntax", path...)
				}
				if b.invalid == nil && d.reference() {
					b.invalid = b.checkTarget(ctx, ref, d, path)
				}
			}
			if headers != nil && b.invalid == nil {
				folded := strings.ToLower(key)
				if headers[folded] {
					b.invalid = located(ErrInvalid, "duplicate_header", path...)
				}
				headers[folded] = true
			}
			child := d.child(key)
			if alias && d.reference() {
				child = ""
			}
			if err := b.check(ctx, x[key], child, path); err != nil {
				return err
			}
		}
	case []any:
		var names map[string]bool
		if d == "required" {
			names = make(map[string]bool)
		}
		for i, child := range x {
			path := append(tokens, strconv.Itoa(i))
			if names != nil && b.invalid == nil {
				if name, ok := child.(string); ok {
					if names[name] {
						b.invalid = located(ErrInvalid, "duplicate_required", path...)
					}
					names[name] = true
				}
			}
			if err := b.check(ctx, child, d.child(""), path); err != nil {
				return err
			}
		}
	}
	return nil
}

// The loader may follow slash-containing discriminator mappings. Restrict
// them to local fragments or bare component names before invoking it.
func checkMapping(value any, path []string) error {
	d, _ := value.(map[string]any)
	mapping, _ := d["mapping"].(map[string]any)
	for _, key := range slices.Sorted(maps.Keys(mapping)) {
		target, ok := mapping[key].(string)
		if !ok {
			continue
		}
		if strings.HasPrefix(target, "#/") {
			fragment, err := url.PathUnescape(target[1:])
			if err != nil || !jsontext.Pointer(fragment).IsValid() {
				return located(ErrReference, "reference_syntax", append(path, "mapping", key)...)
			}
			continue
		}
		if strings.ContainsAny(target, "/\\:?#") {
			return located(ErrExternal, "external_reference", append(path, "mapping", key)...)
		}
	}
	return nil
}
