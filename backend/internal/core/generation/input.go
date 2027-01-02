// Package generation defines offline test planning contracts. It neither
// authorizes nor executes requests.
package generation

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

// Mirror the normalized inventory and located finding ceilings. Analysis
// counts usage records but does not visit paths without operations.
const (
	maxRecords  = 20_000
	maxFindings = 8192
)

var (
	ErrInput = errors.New("inconsistent normalized generation input")
	version  = regexp.MustCompile(`^3\.0\.(0|[1-9][0-9]*)$`)
	status   = regexp.MustCompile(`^(default|[1-5]([0-9]{2}|XX))$`)
)

// Prepare accepts only the unchanged result of a successful Parse. It
// borrows d for this call and returns fresh analysis in inventory order.
// Never combine the result with another document, even of the same shape.
func Prepare(ctx context.Context, d specification.Document) (specification.Analysis, error) {
	if err := ctx.Err(); err != nil {
		return specification.Analysis{}, err
	}
	if len(d.OpenAPI) > specification.DefaultMaxBytes || !version.MatchString(d.OpenAPI) || d.Title == "" || d.Version == "" {
		return specification.Analysis{}, ErrInput
	}
	a, err := specification.Analyze(ctx, d)
	if err != nil {
		if errors.Is(err, specification.ErrGraph) {
			return specification.Analysis{}, fmt.Errorf("%w: %w", ErrInput, err)
		}
		return specification.Analysis{}, err
	}
	if err := inventory(ctx, d); err != nil {
		return specification.Analysis{}, err
	}
	return a, nil
}

// Analyze bounds the operation, parameter, header and media counts. Check
// the ordered identities needed by generation in a linear merge with Paths.
func inventory(ctx context.Context, d specification.Document) error {
	if len(d.Paths) > maxRecords {
		return ErrLimit
	}
	next := 0
	for i, path := range d.Paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !validPath(path) || i > 0 && path <= d.Paths[i-1] {
			return ErrInput
		}
		previous := ""
		for next < len(d.Operations) && d.Operations[next].Path == path {
			if err := ctx.Err(); err != nil {
				return err
			}
			op := d.Operations[next]
			if !validMethod(op.Method) || op.Method <= previous || !validOperation(op) {
				return ErrInput
			}
			previous = op.Method
			next++
		}
	}
	if next != len(d.Operations) {
		return ErrInput
	}
	return ctx.Err()
}

func validMethod(method string) bool {
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE":
		return true
	}
	return false
}

func validPath(path string) bool {
	return len(path) <= specification.DefaultMaxBytes && strings.HasPrefix(path, "/") && utf8.ValidString(path)
}

// Check literal template slots against effective declarations. A nil slots
// map checks syntax only for standalone output metadata. Reuse of a name
// in the same template still corresponds to a single parameter.
func validTemplate(path string, slots map[string]bool) bool {
	remaining := len(slots)
	for {
		prefix, rest, open := strings.Cut(path, "{")
		if strings.Contains(prefix, "}") {
			return false
		}
		if !open {
			return remaining == 0
		}
		name, tail, closed := strings.Cut(rest, "}")
		if !closed || name == "" || strings.ContainsAny(name, "{/") {
			return false
		}
		if slots != nil {
			seen, declared := slots[name]
			if !declared {
				return false
			}
			if !seen {
				slots[name] = true
				remaining--
			}
		}
		path = tail
	}
}

func validOperation(op specification.Operation) bool {
	slots := make(map[string]bool)
	var in, name string
	for _, p := range op.Parameters {
		switch p.In {
		case "path":
			if !p.Required {
				return false
			}
			slots[p.Name] = false
		case "query", "header", "cookie":
		default:
			return false
		}
		if p.In < in || p.Name == "" || p.In == in && p.Name <= name || !representation(p.Schema, p.Content) {
			return false
		}
		in, name = p.In, p.Name
	}
	if !validTemplate(op.Path, slots) {
		return false
	}
	if op.RequestBody != nil && !orderedMedia(op.RequestBody.Content) {
		return false
	}
	key := ""
	for _, r := range op.Responses {
		if r.Key <= key || !status.MatchString(r.Key) || !orderedMedia(r.Content) {
			return false
		}
		key = r.Key
		header := ""
		seen := make(map[string]bool)
		remaining := maxBytes
		for _, h := range r.Headers {
			if len(h.Name) > remaining || h.Name <= header || !representation(h.Schema, h.Content) {
				return false
			}
			remaining -= len(h.Name)
			folded := strings.ToLower(h.Name)
			if seen[folded] {
				return false
			}
			seen[folded] = true
			header = h.Name
		}
	}
	return key != ""
}

func representation(schema *specification.Schema, content []specification.MediaType) bool {
	if schema != nil {
		return len(content) == 0
	}
	return len(content) == 1 && orderedMedia(content)
}

func orderedMedia(media []specification.MediaType) bool {
	previous := ""
	for _, m := range media {
		if m.Name <= previous {
			return false
		}
		previous = m.Name
	}
	return true
}
