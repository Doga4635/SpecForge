package specification

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

func fixture(tb testing.TB, name string) []byte {
	tb.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		tb.Fatal(err)
	}
	return data
}

func FuzzSpecification(f *testing.F) {
	for _, name := range []string{"catalog.json", "catalog.yaml", "operations.json", "operations.yaml", "schemas.json", "schemas.yaml"} {
		f.Add(fixture(f, name))
	}
	for _, src := range []string{
		"a: 雪\r\nb: [}", "{\"雪\":}", "a: 1\na: 2",
		schemas(`"N":{"properties":{"PRIVATE~/":{"$ref":"#/missing"}}}`),
		extra(`"components":{"headers":{"H":{"schema":{"required":[]}}}}`),
		schemas(`"N":{"required":[null]}`), schemas(`"N":{"allOf":[]}`),
		extra(`"components":{"callbacks":{"C":{"expr":{"post":{"responses":{"200":{"$ref":"#/missing"}}}}}}}`),
		minimal, "", "{", "openapi: 3.0.4\nx: &x [*x]", "openapi: 3.0.4\n---\npaths: {}",
		strings.Replace(minimal, "3.0.4", "3.1.0", 1), extra(`"open\u0061pi":"3.0.4"`),
		schemas(`"N":{"$ref":"file:///PRIVATE"}`),
		schemas(`"N":{"discriminator":{"propertyName":"kind","mapping":{"x":"https://example.invalid/PRIVATE"}}}`),
		schemas(`"N":{"$ref":"#/components/schemas/%ZZ"}`),
		schemas(`"N":{"type":"array","items":{"$ref":"#/components/schemas/N"}}`),
		schemas(`"N":{"minimum":-9223372036854775809,"example":[1e0,1.0,1],"multipleOf":1e-400}`),
		schemas(`"N":{"type":"object","properties":{"雪/~":{"type":"string","pattern":"["}}}`),
	} {
		f.Add([]byte(src))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > DefaultMaxBytes {
			return
		}
		ctx := t.Context()
		original := bytes.Clone(data)
		d, err := (Parser{}).Parse(ctx, data)
		if !bytes.Equal(data, original) {
			t.Fatal("parser modified input")
		}
		again, repeatErr := (Parser{}).Parse(ctx, data)
		if !bytes.Equal(data, original) || !reflect.DeepEqual(d, again) || (err == nil) != (repeatErr == nil) {
			t.Fatal("inconsistent parse")
		}
		if err != nil {
			diag, ok := ImportFailure(err)
			repeated, againOK := ImportFailure(repeatErr)
			p, has := SourcePointer(err)
			q, repeatHas := SourcePointer(repeatErr)
			if !ok || !againOK || diag != repeated || p != q || has != repeatHas || diag.Code == "internal" {
				t.Fatal("unstable diagnostic or recovered panic")
			}
			if len(p) > maxPointerBytes || !has && p != "" || !jsontext.Pointer(p).IsValid() ||
				diag.Code == "" || len(diag.Code) > 128 || len(diag.Message) > 256 || strings.Contains(fmt.Sprint(diag), "PRIVATE") ||
				diag.ByteOffset < 0 || diag.ByteOffset > int64(len(data)) ||
				diag.Line < 0 || diag.Column < 0 || diag.Line > DefaultMaxBytes+1 || diag.Column > DefaultMaxBytes+1 {
				t.Fatal("invalid diagnostic")
			}
			if !reflect.DeepEqual(d, Document{}) || strings.Contains(err.Error(), "PRIVATE") || strings.Contains(repeatErr.Error(), "PRIVATE") {
				t.Fatal("unsafe failure")
			}
			for _, kind := range []error{ErrEmpty, ErrLimit, ErrSyntax, ErrVersion, ErrInvalid, ErrExternal, ErrReference} {
				if errors.Is(err, kind) && errors.Is(repeatErr, kind) {
					return
				}
			}
			t.Fatal("unexpected parser error category")
		}
		checkGraph(t, d)
		a, err := Analyze(ctx, d)
		if !reflect.DeepEqual(d, again) {
			t.Fatal("analysis modified document")
		}
		repeated, secondErr := Analyze(ctx, again)
		if !reflect.DeepEqual(a, repeated) || (err == nil) != (secondErr == nil) {
			t.Fatal("inconsistent analysis")
		}
		if err != nil {
			if !errors.Is(err, ErrLimit) || !errors.Is(secondErr, ErrLimit) || !reflect.DeepEqual(a, Analysis{}) {
				t.Fatal("unexpected analysis failure")
			}
			return
		}
		if len(a.Operations) != len(d.Operations) || len(a.Capabilities.Schemas) != len(d.Schemas.Nodes) {
			t.Fatal("inconsistent analysis")
		}
		for i, op := range a.Operations {
			if op.Operation != i || len(op.Responses) != len(d.Operations[i].Responses) {
				t.Fatal("inventory mismatch")
			}
			for _, site := range op.Sites {
				if site.Operation != i || site.Eligibility < site.Level {
					t.Fatal("weakened site")
				}
				if _, err := site.Context(d); err != nil && !errors.Is(err, ErrLimit) {
					t.Fatal("missing context")
				}
			}
		}
	})
}

// Keep the graph reachable while mutating tokens, link identity and direction.
// Build the normalized input directly so parser rejection cannot mask defects.
func FuzzSchemaUsage(f *testing.F) {
	for _, seed := range []string{"", "/a~b", "%2F{雪}", "\x00#?", "x~1/y~0", "PRIVATE"} {
		f.Add(seed, int8(1), true)
	}
	// Escaped path bytes count before URI encoding, including the leading slash.
	const overhead = len("/paths/~1/post/requestBody/content/application~1json/schema")
	for _, delta := range []int{-1, 0, 1} {
		f.Add("/~%雪"+strings.Repeat("a", maxPointerBytes-overhead-8+delta), int8(2), true)
	}
	f.Add("wrong", int8(-1), false)
	f.Add("zero", int8(0), true)
	f.Add("shared", int8(2), false)
	f.Fuzz(func(t *testing.T, token string, id int8, request bool) {
		if len(token) > maxPointerBytes || !utf8.ValidString(token) {
			return
		}
		root := Schema{ID: 1}
		media := []MediaType{{Name: "application/json", Schema: &root}}
		op := Operation{Path: "/" + token, Method: "POST"}
		if request {
			op.RequestBody = &RequestBody{Required: true, Content: media}
		} else {
			op.Responses = []Response{{Key: "200", Headers: []Header{{Name: token, Content: media}}}}
		}
		d := Document{Operations: []Operation{op}, Schemas: SchemaGraph{Nodes: []SchemaNode{
			{ID: 1, Type: new("object"), Properties: []NamedSchema{{Name: token, Schema: Schema{ID: SchemaID(id)}}, {Name: "other", Schema: Schema{ID: 2}}}},
			{ID: 2, Type: new("string"), Pattern: &token},
		}}}
		if id < 1 || id > 2 {
			rejectReview(t, t.Context(), d, ErrGraph, "")
			return
		}
		a := analyze(t, d)
		site := a.Operations[0].Sites[0]
		if site.Level != Unsupported || site.Eligibility != Unsupported || strings.Contains(fmt.Sprint(a), "PRIVATE") {
			t.Fatal("lost restriction or leaked metadata")
		}
		count := 0
		for _, item := range site.Diagnostics {
			if item.ID == 2 && item.Feature == "pattern" {
				count++
			}
		}
		if count != 1 {
			t.Fatal("incorrect deduplication")
		}
		escape := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "~", "~0"), "/", "~1") }
		want := "/paths/" + escape(op.Path) + "/post/"
		if request {
			want += "requestBody"
		} else {
			want += "responses/200/headers/" + escape(token)
		}
		want += "/content/application~1json/schema"
		c, err := site.Context(d)
		if len(want) > maxPointerBytes {
			if !errors.Is(err, ErrLimit) || c != (UsageContext{}) {
				t.Fatal("pointer limit")
			}
			return
		}
		u, e := url.Parse(c.Fragment)
		if err != nil || e != nil || u.Fragment != want || c.Path != op.Path || c.MediaType != media[0].Name || (!request && c.Header != token) {
			t.Fatal("usage fragment failed round trip")
		}
	})
}
