package specification

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func rejectedImport(t *testing.T, src string, kind error, code string) error {
	t.Helper()
	doc, err := (Parser{}).Parse(t.Context(), []byte(src))
	if !reflect.DeepEqual(doc, Document{}) || !errors.Is(err, kind) {
		t.Fatalf("expected zero document and %v, got %v", kind, err)
	}
	wrapped := fmt.Errorf("import: %w", err)
	d, ok := ImportFailure(wrapped)
	if !ok || d.Code != code || d.Message != err.Error() || strings.Contains(fmt.Sprintf("%v %+v %#v %#v", err, err, err, d), "PRIVATE") {
		t.Fatalf("unsafe or unexpected import diagnostic, want %s, got %s", code, d.Code)
	}
	d.Code = "changed"
	if again, _ := ImportFailure(err); again.Code != code {
		t.Fatal("shared diagnostic")
	}
	return wrapped
}

func TestImportSyntax(t *testing.T) {
	for _, tc := range []struct {
		input  string
		offset int64
	}{
		{"{", 1}, {`[1,]`, 2}, {`{]`, 1}, {`[1 2]`, 3}, {`{} {}`, 3}, {`{"a":1,"a":2}`, 7}, {"{\"雪\":1,\r\n\"a\":}", 15},
	} {
		err := rejectedImport(t, tc.input, ErrSyntax, "json_syntax")
		d, _ := ImportFailure(err)
		if _, ok := SourcePointer(err); ok || !d.HasByteOffset || d.ByteOffset != tc.offset || d.Line != 0 {
			t.Fatal(d)
		}
	}
	for _, tc := range []struct {
		input        string
		line, column int
	}{
		{"a: [1, 2", 2, 1}, {"a: 雪\r\nb: [}", 2, 5}, {"a: 雪: b", 1, 5}, {"a: 1\r\na: 2", 2, 1}, {"a: 1\n  b: 2", 2, 4}, {"a: \x00", 0, 0}, {"---\n---\n", 2, 1},
	} {
		err := rejectedImport(t, tc.input, ErrSyntax, "yaml_syntax")
		d, _ := ImportFailure(err)
		if _, ok := SourcePointer(err); ok || d.HasByteOffset || d.Line != tc.line || d.Column != tc.column {
			t.Fatal(d)
		}
	}
	d, _ := ImportFailure(rejectedImport(t, "\xff", ErrSyntax, "encoding"))
	if !d.HasByteOffset || d.ByteOffset != 0 {
		t.Fatal(d)
	}
	if _, ok := SourcePointer(rejectedImport(t, "", ErrEmpty, "empty")); ok {
		t.Fatal("fabricated root")
	}
}

func TestImportLocations(t *testing.T) {
	const base = "/components/schemas/A"
	const param = `{"name":"q","in":"query","schema":{}}`
	for _, tc := range []struct {
		name, src, code, pointer string
		kind                     error
	}{
		{"root", "[]", "root", "", ErrInvalid},
		{"missing version", "{}", "version", "", ErrVersion},
		{"version", `{"openapi":"PRIVATE"}`, "version", "/openapi", ErrVersion},
		{"info", strings.Replace(minimal, `"Demo"`, `[]`, 1), "invalid_field", "/info/title", ErrInvalid},
		{"paths", strings.Replace(minimal, `"paths":{}`, `"paths":null`, 1), "invalid_field", "/paths", ErrInvalid},
		{"invalid path", pathsDocument(`"PRIVATE":{}`), "invalid_field", "/paths/PRIVATE", ErrInvalid},
		{"conflicting flags", schemas(`"A":{"properties":{"x":{"readOnly":true,"writeOnly":true}}}`), "read-only-write-only-mutually-exclusive", base + "/properties/x/writeOnly", ErrInvalid},
		{"template", pathsDocument(`"/{id}":{"get":{"responses":{"200":{"description":"ok"}}}}`), "path-parameters-mismatch", "/paths/~1{id}", ErrInvalid},
		{"response link", pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","links":{"L":{"$ref":"#/missing"}}}}}}`), "reference_target", "/paths/~1x/get/responses/200/links/L/$ref", ErrReference},
		{"operation", pathsDocument(`"/x":{"get":null}`), "invalid_field", "/paths/~1x/get", ErrInvalid},
		{"missing responses", pathsDocument(`"/x":{"get":{}}`), "missing_field", "/paths/~1x/get", ErrInvalid},
		{"path parameter", pathsDocument(`"/x":{"parameters":[{"name":"q","in":"PRIVATE","schema":{}}]}`), "invalid_field", "/paths/~1x/parameters/0/in", ErrInvalid},
		{"duplicate parameter", pathsDocument(`"/":{"get":{"parameters":[` + param + "," + param + `],"responses":{"200":{"description":"ok"}}}}`), "duplicate-parameter", "/paths/~1/get/parameters/1", ErrInvalid},
		{"local parameter", pathsDocument(`"/":{"get":{"parameters":[` + param + `,{"in":"query","name":"a","schema":{"nullable":1}}],"responses":{"204":{"description":"ok"}}}}`), "invalid_field", "/paths/~1/get/parameters/1/schema/nullable", ErrInvalid},
		{"header", pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","headers":{"X":{"schema":null}}}}}}`), "invalid_field", "/paths/~1x/get/responses/200/headers/X/schema", ErrInvalid},
		{"request", pathsDocument(`"/x":{"post":{"requestBody":{"content":{"application/json":{"schema":{"allOf":[]}}}},"responses":{"204":{"description":"ok"}}}}`), "invalid_field", "/paths/~1x/post/requestBody/content/application~1json/schema/allOf", ErrInvalid},
		{"response", pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","content":{"text/plain":{"schema":null}}}}}}`), "invalid_field", "/paths/~1x/get/responses/200/content/text~1plain/schema", ErrInvalid},
		{"nested", schemas(`"A":{"properties":{"雪/PRIVATE~":{"items":{"oneOf":[{},{"additionalProperties":null}]}}}}`), "invalid_field", base + "/properties/雪~1PRIVATE~0/items/oneOf/1/additionalProperties", ErrInvalid},
		{"required", schemas(`"A":{"required":["a","a"]}`), "duplicate_required", base + "/required/1", ErrInvalid},
		{"metadata", schemas(`"A":{"discriminator":{"propertyName":"k","mapping":{"x":null}}}`), "invalid_field", base + "/discriminator/mapping/x", ErrInvalid},
		{"multiple", schemas(`"Z":{"type":1},"A":{"title":null,"description":false}`), "invalid_field", base + "/description", ErrInvalid},
		{"reference", schemas(`"A":{"$ref":false}`), "reference_syntax", base + "/$ref", ErrReference},
		{"escape", schemas(`"A":{"$ref":"#/x~2"}`), "reference_syntax", base + "/$ref", ErrReference},
		{"external", schemas(`"A":{"$ref":"https://PRIVATE@example.invalid/?PRIVATE"}`), "external_reference", base + "/$ref", ErrExternal},
		{"chain", schemas(`"A":{"$ref":"#/components/schemas/B"},"B":{"$ref":"#/PRIVATE"}`), "reference_target", "/components/schemas/B/$ref", ErrReference},
		{"shared", schemas(`"A":{"properties":{"z":{"$ref":"#/PRIVATE"},"a~/":{"$ref":"#/PRIVATE"}}}`), "reference_target", base + "/properties/a~0~1/$ref", ErrReference},
		{"wrong type", schemas(`"A":{"$ref":"#/info"}`), "reference_type", base + "/$ref", ErrReference},
		{"cycle", schemas(`"A":{"$ref":"#/components/schemas/A"}`), "reference_cycle", base + "/$ref", ErrReference},
		{"redirect", strings.Replace(extra(`"x-item":{"get":null}`), `"paths":{}`, `"paths":{"/alias":{"$ref":"#/x-item"}}`, 1), "invalid_field", "/x-item/get", ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, src := range []string{tc.src, "---\n" + tc.src, tc.src} {
				err := rejectedImport(t, src, tc.kind, tc.code)
				if p, ok := SourcePointer(err); !ok || p != tc.pointer || !jsontext.Pointer(p).IsValid() {
					t.Fatalf("unexpected pointer %q %t", p, ok)
				}
			}
		})
	}
}

func TestUnusedDeclarations(t *testing.T) {
	for _, tc := range []struct{ group, body, pointer string }{
		{"parameters", `{"name":"q","in":"query","schema":BAD}`, "/schema"},
		{"headers", `{"schema":BAD}`, "/schema"},
		{"requestBodies", `{"content":{"a/b":{"schema":BAD}}}`, "/content/a~1b/schema"},
		{"responses", `{"description":"ok","content":{"a/b":{"schema":BAD}}}`, "/content/a~1b/schema"},
		{"responses", `{"description":"ok","headers":{"X":{"schema":BAD}}}`, "/headers/X/schema"},
	} {
		src := extra(fmt.Sprintf(`"components":{%q:{"C":%s}}`, tc.group, tc.body))
		for _, prefix := range []string{"", "---\n"} {
			invalid := strings.Replace(prefix+src, "BAD", `{"allOf":[]}`, 1)
			err := rejectedImport(t, invalid, ErrInvalid, "invalid_field")
			if p, _ := SourcePointer(err); p != "/components/"+tc.group+"/C"+tc.pointer+"/allOf" {
				t.Fatal(p)
			}
			valid := strings.Replace(prefix+src, "BAD", `{"example":null,"default":null}`, 1)
			doc, err := (Parser{}).Parse(t.Context(), []byte(valid))
			if err != nil || !reflect.DeepEqual(doc.Schemas, SchemaGraph{}) {
				t.Fatal("unused graph changed", err)
			}
		}
	}
}

func TestImportBounds(t *testing.T) {
	const prefix = "/components/schemas/A/properties/"
	for _, delta := range []int{-1, 0, 1} {
		size := maxPointerBytes + delta
		token := strings.Repeat("~/", (size-len(prefix))/4) + strings.Repeat("a", (size-len(prefix))%4)
		err := rejectedImport(t, schemas(fmt.Sprintf(`"A":{"properties":{%q:null}}`, token)), ErrInvalid, "invalid_field")
		p, ok := SourcePointer(err)
		if ok != (delta <= 0) || ok && len(p) != size || !ok && p != "" {
			t.Fatal("pointer limit")
		}
	}
	err := rejectedImport(t, strings.Repeat(" ", DefaultMaxBytes+1), ErrLimit, "limit")
	if _, ok := SourcePointer(err); ok {
		t.Fatal("invented location")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	doc, err := (Parser{}).Parse(&cancelDuringGraph{ctx, cancel, 5}, []byte(minimal))
	if _, ok := ImportFailure(err); ok || !errors.Is(err, context.Canceled) || !reflect.DeepEqual(doc, Document{}) {
		t.Fatal("cancellation")
	}
}

func TestImportReferenceBudget(t *testing.T) {
	for _, delta := range []int{-1, 0, 1} {
		for _, b := range []limits{{hops: maxMetadataItems - 1 + delta}, {lookupBytes: maxMetadataBytes - 3 + delta}} {
			b.root = map[string]any{"x": map[string]any{}}
			err := b.checkTarget(t.Context(), "#/x", "schema", []string{"$ref"})
			if delta > 0 && !errors.Is(err, ErrLimit) || delta <= 0 && err != nil {
				t.Fatal("reference budget", err)
			}
		}
	}
}

func BenchmarkInvalidImport(b *testing.B) {
	data := []byte(schemas(`"A":{"properties":{"a/b~":{"required":[null]}}}`))
	for b.Loop() {
		_, err := (Parser{}).Parse(b.Context(), data)
		if p, ok := SourcePointer(err); !ok || p != "/components/schemas/A/properties/a~1b~0/required/0" {
			b.Fatal("missing pointer")
		}
	}
}

func TestReviewRedirectedSibling(t *testing.T) {
	// A reference sibling is inert until another reference explicitly selects it.
	src := schemas(`"Link":{"$ref":"#/components/schemas/Base","properties":{"hidden":{"required":[]}}},"Base":{}`)
	src = strings.Replace(src, `"schemas":`, `"headers":{"H":{"schema":{"$ref":"#/components/schemas/Link/properties/hidden"}}},"schemas":`, 1)
	for _, input := range []string{src, "---\n" + src} {
		err := rejectedImport(t, input, ErrInvalid, "invalid_field")
		if p, _ := SourcePointer(err); p != "/components/schemas/Link/properties/hidden/required" {
			t.Fatal(p)
		}
	}
}

func TestReviewCallbackReference(t *testing.T) {
	src := extra(`"components":{"callbacks":{"C":{"{$request.body#/url}":{"post":{"responses":{"200":{"$ref":"#/missing"}}}}}}}`)
	for _, input := range []string{src, "---\n" + src} {
		err := rejectedImport(t, input, ErrReference, "reference_target")
		if p, _ := SourcePointer(err); p != "/components/callbacks/C/{$request.body#~1url}/post/responses/200/$ref" {
			t.Fatal(p)
		}
	}
}

func TestReviewUnrelatedError(t *testing.T) {
	for _, err := range []error{nil, errors.New("PRIVATE"), context.DeadlineExceeded} {
		if _, ok := ImportFailure(err); ok {
			t.Fatal("unexpected diagnostic")
		}
		if p, ok := SourcePointer(err); p != "" || ok {
			t.Fatal("unexpected pointer")
		}
	}
}
