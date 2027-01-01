// Package specification validates in-memory OpenAPI documents and extracts metadata.
package specification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

const DefaultMaxBytes = 1 << 20

// Parser accepts a lower per-document byte ceiling. Zero uses DefaultMaxBytes.
type Parser struct{ MaxBytes int }

type Document struct {
	OpenAPI, Title, Version, Description string
	Paths                                []string
	Operations                           []Operation
}

type Operation struct {
	Path, Method, ID, Summary string
}

var (
	ErrEmpty     = errors.New("provide a non-empty OpenAPI document")
	ErrLimit     = errors.New("reduce document size, nesting, node count or references")
	ErrSyntax    = errors.New("expected one JSON or YAML document with unique keys and no aliases or custom tags")
	ErrVersion   = errors.New("declare openapi as a 3.0.x version string without swagger")
	ErrInvalid   = errors.New("invalid OpenAPI specification")
	ErrExternal  = errors.New("external references are prohibited, use an internal JSON Pointer")
	ErrReference = errors.New("check internal JSON Pointer targets and reference types")
)

var supportedVersion = regexp.MustCompile(`^3\.0\.(0|[1-9][0-9]*)$`)

// Parse performs synchronous work. Cancellation is checked between library calls.
func (p Parser) Parse(ctx context.Context, data []byte) (Document, error) {
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	limit := p.MaxBytes
	if limit == 0 {
		limit = DefaultMaxBytes
	}
	if limit < 0 || limit > DefaultMaxBytes {
		return Document{}, fmt.Errorf("%w: MaxBytes must be between 0 and %d", ErrLimit, DefaultMaxBytes)
	}
	if len(data) > limit {
		return Document{}, fmt.Errorf("%w: maximum %d bytes", ErrLimit, limit)
	}
	doc, err := parse(ctx, data)
	if ctx.Err() != nil {
		return Document{}, ctx.Err()
	}
	return doc, err
}

func parse(ctx context.Context, data []byte) (result Document, err error) {
	// Never propagate third-party panic values or diagnostics containing input.
	defer func() {
		if recover() != nil {
			result = Document{}
			err = ErrInvalid
		}
	}()
	root, encoded, err := decode(data)
	if err != nil {
		return Document{}, err
	}
	version, _ := root["openapi"].(string)
	if _, swagger := root["swagger"]; swagger || !supportedVersion.MatchString(version) {
		return Document{}, ErrVersion
	}
	var budget limits
	if err := budget.check(ctx, root, 1); err != nil {
		return Document{}, err
	}
	if err := checkPaths(root["paths"]); err != nil {
		return Document{}, err
	}
	var spec openapi3.T
	if err := json.Unmarshal(encoded, &spec); err != nil {
		return Document{}, fmt.Errorf("%w: check field types", ErrInvalid)
	}
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	loader := offlineLoader(ctx)
	if err := loader.ResolveRefsIn(&spec, nil); err != nil {
		if errors.Is(err, ErrExternal) {
			return Document{}, ErrExternal
		}
		if budget.refs == 0 {
			return Document{}, ErrInvalid
		}
		return Document{}, ErrReference
	}
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	// Validate structure without evaluating example data or compiling user patterns.
	if err := spec.Validate(ctx,
		openapi3.DisableExamplesValidation(),
		openapi3.DisableSchemaDefaultsValidation(),
		openapi3.DisableSchemaPatternValidation(),
	); err != nil {
		var coded openapi3.CodedError
		if errors.As(err, &coded) {
			return Document{}, fmt.Errorf("%w: %s", ErrInvalid, coded.Code())
		}
		return Document{}, fmt.Errorf("%w: check info, paths, operations and components", ErrInvalid)
	}
	return metadata(&spec), nil
}

func offlineLoader(ctx context.Context) *openapi3.Loader {
	loader := openapi3.NewLoader()
	loader.Context = ctx
	// A custom reader owns the entire access policy, even with external refs disabled.
	loader.ReadFromURIFunc = func(*openapi3.Loader, *url.URL) ([]byte, error) { return nil, ErrExternal }
	return loader
}

// kin-openapi accepts CONNECT and treats null operations as absent.
func checkPaths(raw any) error {
	paths, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("%w: paths must be an object", ErrInvalid)
	}
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		if len(path) == 0 || path[0] != '/' {
			continue
		}
		item, ok := paths[path].(map[string]any)
		if !ok {
			return fmt.Errorf("%w: expected a path item object", ErrInvalid)
		}
		for _, method := range slices.Sorted(maps.Keys(item)) {
			switch method {
			case "connect":
				return fmt.Errorf("%w: CONNECT is unavailable in OpenAPI 3.0", ErrInvalid)
			case "get", "put", "post", "delete", "options", "head", "patch", "trace":
				if item[method] == nil {
					return fmt.Errorf("%w: expected an operation object", ErrInvalid)
				}
			}
		}
	}
	return nil
}

func metadata(spec *openapi3.T) Document {
	paths := spec.Paths.Map()
	d := Document{
		OpenAPI:     spec.OpenAPI,
		Title:       spec.Info.Title,
		Version:     spec.Info.Version,
		Description: spec.Info.Description,
		Paths:       slices.Sorted(maps.Keys(paths)),
	}
	for _, path := range d.Paths {
		ops := paths[path].Operations()
		for _, method := range slices.Sorted(maps.Keys(ops)) {
			op := ops[method]
			d.Operations = append(d.Operations, Operation{Path: path, Method: method, ID: op.OperationID, Summary: op.Summary})
		}
	}
	return d
}
