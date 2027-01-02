package specification

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// Track only the source shapes the inventory consumes. Unknown fields and
// arbitrary annotation data still undergo the full security and limit walk.
type declaration string

func (d declaration) child(key string) declaration {
	switch d {
	case "document":
		switch key {
		case "info", "components", "paths":
			return declaration(key)
		}
	case "info":
		switch key {
		case "title", "version":
			return "nonempty"
		case "description":
			return "string"
		}
	case "components":
		switch key {
		case "schemas", "parameters", "headers", "requestBodies", "responses", "examples", "links", "callbacks", "securitySchemes":
			return declaration("components." + key)
		}
	case "paths":
		if strings.HasPrefix(key, "/") {
			return "path"
		}
		if !strings.HasPrefix(key, "x-") {
			return "forbidden"
		}
	case "path":
		switch key {
		case "get", "put", "post", "delete", "options", "head", "patch", "trace":
			return "operation"
		case "parameters":
			return "parameters"
		case "summary", "description":
			return "string"
		case "$ref", "servers":
		default:
			if !strings.HasPrefix(key, "x-") {
				return "forbidden"
			}
		}
	case "operation":
		switch key {
		case "parameters", "requestBody", "responses", "tags", "callbacks":
			return declaration(key)
		case "operationId", "summary", "description":
			return "string"
		case "deprecated":
			return "boolean"
		}
	case "tags":
		return "string"
	case "components.parameters", "parameters":
		return "parameter"
	case "components.headers", "headers":
		return "header"
	case "components.requestBodies":
		return "requestBody"
	case "components.responses":
		return "response"
	case "components.examples", "examples":
		return "example"
	case "components.links", "links":
		return "link"
	case "callback":
		if !strings.HasPrefix(key, "x-") {
			return "path"
		}
	case "components.callbacks", "callbacks":
		return "callback"
	case "components.securitySchemes":
		return "securityScheme"
	case "parameter", "header":
		switch key {
		case "schema", "content", "examples":
			return declaration(key)
		case "name", "in", "style", "description":
			return "string"
		case "required", "explode", "allowReserved", "deprecated", "allowEmptyValue":
			return "boolean"
		}
	case "requestBody", "response":
		switch key {
		case "content":
			return "content"
		case "headers", "links":
			if d == "response" {
				return declaration(key)
			}
		case "description":
			return "string"
		case "required":
			if d == "requestBody" {
				return "boolean"
			}
		}
	case "responses":
		if strings.HasPrefix(key, "x-") {
			return ""
		}
		if !validResponseKey(key) {
			return "forbidden"
		}
		return "response"
	case "content":
		return "media"
	case "media":
		if key == "schema" || key == "examples" {
			return declaration(key)
		}
	case "components.schemas", "properties", "branches":
		return "schema"
	case "schema":
		switch key {
		case "properties", "discriminator", "required", "enum":
			return declaration(key)
		case "items", "not":
			return "schema"
		case "additionalProperties":
			return "additional"
		case "oneOf", "anyOf", "allOf":
			return "branches"
		case "title", "description", "pattern", "format":
			return "string"
		case "type":
			return "schemaType"
		case "nullable", "deprecated", "readOnly", "writeOnly", "uniqueItems", "exclusiveMinimum", "exclusiveMaximum":
			return "boolean"
		case "minimum", "maximum", "multipleOf":
			return "number"
		case "minItems", "maxItems", "minLength", "maxLength", "minProperties", "maxProperties":
			return "count"
		}
	case "discriminator":
		switch key {
		case "propertyName":
			return "string"
		case "mapping":
			return "mapping"
		}
	case "mapping":
		return "nonempty"
	case "required":
		return "string"
	}
	return ""
}

func (d declaration) reference() bool {
	switch d {
	case "path", "schema", "parameter", "header", "requestBody", "response", "example", "link", "callback", "securityScheme":
		return true
	}
	return false
}

// Missing fields point at their existing container. Present fields use their
// original source key or array index, even before typed decoding.
func (d declaration) validate(v any, tokens []string) error {
	var valid bool
	switch d {
	case "":
		return nil
	case "forbidden":
		valid = false
	case "boolean":
		_, valid = v.(bool)
	case "string", "nonempty":
		s, ok := v.(string)
		valid = ok && (d == "string" || s != "")
	case "schemaType":
		switch v {
		case "object", "array", "number", "integer", "string", "boolean":
			valid = true
		}
	case "number", "count":
		if n, ok := v.(json.Number); ok {
			if d == "count" {
				_, err := strconv.ParseUint(string(n), 10, 64)
				valid = err == nil
			} else {
				x, err := n.Float64()
				valid = err == nil && (tokens[len(tokens)-1] != "multipleOf" || x > 0)
			}
		}
	case "branches", "required", "parameters", "tags", "enum":
		list, ok := v.([]any)
		valid = ok && (len(list) > 0 || d != "branches" && d != "required")
	default:
		if obj, ok := v.(map[string]any); ok {
			return d.object(obj, tokens)
		}
	}
	if !valid {
		return located(ErrInvalid, "invalid_field", tokens...)
	}
	return nil
}

func (d declaration) object(obj map[string]any, tokens []string) error {
	if _, ref := obj["$ref"]; ref && d.reference() {
		if d == "path" && len(obj) != 1 {
			return located(ErrInvalid, "reference_siblings", append(tokens, "$ref")...)
		}
		return nil
	}
	var required []string
	switch d {
	case "document":
		required = []string{"info", "paths"}
	case "info":
		required = []string{"title", "version"}
	case "operation":
		required = []string{"responses"}
	case "responses":
		for key := range obj {
			if !strings.HasPrefix(key, "x-") {
				return nil
			}
		}
		return located(ErrInvalid, "missing_response", tokens...)
	case "response":
		required = []string{"description"}
	case "requestBody":
		required = []string{"content"}
	case "schema":
		if obj["readOnly"] == true && obj["writeOnly"] == true {
			return located(ErrInvalid, "read-only-write-only-mutually-exclusive", append(tokens, "writeOnly")...)
		}
		if obj["type"] == "array" {
			required = []string{"items"}
		}
	case "discriminator":
		required = []string{"propertyName"}
	case "parameter", "header":
		if err := checkParameter(d, obj, tokens); err != nil {
			return err
		}
	}
	for _, key := range required {
		if _, ok := obj[key]; !ok {
			return located(ErrInvalid, "missing_field", tokens...)
		}
	}
	return nil
}

func checkParameter(d declaration, obj map[string]any, tokens []string) error {
	invalid := func(key string) error {
		if _, ok := obj[key]; !ok {
			return located(ErrInvalid, "missing_field", tokens...)
		}
		return located(ErrInvalid, "invalid_field", append(tokens, key)...)
	}
	in, _ := obj["in"].(string)
	if d == "parameter" {
		if name, _ := obj["name"].(string); name == "" {
			return invalid("name")
		}
		if !slices.Contains([]string{"path", "query", "header", "cookie"}, in) {
			return invalid("in")
		}
		if in == "path" && obj["required"] != true {
			return invalid("required")
		}
	} else {
		in = "header"
		for _, key := range []string{"name", "in", "allowReserved", "allowEmptyValue"} {
			if _, present := obj[key]; present {
				return invalid(key)
			}
		}
	}
	if style, _ := obj["style"].(string); style != "" {
		switch in {
		case "path":
			if style != "simple" && style != "label" && style != "matrix" {
				return invalid("style")
			}
		case "header":
			if style != "simple" {
				return invalid("style")
			}
		case "cookie":
			if style != "form" {
				return invalid("style")
			}
		case "query":
			if !slices.Contains([]string{"form", "deepObject", "spaceDelimited", "pipeDelimited"}, style) {
				return invalid("style")
			}
			if style == "deepObject" && obj["explode"] == false {
				return invalid("explode")
			}
		}
	}
	schema, hasSchema := obj["schema"]
	content, hasContent := obj["content"]
	if hasSchema && schema == nil {
		return invalid("schema")
	}
	if hasContent {
		media, ok := content.(map[string]any)
		if !ok || len(media) != 1 || hasSchema {
			return invalid("content")
		}
	} else if !hasSchema {
		return located(ErrInvalid, "missing_representation", tokens...)
	}
	return nil
}
