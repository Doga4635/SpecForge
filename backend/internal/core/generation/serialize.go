package generation

import (
	"encoding/json"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

type pathValue struct {
	text      string
	site      int
	generated bool
}

// A schema witness may have no safe encoding at this site. Keep a failed
// selection distinct from invalid caller input and from a policy denial.
func encodingProblem(p problem, generated bool) problem {
	if generated && (p == unsafeEncoding || p == unsupportedWire) {
		return witnessGap
	}
	return p
}

func (b *requestBuilder) parameter(param spec.Parameter, v Value, generated bool, paths map[string]pathValue) problem {
	if p := b.charge(1 + len(v.raw)/256); p != "" {
		return p
	}
	if param.In == "header" && !allowedHeader(param.Name) {
		return headerDenied
	}
	raw := string(v.raw)
	switch raw[0] {
	case 'n':
		return encodingProblem(unsupportedWire, generated)
	case '[', '{':
		return unsupportedWire
	case '"':
		if err := json.Unmarshal([]byte(raw), &raw); err != nil {
			return invariant
		}
	}
	switch param.In {
	case "path":
		if raw == "" || strings.ContainsAny(raw, "/\\") {
			return encodingProblem(unsafeEncoding, generated)
		}
		paths[param.Name] = pathValue{raw, b.scope.Site, generated}
	case "query":
		// Count the leading ? or & and the equals sign, including empty values.
		if p := b.reserve(2); p != "" {
			return p
		}
		var name, value strings.Builder
		if p := b.component(&name, param.Name); p != "" {
			return p
		}
		if p := b.component(&value, raw); p != "" {
			return encodingProblem(p, generated)
		}
		b.result.Query = append(b.result.Query, Field{name.String(), value.String()})
	case "header":
		if strings.HasPrefix(raw, " ") || strings.HasSuffix(raw, " ") {
			return encodingProblem(unsafeEncoding, generated)
		}
		for i := range len(raw) {
			if raw[i] < 0x20 || raw[i] > 0x7e {
				return encodingProblem(unsafeEncoding, generated)
			}
		}
		if p := b.reserve(len(param.Name) + len(raw) + 4); p != "" {
			return p
		}
		b.result.Headers = append(b.result.Headers, Field{param.Name, raw})
	default:
		return unsupportedWire
	}
	return ""
}

func alphaNumeric(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

func headerToken(name string) bool {
	for i := range len(name) {
		if !alphaNumeric(name[i]) && !strings.ContainsRune("!#$%&'*+-.^_`|~", rune(name[i])) {
			return false
		}
	}
	return name != ""
}

// Offline preview only. Authentication, routing and framing stay outside
// generation, including names with an X- prefix.
func allowedHeader(name string) bool {
	switch strings.ToLower(name) {
	case "x-trace", "x-trace-id", "x-request-id", "x-correlation-id", "x-client-version":
		return true
	}
	return false
}

func unreserved(c byte) bool { return alphaNumeric(c) || strings.ContainsRune("-._~", rune(c)) }

// Encode a logical URI component exactly once. Percent signs in supplied
// text are data. Reserve the expanded byte count before growing the buffer.
func (b *requestBuilder) component(dst *strings.Builder, text string) problem {
	if p := b.charge(1 + len(text)/256); p != "" {
		return p
	}
	if !utf8.ValidString(text) || strings.IndexFunc(text, unicode.IsControl) >= 0 {
		return unsafeEncoding
	}
	size := len(text)
	for i := range len(text) {
		if !unreserved(text[i]) {
			size += 2
		}
	}
	if p := b.reserve(size); p != "" {
		return p
	}
	const hex = "0123456789ABCDEF"
	for i := range len(text) {
		if i%4096 == 0 && b.ctx.Err() != nil {
			return cancelled
		}
		c := text[i]
		if unreserved(c) {
			dst.WriteByte(c)
		} else {
			dst.WriteByte('%')
			dst.WriteByte(hex[c>>4])
			dst.WriteByte(hex[c&15])
		}
	}
	return ""
}

func (b *requestBuilder) path(values map[string]pathValue) problem {
	if strings.HasPrefix(b.op.Path, "//") {
		return unsafeEncoding
	}
	var out strings.Builder
	// Split only literal separators. Check the assembled segment, including
	// combinations of literal dots and multiple slots, before moving on.
	for segment := range strings.SplitSeq(b.op.Path[1:], "/") {
		b.scope.Site, b.definition = 0, 0
		if p := b.charge(1); p != "" {
			return p
		}
		if p := b.reserve(1); p != "" {
			return p
		}
		out.WriteByte('/')
		start := out.Len()
		generatedSite := 0
		for {
			prefix, rest, open := strings.Cut(segment, "{")
			if !literalPath(prefix) {
				b.scope.Site, b.definition = 0, 0
				return unsafeEncoding
			}
			if p := b.reserve(len(prefix)); p != "" {
				b.scope.Site, b.definition = 0, 0
				return p
			}
			out.WriteString(prefix)
			if !open {
				break
			}
			name, tail, ok := strings.Cut(rest, "}")
			if !ok {
				return invariant
			}
			v, exists := values[name]
			if !exists {
				return missingInput
			}
			b.locate(v.site - 1)
			if v.generated {
				generatedSite = v.site
			}
			if p := b.component(&out, v.text); p != "" {
				return encodingProblem(p, v.generated)
			}
			segment = tail
		}
		part := out.String()[start:]
		if part == "." || part == ".." {
			if generatedSite != 0 {
				b.locate(generatedSite - 1)
				return witnessGap
			}
			return unsafeEncoding
		}
	}
	b.result.Path = out.String()
	return ""
}

// Template literals are already URI syntax. Inspect decoded escapes for
// ambiguity without replacing the original spelling in the output.
func literalPath(s string) bool {
	for i := range len(s) {
		c := s[i]
		if !unreserved(c) && !strings.ContainsRune(":@!$&'()*+,;=%", rune(c)) {
			return false
		}
	}
	if !strings.Contains(s, "%") {
		return true
	}
	decoded, err := url.PathUnescape(s)
	if err != nil || !utf8.ValidString(decoded) || strings.IndexFunc(decoded, unicode.IsControl) >= 0 {
		return false
	}
	return !strings.ContainsAny(decoded, "/\\%") && !strings.Contains(s, "%2E") && !strings.Contains(s, "%2e")
}
