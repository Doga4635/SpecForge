package generation

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

const envelope = `{"openapi":"3.0.3","info":{"title":"T","version":"1"},"paths":{"/x":{"post":{"requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/X"}}}},"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/X"}}}}}}}},"components":{"schemas":{"X":%s%s}}}`
const self = `{"$ref":"#/components/schemas/X"}`
const shared = `{"type":"object","properties":{"a":{"$ref":"#/components/schemas/Y"},"b":{"$ref":"#/components/schemas/Y"}},"required":["a","b"]}`
const extra = `,"Y":{"type":"integer","minimum":42}`

func document(t testing.TB, schema, more string) spec.Document {
	t.Helper()
	d, err := (spec.Parser{}).Parse(t.Context(), []byte(fmt.Sprintf(envelope, schema, more)))
	if err != nil {
		t.Fatal(schema, err)
	}
	return d
}
func session(t testing.TB, d spec.Document, c Config) *Generator {
	t.Helper()
	g, err := NewGenerator(t.Context(), d, c)
	if err != nil {
		t.Fatal(err)
	}
	return g
}
func expect(t testing.TB, c Candidate, status CandidateStatus, want string) {
	t.Helper()
	if c.Status != status || string(c.Value.JSON()) != want {
		t.Fatalf("got %+v, want %s %s", c, status, want)
	}
	if status == Generated {
		if c.Validity != Valid || !json.Valid([]byte(want)) || c.Origin.Site == 0 || c.Use.ID != c.Definition || c.Diagnostic != (Diagnostic{}) {
			t.Fatal(c)
		}
	} else if c.Validity != Unverified || c.Origin != (Origin{}) || c.Reason == "" || c.Diagnostic != (Diagnostic{}) && c.Diagnostic.Validate() != nil {
		t.Fatal(c)
	}
}

func TestGenerate(t *testing.T) {
	for _, tc := range []struct {
		schema string
		status CandidateStatus
		want   string
	}{
		{`{"type":"string","nullable":true,"enum":[null,"x"]}`, Generated, "null"},
		{`{"type":"string","nullable":true,"enum":["a"],"minLength":2}`, Unsatisfiable, ""},
		{`{"type":"integer","minimum":1,"maximum":2,"exclusiveMinimum":true,"exclusiveMaximum":true}`, Unsatisfiable, ""},
		{`{"type":"string","format":"uuid"}`, Generated, `"00000000-0000-4000-8000-000000000000"`},
		{`{"type":"string","format":"date-time"}`, Generated, `"2000-01-01T00:00:00Z"`},
		{`{"type":"object","minProperties":1,"properties":{"a":{"type":"string","minLength":3,"maxLength":2},"b":{"type":"boolean"}}}`, Generated, `{"b":false}`},
		{`{"type":"boolean"}`, Generated, "false"},
		{`{"type":"boolean","enum":[true,false]}`, Generated, "true"},
		{`{"type":"boolean","nullable":true}`, Generated, "null"},
		{`{"type":"boolean","nullable":true,"enum":[false]}`, Generated, "false"},
		{`{"type":"integer"}`, Generated, "0"},
		{`{"type":"integer","minimum":1.01,"maximum":2.01}`, Generated, "2"},
		{`{"type":"integer","minimum":18446744073709551617}`, Generated, "18446744073709551617"},
		{`{"type":"integer","enum":[1.5,2.0,3]}`, Generated, "2.0"},
		{`{"type":"number","minimum":0.12345678901234567890123456789}`, Generated, "0.12345678901234567890123456789"},
		{`{"type":"number","minimum":0,"exclusiveMinimum":true,"enum":[0,1e-400,1]}`, Generated, "1e-400"},
		{`{"type":"number","maximum":-1,"minimum":1}`, Unsatisfiable, ""},
		{`{"type":"integer","enum":[1,2],"minimum":3}`, Unsatisfiable, ""},
		{`{"type":"string","maxLength":0}`, Generated, `""`},
		{`{"type":"string","minLength":3,"maxLength":3}`, Generated, `"aaa"`},
		{`{"type":"string","minLength":3,"maxLength":2}`, Unsatisfiable, ""},
		{`{"type":"string","minLength":1,"maxLength":1,"enum":["ab","🌱","a"]}`, Generated, `"🌱"`},
		{`{"type":"string","format":"date"}`, Generated, `"2000-01-01"`},
		{`{"type":"string","format":"uuid","maxLength":3}`, Inconclusive, ""},
		{`{"type":"array","items":{"type":"integer"}}`, Generated, "[]"},
		{`{"type":"array","minItems":2,"maxItems":2,"items":{"type":"array","minItems":1,"items":{"type":"integer"}}}`, Generated, "[[0],[0]]"},
		{`{"type":"array","minItems":2,"maxItems":1,"items":{"type":"integer"}}`, Unsatisfiable, ""},
		{`{"type":"object"}`, Generated, "{}"},
		{`{"type":"object","minProperties":1}`, Inconclusive, ""},
		{`{"type":"object","minProperties":2,"additionalProperties":false,"properties":{"z":{"type":"object"},"b":{"type":"integer"},"a":{"type":"boolean"}},"required":["z"]}`, Generated, `{"a":false,"z":{}}`},
		{`{"type":"object","maxProperties":0,"properties":{"a":{"type":"integer"}},"required":["a"]}`, Unsatisfiable, ""},
		{`{"type":"array","items":{"type":"integer"},"enum":[[1.2],[2.0]]}`, Generated, "[2.0]"},
		{`{"type":"object","additionalProperties":false,"enum":[{"extra":1},{}]}`, Generated, "{}"},
		{`{"type":"string","pattern":"abc"}`, Unsupported, ""},
		{`{"type":"integer","format":"int64"}`, Unsupported, ""},
		{`{"type":"number","multipleOf":0.1}`, Unsupported, ""},
		{`{"type":"array","uniqueItems":true,"items":{"type":"integer"}}`, Unsupported, ""},
		{`{"type":"object","additionalProperties":{"type":"string"}}`, Unsupported, ""},
		{`{"type":"object","properties":{"ignored":{"type":"string","pattern":"x"}}}`, Unsupported, ""},
		{`{"allOf":[{"type":"integer"}]}`, Unsupported, ""},
	} {
		t.Run(tc.schema, func(t *testing.T) {
			d := document(t, tc.schema, "")
			g := session(t, d, Config{})
			c := g.Generate(t.Context(), 0, 1)
			expect(t, c, tc.status, tc.want)
			if c != g.Generate(t.Context(), 0, 1) {
				t.Fatal("unstable")
			}
		})
	}
}

func TestDirectionAndGraph(t *testing.T) {
	d := document(t, `{"type":"object","required":["r","w"],"properties":{"w":{"type":"integer","writeOnly":true},"r":{"type":"integer","readOnly":true}}}`, "")
	g := session(t, d, Config{})
	expect(t, g.Generate(t.Context(), 0, 1), Generated, `{"w":0}`)
	expect(t, g.Generate(t.Context(), 0, 2), Generated, `{"r":0}`)
	jsonDoc := document(t, shared, extra)
	yaml := `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /x:
    post:
      requestBody:
        content:
          application/json:
            schema: {$ref: '#/components/schemas/X'}
      responses:
        '200':
          description: ok
          content:
            application/json:
              schema: {$ref: '#/components/schemas/X'}
components:
  schemas:
    Y: {type: integer, minimum: 42}
    X:
      type: object
      required: [a, b]
      properties:
        b: {$ref: '#/components/schemas/Y'}
        a: {$ref: '#/components/schemas/Y'}
`
	yd, err := (spec.Parser{}).Parse(t.Context(), []byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	c := session(t, jsonDoc, Config{}).Generate(t.Context(), 0, 1)
	expect(t, c, Generated, `{"a":42,"b":42}`)
	if c != session(t, yd, Config{}).Generate(t.Context(), 0, 1) || !reflect.DeepEqual(jsonDoc, document(t, shared, extra)) {
		t.Fatal("encoding or mutation")
	}
	jsonDoc.Schemas.Nodes[0].ID = 100
	if _, err := NewGenerator(t.Context(), jsonDoc, Config{}); !errors.Is(err, ErrInput) {
		t.Fatal(err)
	}
}

func TestRecursivePolicy(t *testing.T) {
	for _, schema := range []string{
		`{"type":"object","properties":{"next":` + self + `}}`,
		`{"type":"object","required":["next"],"properties":{"next":` + self + `}}`,
		`{"type":"array","items":` + self + `}`,
		`{"type":"array","minItems":1,"nullable":true,"items":` + self + `}`,
		`{"type":"array","items":{"$ref":"#/components/schemas/Y"}}`,
	} {
		d := document(t, schema, `,"Y":{"type":"array","items":`+self+`}`)
		g := session(t, d, Config{})
		for _, site := range []int{1, 2} {
			c := g.Generate(t.Context(), 0, site)
			expect(t, c, Unsupported, "")
			if c.Reason != "recursive_target" || c.Diagnostic.Finding == 0 {
				t.Fatal(c)
			}
		}
	}
}
