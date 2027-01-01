package specification

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"net/url"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-openapi/jsonpointer"
)

// kin-openapi copies a Path Item target in one hop. Follow only its aliases
// in the checked source so resolution cannot depend on path visitation order.
// Leave typed resolution and validation of the final target to the loader.
func preparePathRefs(ctx context.Context, root map[string]any, paths *openapi3.Paths) (map[string]string, error) {
	original := make(map[string]string)
	raw := root["paths"].(map[string]any)
	for _, path := range paths.Keys() {
		item := paths.Value(path)
		if item == nil || item.Ref == "" {
			continue
		}
		original[path] = item.Ref
		source, _ := raw[path].(map[string]any)
		seen := make(map[string]bool)
		for {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			ref, ok := source["$ref"].(string)
			if !ok {
				if err := checkPathItem(source); err != nil {
					return nil, err
				}
				break
			}
			if len(source) != 1 {
				return nil, fmt.Errorf("%w: path item references cannot have siblings", ErrInvalid)
			}
			if seen[ref] || !strings.HasPrefix(ref, "#/") {
				return nil, ErrReference
			}
			seen[ref] = true
			fragment, err := url.PathUnescape(ref[1:])
			if err != nil || !jsontext.Pointer(fragment).IsValid() {
				return nil, ErrReference
			}
			pointer, err := jsonpointer.New(fragment)
			if err != nil {
				return nil, ErrReference
			}
			target, _, err := pointer.Get(root)
			source, ok = target.(map[string]any)
			if err != nil || !ok {
				return nil, ErrReference
			}
			item.Ref = ref
		}
	}
	return original, nil
}

// Compare literal template names. The library also recognizes router-specific
// decorations such as {id:pattern} for a parameter named id.
func checkTemplate(path string, params []Parameter) error {
	invalid := fmt.Errorf("%w: check path template and path parameter names", ErrInvalid)
	names := make(map[string]bool)
	for {
		prefix, rest, open := strings.Cut(path, "{")
		if strings.Contains(prefix, "}") {
			return invalid
		}
		if !open {
			break
		}
		name, tail, closed := strings.Cut(rest, "}")
		if !closed || name == "" || strings.ContainsAny(name, "{/") {
			return invalid
		}
		names[name] = true
		path = tail
	}
	for _, p := range params {
		if p.In == "path" {
			if !names[p.Name] {
				return invalid
			}
			delete(names, p.Name)
		}
	}
	if len(names) > 0 {
		return invalid
	}
	return nil
}
