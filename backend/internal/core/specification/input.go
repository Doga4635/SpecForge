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
		return nil, nil, ErrSyntax
	}
	var value any
	if trimmed[0] == '{' || trimmed[0] == '[' {
		// Never reinterpret malformed JSON as more permissive flow YAML.
		if !jsontext.Value(data).IsValid() {
			return nil, nil, ErrSyntax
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
		return nil, nil, fmt.Errorf("%w: expected an object", ErrInvalid)
	}
	return root, data, nil
}

func decodeYAML(data []byte) (any, error) {
	plugin := loaderlimits.New(loaderlimits.DepthValue(maxDepth))
	loader, err := yaml.NewLoader(bytes.NewReader(data), yaml.WithPlugin(plugin))
	if err != nil {
		return nil, ErrSyntax
	}
	var doc, extra yaml.Node
	if err := loader.Load(&doc); errors.Is(err, io.EOF) {
		return nil, ErrEmpty
	} else if err != nil || len(doc.Content) != 1 {
		return nil, ErrSyntax
	}
	if !errors.Is(loader.Load(&extra), io.EOF) {
		return nil, ErrSyntax
	}
	return yamlValue(doc.Content[0], 1)
}

// Convert only JSON-compatible nodes. Never decode an alias or apply YAML merges.
func yamlValue(n *yaml.Node, depth int) (any, error) {
	if depth > maxDepth {
		return nil, ErrLimit
	}
	if n.Style&yaml.TaggedStyle != 0 || n.Anchor != "" {
		return nil, ErrSyntax
	}
	switch n.Kind {
	case yaml.MappingNode:
		obj := make(map[string]any, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			k := n.Content[i]
			// Numeric response codes are common in YAML.
			if k.Kind != yaml.ScalarNode || k.Anchor != "" || k.Style&yaml.TaggedStyle != 0 || (k.ShortTag() != "!!str" && k.ShortTag() != "!!int") {
				return nil, ErrSyntax
			}
			if _, exists := obj[k.Value]; exists {
				return nil, ErrSyntax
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
			return nil, ErrSyntax
		case "!!bool", "!!null":
			var v any
			if err := n.Decode(&v); err == nil {
				return v, nil
			}
		}
	}
	return nil, ErrSyntax
}

type limits struct{ nodes, refs int }

func (b *limits) check(ctx context.Context, v any, depth int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.nodes++
	if depth > maxDepth || b.nodes > maxNodes {
		return ErrLimit
	}
	switch x := v.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(x)) {
			if key == "discriminator" {
				if err := checkMapping(x[key]); err != nil {
					return err
				}
			}
			if key == "$ref" {
				b.refs++
				if b.refs > maxRefs {
					return ErrLimit
				}
				ref, ok := x[key].(string)
				if !ok || ref == "" {
					return ErrReference
				}
				if !strings.HasPrefix(ref, "#") {
					return ErrExternal
				}
				if !strings.HasPrefix(ref, "#/") {
					return ErrReference
				}
			}
			if err := b.check(ctx, x[key], depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range x {
			if err := b.check(ctx, child, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}

// The loader may follow slash-containing discriminator mappings. Restrict
// them to local fragments or bare component names before invoking it.
func checkMapping(value any) error {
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
				return ErrReference
			}
			continue
		}
		if strings.ContainsAny(target, "/\\:?#") {
			return ErrExternal
		}
	}
	return nil
}
