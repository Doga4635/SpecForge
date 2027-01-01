package specification

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func classify(t *testing.T, d Document) Capabilities {
	t.Helper()
	c, err := Classify(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func reasons(s SchemaCapability) []Reason {
	var out []Reason
	for _, f := range s.Findings {
		out = append(out, f.Reason)
	}
	return out
}

func TestCapabilityPolicy(t *testing.T) {
	for _, tc := range []struct {
		schema                 string
		generation, validation Support
		reason                 Reason
	}{
		{`{"type":"boolean"}`, Supported, Supported, "known_type"},
		{`{"type":"object","additionalProperties":false,"properties":{"x":{"type":"number"},"y":{"type":"integer"}},"required":["x"]}`, Supported, Supported, "required_names"},
		{`{"type":"object","required":["x"]}`, Unknown, Supported, "undeclared_required"},
		{`{"type":"object","minProperties":0,"maxProperties":3}`, Limited, Supported, "property_count"},
		{`{"type":"array","items":{"type":"boolean"},"minItems":0,"maxItems":2}`, Limited, Supported, "item_count"},
		{`{"type":"array","items":{},"uniqueItems":true}`, Unsupported, Unsupported, "uniqueness_outside_scope"},
		{`{"type":"object","additionalProperties":{"type":"boolean"}}`, Unsupported, Unsupported, "schema_map"},
		{`{}`, Unknown, Unknown, "unclear_type"},
		{`{"type":"integer","minimum":0,"maximum":9007199254740993,"exclusiveMaximum":true}`, Supported, Supported, "exclusive_bound"},
		{`{"type":"integer","minimum":9223372036854775808}`, Limited, Limited, "exact_arithmetic"},
		{`{"type":"number","minimum":0.1000000000000000001}`, Limited, Limited, "exact_arithmetic"},
		{`{"type":"integer","maximum":1e0}`, Limited, Limited, "exact_arithmetic"},
		{`{"type":"number","multipleOf":0.01}`, Unsupported, Unsupported, "multiple_outside_scope"},
		{`{"type":"boolean","nullable":true}`, Limited, Limited, "conditional_null"},
		{`{"type":"string","enum":["PRIVATE"]}`, Limited, Limited, "enum_selection"},
		{`{"type":"string","example":"PRIVATE"}`, Limited, Supported, "example_hint"},
		{`{"type":"string","default":"PRIVATE"}`, Limited, Supported, "default_hint"},
		{`{"type":"string","minLength":0,"maxLength":5}`, Limited, Supported, "unicode_length"},
		{`{"type":"string","readOnly":true}`, Limited, Supported, "omit_request"},
		{`{"type":"string","writeOnly":true}`, Supported, Limited, "omit_response"},
		{`{"type":"string","format":"uuid"}`, Limited, Limited, "known_format"},
		{`{"type":"string","format":"PRIVATE"}`, Unknown, Unknown, "unknown_format"},
		{`{"type":"string","pattern":"[PRIVATE"}`, Unsupported, Unsupported, "pattern_outside_scope"},
		{`{"type":"object","allOf":[{}],"oneOf":[{}],"anyOf":[{}],"not":{},"discriminator":{"propertyName":"PRIVATE"}}`, Unsupported, Unsupported, "composition_outside_scope"},
	} {
		t.Run(string(tc.reason), func(t *testing.T) {
			d := Document{Schemas: graphFor(t, `"S":`+tc.schema)}
			result := classify(t, d)
			s := result.Schemas[0]
			if s.Overall != (Capability{tc.generation, tc.validation}) || !slices.Contains(reasons(s), tc.reason) || strings.Contains(fmt.Sprint(result), "PRIVATE") {
				t.Fatalf("unexpected classification for %s", tc.reason)
			}
			if tc.reason == "composition_outside_scope" {
				var features []Feature
				for _, f := range s.Findings {
					features = append(features, f.Feature)
				}
				if !slices.Equal(features, []Feature{"type", "allOf", "anyOf", "oneOf", "not", "discriminator"}) {
					t.Fatal(features)
				}
			}
		})
	}
}

func TestCapabilityPropagation(t *testing.T) {
	g := graphFor(t, `"A":{"type":"object","properties":{"left":{"$ref":"#/components/schemas/B"},"right":{"$ref":"#/components/schemas/B"}}},
 "B":{"type":"array","items":{"type":"string","readOnly":true}}`)
	c := classify(t, Document{Schemas: g})
	if !slices.Equal(reasons(c.Schemas[1]), []Reason{"known_type", "item_schema", "shared_target"}) {
		t.Fatal(c)
	}
	for _, s := range c.Schemas {
		if s.Overall != (Capability{Limited, Supported}) {
			t.Fatal(s)
		}
	}
	g.Nodes[2].Format = new("custom")
	if classify(t, Document{Schemas: g}).Schemas[0].Overall != (Capability{Unknown, Unknown}) {
		t.Fatal("hidden unknown")
	}
	g.Nodes[2].Pattern = new("[")
	if classify(t, Document{Schemas: g}).Schemas[0].Overall != (Capability{Unsupported, Unsupported}) {
		t.Fatal("hidden unsupported")
	}
}

func TestCapabilityCycles(t *testing.T) {
	g := graphFor(t, `"A":{"type":"object","properties":{"b":{"$ref":"#/components/schemas/B"},"late":{"type":"string","format":"custom"}}},
 "B":{"type":"array","items":{"$ref":"#/components/schemas/A"}},
 "C":{"type":"array","items":{"$ref":"#/components/schemas/C"}}`)
	d := Document{Schemas: g}
	c := classify(t, d)
	for _, index := range []int{0, 1, 3} {
		want := Capability{Unsupported, Unknown}
		if index == 3 {
			want.Validation = Limited
		}
		if s := c.Schemas[index]; s.Overall != want || !slices.Contains(reasons(s), "recursive_target") {
			t.Fatal(s)
		}
	}
	slices.Reverse(g.Nodes[0].Properties)
	if !reflect.DeepEqual(c, classify(t, d)) {
		t.Fatal("aggregation depends on child order")
	}
}

func TestCapabilityFixtures(t *testing.T) {
	for _, name := range []string{"operations", "schemas"} {
		var first Capabilities
		for _, ext := range []string{"json", "yaml"} {
			data, err := os.ReadFile("testdata/" + name + "." + ext)
			if err != nil {
				t.Fatal(err)
			}
			parse := func() Document {
				d, err := (Parser{}).Parse(t.Context(), data)
				if err != nil {
					t.Fatal(err)
				}
				return d
			}
			d, original := parse(), parse()
			c := classify(t, d)
			if ext == "json" {
				first = c
			} else if !reflect.DeepEqual(c, first) {
				t.Fatal("fixture mismatch")
			}
			second := classify(t, d)
			if !reflect.DeepEqual(c, second) || !reflect.DeepEqual(d, original) {
				t.Fatal("nondeterminism or mutation")
			}
			second.Schemas[0].Findings[0].Explanation = "changed"
			if c.Schemas[0].Findings[0].Explanation == "changed" {
				t.Fatal("shared results")
			}
		}
		if name == "operations" {
			want := []SchemaUse{
				{0, "/parameters/0", 2, RequestGeneration, Supported},
				{0, "/parameters/1", 3, RequestGeneration, Supported},
				{0, "/parameters/2", 4, RequestGeneration, Supported},
				{0, "/responses/0/content/0", 1, ResponseValidation, Limited},
				{0, "/responses/0/content/1", 5, ResponseValidation, Supported},
				{0, "/responses/0/headers/0", 6, ResponseValidation, Supported},
				{0, "/responses/0/headers/1", 7, ResponseValidation, Supported},
				{1, "/parameters/0", 8, RequestGeneration, Supported},
				{1, "/parameters/1", 2, RequestGeneration, Supported},
				{1, "/parameters/2", 3, RequestGeneration, Supported},
				{1, "/parameters/3/content/0", 1, RequestGeneration, Unsupported},
				{1, "/parameters/4", 9, RequestGeneration, Supported},
				{1, "/requestBody/content/0", 1, RequestGeneration, Unsupported},
				{1, "/requestBody/content/1", 0, RequestGeneration, Unknown},
				{1, "/responses/0/content/0", 1, ResponseValidation, Limited},
				{1, "/responses/0/content/1", 5, ResponseValidation, Supported},
				{1, "/responses/0/headers/0", 6, ResponseValidation, Supported},
				{1, "/responses/0/headers/1", 7, ResponseValidation, Supported},
			}
			if !slices.Equal(first.Uses, want) {
				t.Fatal(first.Uses)
			}
		}
	}
}

func rejectAnalysis(t *testing.T, ctx context.Context, d Document, want error) {
	t.Helper()
	got, err := Classify(ctx, d)
	if !errors.Is(err, want) || !reflect.DeepEqual(got, Capabilities{}) || strings.Contains(err.Error(), "PRIVATE") {
		t.Fatalf("expected empty result and %v", want)
	}
}

func TestCapabilityFailures(t *testing.T) {
	for _, n := range []SchemaNode{
		{ID: 2}, {ID: 1, Items: &Schema{}}, {ID: 1, Not: &Schema{ID: 2}},
		{ID: 1, OneOf: []Schema{{ID: 1, Ref: "https://PRIVATE"}}},
		{ID: 1, AdditionalProperties: AdditionalProperties{Allowed: new(false), Schema: &Schema{ID: 1}}},
	} {
		rejectAnalysis(t, t.Context(), Document{Schemas: SchemaGraph{Nodes: []SchemaNode{n}}}, ErrGraph)
	}
	rejectAnalysis(t, t.Context(), Document{Operations: []Operation{{Parameters: []Parameter{{Schema: &Schema{ID: 1}}}}}}, ErrGraph)
	d := Document{Schemas: graphFor(t, `"S":{"type":"array","items":{"type":"string"}}`)}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rejectAnalysis(t, ctx, d, context.Canceled)
	// Five pre-traversal checks, then root, edge and child.
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	rejectAnalysis(t, &cancelDuringGraph{ctx, cancel, 8}, d, context.Canceled)
}

func TestCapabilityBudgets(t *testing.T) {
	// The parser accepts both inputs. One extra keyword crosses only
	// the classifier's finding limit, independently of graph size.
	dense := func(extra string) Document {
		var entries []string
		for i := range 1024 {
			entries = append(entries, fmt.Sprintf(`"N%d":{"type":"string","nullable":true,"enum":["x"],"default":null,"example":null,"readOnly":true,"minLength":0,"format":"date"%s}`, i, extra))
			extra = ""
		}
		return Document{Schemas: graphFor(t, strings.Join(entries, ","))}
	}
	d := dense("")
	if c := classify(t, d); len(c.Schemas) != 1024 || len(c.Schemas[0].Findings) != 8 {
		t.Fatal("unexpected findings at limit")
	}
	rejectAnalysis(t, t.Context(), dense(`,"pattern":"extra"`), ErrLimit)
	d.Schemas.Nodes = append(d.Schemas.Nodes, SchemaNode{ID: 1025})
	rejectAnalysis(t, t.Context(), d, ErrLimit)
	d.Schemas.Nodes = d.Schemas.Nodes[:1]
	d.Schemas.Components = nil
	for range 2048 {
		d.Schemas.Components = append(d.Schemas.Components, NamedSchema{Schema: Schema{ID: 1}})
	}
	if len(classify(t, d).Schemas) != 1 {
		t.Fatal("shared node duplicated")
	}
	d.Schemas.Components = append(d.Schemas.Components, NamedSchema{Schema: Schema{ID: 1}})
	rejectAnalysis(t, t.Context(), d, ErrLimit)
	d = Document{Operations: make([]Operation, 20000)}
	classify(t, d)
	d.Operations = append(d.Operations, Operation{})
	rejectAnalysis(t, t.Context(), d, ErrLimit)
}

func TestCapabilityResponseLocations(t *testing.T) {
	input := pathsDocument(`"/PRIVATE":{"get":{"responses":{
 "200":{"description":"OK","headers":{"PRIVATE":{"content":{"text/plain":{"schema":{"type":"integer"}}}}}},
 "default":{"description":"Other","content":{"application/json":{"schema":{"type":"string","writeOnly":true}}}}
 }}}`)
	d, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	got := classify(t, d)
	want := []SchemaUse{
		{0, "/responses/0/headers/0/content/0", 1, ResponseValidation, Supported},
		{0, "/responses/1/content/0", 2, ResponseValidation, Limited},
	}
	if !slices.Equal(got.Uses, want) || strings.Contains(fmt.Sprint(got), "PRIVATE") {
		t.Fatal("response locations or diagnostic privacy")
	}
}

func TestCapabilityNameBudget(t *testing.T) {
	d := Document{Schemas: SchemaGraph{Nodes: []SchemaNode{{ID: 1, Type: new("object"), Required: []string{strings.Repeat("x", maxMetadataBytes/2)}}}}}
	d.Schemas.Nodes[0].Required = append(d.Schemas.Nodes[0].Required, d.Schemas.Nodes[0].Required[0])
	classify(t, d)
	d.Schemas.Nodes[0].Required = append(d.Schemas.Nodes[0].Required, "x")
	rejectAnalysis(t, t.Context(), d, ErrLimit)
}

func TestCapabilityInactiveFlags(t *testing.T) {
	g := graphFor(t, `"A":{"type":"integer","readOnly":false,"writeOnly":false,"nullable":false,"uniqueItems":false,"exclusiveMinimum":false,"exclusiveMaximum":false},
 "B":{"nullable":true},
 "C":{"type":"integer","minimum":0,"exclusiveMinimum":true},
 "D":{"type":"object","additionalProperties":true}`)
	c := classify(t, Document{Schemas: g})
	for i, want := range [][]Reason{{"known_type"}, {"unclear_type"}, {"known_type", "integer_bound", "exclusive_bound"}, {"known_type", "boolean_map"}} {
		if got := reasons(c.Schemas[i]); !slices.Equal(got, want) {
			t.Errorf("schema %d got %v want %v", i+1, got, want)
		}
	}
	for _, n := range []SchemaNode{
		{ID: 1, Type: new("integer"), ExclusiveMaximum: new(true)},
		{ID: 1, Type: new("integer"), Enum: []JSONValue{}},
		{ID: 1, Type: new("boolean"), Minimum: "0"},
		{ID: 1, Type: new("string"), MaxItems: new(uint64(0))},
	} {
		if s := classify(t, Document{Schemas: SchemaGraph{Nodes: []SchemaNode{n}}}).Schemas[0]; s.Overall != (Capability{Unknown, Unknown}) {
			t.Fatal(s)
		}
	}
}

func TestCapabilityDirectionalProperties(t *testing.T) {
	input := extra(`"components":{"schemas":{
 "Root":{"type":"object","required":["nested"],"properties":{"nested":{"type":"object","required":["id"],"properties":{"id":{"type":"integer","readOnly":true}}}}},
 "Secret":{"type":"object","required":["token"],"properties":{"token":{"type":"string","writeOnly":true}}}
 }}`)
	input = strings.Replace(input, `"paths":{}`, `"paths":{"/x":{"post":{
 "requestBody":{"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Root"}}}},
 "responses":{"200":{"description":"OK","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Root"}}}}}
 }}}`, 1)
	d, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	c := classify(t, d)
	if len(c.Uses) != 2 || c.Uses[0].ID != c.Uses[1].ID || c.Uses[0].Level != Limited || c.Uses[1].Level != Supported ||
		c.Schemas[d.Schemas.Components[1].Schema.ID-1].Overall != (Capability{Supported, Limited}) {
		t.Fatal(c)
	}
}

func TestCapabilityConnectedCycles(t *testing.T) {
	// A and B are mutually recursive. C is a separate self-cycle reached
	// from B. D is an independent cycle. E has no edges.
	g := graphFor(t, `"A":{"type":"object","properties":{"b":{"$ref":"#/components/schemas/B"},"optional":{"type":"string","pattern":"["}}},
 "B":{"type":"object","properties":{"a":{"$ref":"#/components/schemas/A"},"c":{"$ref":"#/components/schemas/C"}}},
 "C":{"type":"object","properties":{"c":{"$ref":"#/components/schemas/C"},"x":{"type":"string","format":"custom"}}},
 "D":{"type":"array","items":{"$ref":"#/components/schemas/D"}},
 "E":{"type":"boolean"}`)
	c := classify(t, Document{Schemas: g})
	for i, want := range []Capability{{Unsupported, Unsupported}, {Unsupported, Unsupported}, {Unsupported, Unknown}, {Unsupported, Limited}, {Supported, Supported}} {
		id := g.Components[i].Schema.ID
		if s := c.Schemas[id-1]; s.ID != id || s.Overall != want {
			t.Fatal(s)
		}
	}
	// Remove A's local restriction to expose C's contribution to A and B.
	g.Nodes[g.Nodes[0].Properties[1].Schema.ID-1].Pattern = nil
	c = classify(t, Document{Schemas: g})
	for _, root := range g.Components[:2] {
		if c.Schemas[root.Schema.ID-1].Overall != (Capability{Unsupported, Unknown}) {
			t.Fatal("lost downstream restriction")
		}
	}
}

func TestCapabilityAssociationBudget(t *testing.T) {
	media := make([]MediaType, 19999)
	d := Document{Operations: []Operation{{RequestBody: &RequestBody{Content: media}}}}
	c := classify(t, d)
	if len(c.Uses) != len(media) || c.Uses[len(media)-1] != (SchemaUse{0, "/requestBody/content/19998", 0, RequestGeneration, Unknown}) {
		t.Fatal("missing media association")
	}
	d.Operations[0].RequestBody.Content = append(media, MediaType{})
	rejectAnalysis(t, t.Context(), d, ErrLimit)
	d.Operations[0].RequestBody.Content = []MediaType{{Schema: &Schema{}}}
	rejectAnalysis(t, t.Context(), d, ErrGraph)
}

func TestCapabilityCancellationDuringRequiredLookup(t *testing.T) {
	n := SchemaNode{ID: 1, Type: new("object"), Properties: []NamedSchema{{Name: "x", Schema: Schema{ID: 1}}}, Required: []string{"x", "x", "x"}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	local, err := policy(&cancelDuringGraph{ctx, cancel, 3}, n, true, false)
	if !errors.Is(err, context.Canceled) || local != nil {
		t.Fatal("required lookup returned partial findings")
	}
}
