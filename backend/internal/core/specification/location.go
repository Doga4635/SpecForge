package specification

import (
	"encoding/json/jsontext"
	"net/url"
	"strconv"
	"strings"
)

// One-based positions reserve zero for absent dimensions.
type sitePosition struct{ parameter, response, header, media int }

// UsageContext contains untrusted identifiers, for explicit inspection only.
// Fragment addresses an effective operation in a named, normalized view.
type UsageContext struct {
	Method, Path               string
	ParameterIn, ParameterName string
	Status, Header, MediaType  string
	Fragment                   string
}

// Context requires the unchanged Document passed to Analyze. Never log or
// render the returned identifiers without redaction and output escaping.
func (s Site) Context(d Document) (UsageContext, error) {
	if s.Operation < 0 || s.Operation >= len(d.Operations) {
		return UsageContext{}, ErrGraph
	}
	op := d.Operations[s.Operation]
	pos := s.position
	target := RequestGeneration
	location := "/requestBody"
	var schema *Schema
	var media []MediaType
	var required bool
	c := UsageContext{Method: op.Method, Path: op.Path}
	if len(op.Method) > maxPointerBytes {
		return UsageContext{}, ErrLimit
	}
	tokens := []string{"paths", op.Path, strings.ToLower(op.Method)}
	switch {
	case pos.parameter > 0:
		if pos.parameter > len(op.Parameters) {
			return UsageContext{}, ErrGraph
		}
		param := op.Parameters[pos.parameter-1]
		c.ParameterIn, c.ParameterName = param.In, param.Name
		index := strconv.Itoa(pos.parameter - 1)
		location = "/parameters/" + index
		tokens = append(tokens, "parameters", index)
		schema, media, required = param.Schema, param.Content, param.Required
	case pos.response > 0:
		if pos.response > len(op.Responses) {
			return UsageContext{}, ErrGraph
		}
		target = ResponseValidation
		r := op.Responses[pos.response-1]
		c.Status = r.Key
		location = "/responses/" + strconv.Itoa(pos.response-1)
		tokens = append(tokens, "responses", r.Key)
		media = r.Content
		if pos.header > 0 {
			if pos.header > len(r.Headers) {
				return UsageContext{}, ErrGraph
			}
			h := r.Headers[pos.header-1]
			c.Header = h.Name
			location += "/headers/" + strconv.Itoa(pos.header-1)
			tokens = append(tokens, "headers", h.Name)
			schema, media, required = h.Schema, h.Content, h.Required
		} else if pos.media == 0 && !strings.HasSuffix(r.Key, "XX") {
			return UsageContext{}, ErrGraph
		}
	default:
		if op.RequestBody == nil {
			return UsageContext{}, ErrGraph
		}
		tokens = append(tokens, "requestBody")
		media, required = op.RequestBody.Content, op.RequestBody.Required
	}
	if pos.media > 0 {
		if pos.media > len(media) || schema != nil {
			return UsageContext{}, ErrGraph
		}
		m := media[pos.media-1]
		c.MediaType, schema = m.Name, m.Schema
		location += "/content/" + strconv.Itoa(pos.media-1)
		tokens = append(tokens, "content", m.Name)
	} else if len(media) > 0 && (pos.header != 0 || pos.response == 0) {
		return UsageContext{}, ErrGraph
	}
	if s.Location != location || s.Target != target || s.Required != required || (schema == nil) != (s.ID == 0) {
		return UsageContext{}, ErrGraph
	}
	if schema != nil {
		if schema.ID != s.ID || s.ID < 1 || int(s.ID) > len(d.Schemas.Nodes) || d.Schemas.Nodes[s.ID-1].ID != s.ID {
			return UsageContext{}, ErrGraph
		}
		tokens = append(tokens, "schema")
	}
	// A media name without a schema may never have been used in a
	// source lookup. Bound each token before escaping or copying it.
	p, ok := boundedPointer(tokens)
	if !ok {
		return UsageContext{}, ErrLimit
	}
	c.Fragment = (&url.URL{Fragment: string(p)}).String()
	return c, nil
}

func boundedPointer(tokens []string) (jsontext.Pointer, bool) {
	var p jsontext.Pointer
	for _, token := range tokens {
		remaining := maxPointerBytes - len(p) - 1
		if len(token) > remaining || len(token)+strings.Count(token, "/")+strings.Count(token, "~") > remaining {
			return "", false
		}
		p = p.AppendToken(token)
	}
	return p, true
}
