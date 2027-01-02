// Package specification validates in-memory OpenAPI documents and extracts metadata.
package specification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

const DefaultMaxBytes = 1 << 20

// Parser accepts a lower per-document byte ceiling. Zero uses DefaultMaxBytes.
type Parser struct{ MaxBytes int }

type Document struct {
	OpenAPI, Title, Version, Description string
	Paths                                []string
	Operations                           []Operation
	Schemas                              SchemaGraph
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
		return Document{}, failure(fmt.Errorf("%w: MaxBytes must be between 0 and %d", ErrLimit, DefaultMaxBytes), "limit")
	}
	if len(data) > limit {
		return Document{}, failure(fmt.Errorf("%w: maximum %d bytes", ErrLimit, limit), "limit")
	}
	doc, err := parse(ctx, data)
	if ctx.Err() != nil {
		return Document{}, ctx.Err()
	}
	if err != nil {
		return Document{}, importResult(err)
	}
	return doc, nil
}

func parse(ctx context.Context, data []byte) (result Document, err error) {
	// Never propagate third-party panic values or diagnostics containing input.
	defer func() {
		if recover() != nil {
			result = Document{}
			err = failure(ErrInvalid, "internal")
		}
	}()
	root, encoded, err := decode(data)
	if err != nil {
		return Document{}, err
	}
	version, _ := root["openapi"].(string)
	if _, swagger := root["swagger"]; swagger {
		return Document{}, located(ErrVersion, "version", "swagger")
	}
	if !supportedVersion.MatchString(version) {
		if _, ok := root["openapi"]; ok {
			return Document{}, located(ErrVersion, "version", "openapi")
		}
		return Document{}, located(ErrVersion, "version")
	}
	budget := limits{root: root}
	if err := budget.check(ctx, root, "document", make([]string, 0, maxDepth+2)); err != nil {
		return Document{}, err
	}
	if budget.invalid != nil {
		return Document{}, budget.invalid
	}
	if err := budget.checkIndirect(ctx); err != nil {
		return Document{}, err
	}
	var spec openapi3.T
	if err := json.Unmarshal(encoded, &spec); err != nil {
		return Document{}, fmt.Errorf("%w: check field types", ErrInvalid)
	}
	if err := ctx.Err(); err != nil {
		return Document{}, err
	}
	pathRefs, err := preparePathRefs(ctx, root, spec.Paths)
	if err != nil {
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
			return Document{}, validationFailure(root, &spec, err, coded.Code())
		}
		return Document{}, validationFailure(root, &spec, err, "structure")
	}
	return normalize(ctx, &spec, pathRefs, root)
}

func offlineLoader(ctx context.Context) *openapi3.Loader {
	loader := openapi3.NewLoader()
	loader.Context = ctx
	// A custom reader owns the entire access policy, even with external refs disabled.
	loader.ReadFromURIFunc = func(*openapi3.Loader, *url.URL) ([]byte, error) { return nil, ErrExternal }
	return loader
}

// Use only structured library context that identifies an existing container.
// Raw validation text may contain values and destinations.
func validationFailure(root map[string]any, spec *openapi3.T, err error, code string) error {
	cause := fmt.Errorf("%w: %s", ErrInvalid, code)
	var component *openapi3.ComponentValidationError
	var path *openapi3.PathValidationError
	var op *openapi3.OperationValidationError
	var mismatch *openapi3.PathParametersError
	var conflict *openapi3.ConflictingPathsError
	var section *openapi3.SectionValidationError
	var duplicate *openapi3.DuplicateOperationIDError
	var duplicateParam *openapi3.DuplicateParameterError
	var tokens []string
	switch {
	case errors.As(err, &component):
		group := map[string]string{"schema": "schemas", "parameter": "parameters", "header": "headers", "response": "responses", "request body": "requestBodies", "link": "links", "example": "examples", "callback": "callbacks", "security scheme": "securitySchemes"}[component.Section]
		tokens = []string{"components", group, component.Name}
	case errors.As(err, &mismatch):
		tokens = []string{"paths", mismatch.Path}
	case errors.As(err, &conflict):
		tokens = []string{"paths", conflict.Path1}
	case errors.As(err, &duplicate):
		method, name, _ := strings.Cut(duplicate.Endpoint2, " ")
		tokens = []string{"paths", name, strings.ToLower(method), "operationId"}
	case errors.As(err, &path):
		tokens = []string{"paths", path.Path}
		item := spec.Paths.Value(path.Path)
		if item == nil {
			return failure(cause, code)
		}
		params := item.Parameters
		if errors.As(err, &op) {
			tokens = append(tokens, strings.ToLower(op.Method))
			operation := item.Operations()[op.Method]
			if operation == nil {
				return failure(cause, code)
			}
			params = operation.Parameters
		}
		if errors.As(err, &duplicateParam) && item.Ref == "" {
			found := false
			for i, param := range params {
				if param != nil && param.Value != nil && param.Value.In == duplicateParam.In && param.Value.Name == duplicateParam.Name {
					if found {
						return located(cause, code, append(tokens, "parameters", strconv.Itoa(i))...)
					}
					found = true
				}
			}
		}
	case errors.As(err, &section):
		if section.Section == "external docs" {
			tokens = []string{"externalDocs"}
		} else {
			tokens = []string{section.Section}
		}
	default:
		return failure(cause, code)
	}
	var v any = root
	for i, k := range tokens {
		obj, _ := v.(map[string]any)
		child, ok := obj[k]
		if !ok {
			if i == 0 {
				return failure(cause, code)
			}
			tokens = tokens[:i]
			break
		}
		v = child
	}
	return located(cause, code, tokens...)
}
