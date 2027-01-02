package specification

import (
	"context"
	"encoding/json/jsontext"
	"net/url"
	"slices"
	"strings"
)

// Follow only reference-only chains. Concrete schemas terminate this lookup,
// including recursive schemas. Never expand children here.
func (b *limits) checkTarget(ctx context.Context, ref string, d declaration, path []string) error {
	var seen map[string]bool
	for hops := 0; ; hops++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		b.hops++
		b.lookupBytes += len(ref)
		if b.hops > maxMetadataItems || b.lookupBytes > maxMetadataBytes || hops >= maxRefs || hops >= maxSchemaDepth && d != "path" {
			return ErrLimit
		}
		if !strings.HasPrefix(ref, "#/") {
			return located(ErrReference, "reference_syntax", path...)
		}
		fragment, err := url.PathUnescape(ref[1:])
		p := jsontext.Pointer(fragment)
		if err != nil || !p.IsValid() {
			return located(ErrReference, "reference_syntax", path...)
		}
		if len(p) > maxPointerBytes {
			return ErrLimit
		}
		role := declaration("document")
		target, err := lookupSource(b.root, p, &role)
		if err != nil {
			return located(ErrReference, "reference_target", path...)
		}
		if role != "" && role != d {
			return located(ErrReference, "reference_type", path...)
		}
		next, alias := target["$ref"].(string)
		if !alias {
			if role == "" {
				// An extension can become active through a reference. Inspect its
				// contents once per role after the complete literal preflight.
				key := indirectTarget{p, d}
				if b.seen == nil {
					b.seen = make(map[indirectTarget]bool)
				}
				if !b.seen[key] {
					b.indirect = append(b.indirect, key)
					b.seen[key] = true
				}
			}
			return nil
		}
		if d == "path" && len(target) != 1 {
			return located(ErrInvalid, "reference_siblings", append(slices.Collect(p.Tokens()), "$ref")...)
		}
		if seen == nil {
			seen = make(map[string]bool)
		}
		if seen[fragment] {
			return located(ErrReference, "reference_cycle", path...)
		}
		seen[fragment] = true
		path = append(slices.Collect(p.Tokens()), "$ref")
		ref = next
	}
}

// Reuse source ceilings independently for redirected subtrees. The queue
// prevents recursion through references and grows only at literal uses.
func (b *limits) checkIndirect(ctx context.Context) error {
	if len(b.indirect) == 0 {
		return nil
	}
	literalRefs := b.refs
	defer func() { b.refs = literalRefs }()
	b.nodes, b.refs = 0, 0
	for i := 0; i < len(b.indirect); i++ {
		target := b.indirect[i]
		obj, err := sourceObject(b.root, target.p)
		if err != nil {
			return err
		}
		if err := b.check(ctx, obj, target.kind, slices.Collect(target.p.Tokens())); err != nil {
			return err
		}
		if b.invalid != nil {
			return b.invalid
		}
	}
	return nil
}
