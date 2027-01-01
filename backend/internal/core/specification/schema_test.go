package specification

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func schemas(source string) string { return extra(`"components":{"schemas":{` + source + "}}") }

func graphFor(t *testing.T, source string) SchemaGraph {
	t.Helper()
	d, err := (Parser{}).Parse(t.Context(), []byte(schemas(source)))
	if err != nil {
		t.Fatal(err)
	}
	checkGraph(t, d)
	return d.Schemas
}

// Check every graph edge without recursively expanding its destination.
func checkGraph(t *testing.T, d Document) {
	g := d.Schemas
	t.Helper()
	check := func(link *Schema) {
		if link != nil && (link.ID < 1 || int(link.ID) > len(g.Nodes)) {
			t.Fatal("dangling edge", link.ID)
		}
	}
	content := func(media []MediaType) {
		for _, m := range media {
			check(m.Schema)
		}
	}
	for _, op := range d.Operations {
		for _, p := range op.Parameters {
			check(p.Schema)
			content(p.Content)
		}
		if op.RequestBody != nil {
			content(op.RequestBody.Content)
		}
		for _, r := range op.Responses {
			content(r.Content)
			for _, h := range r.Headers {
				check(h.Schema)
				content(h.Content)
			}
		}
	}
	for _, c := range g.Components {
		check(&c.Schema)
	}
	for i, n := range g.Nodes {
		if int(n.ID) != i+1 {
			t.Fatal("unexpected ID", n.ID)
		}
		for _, p := range n.Properties {
			check(&p.Schema)
		}
		check(n.Items)
		check(n.Not)
		check(n.AdditionalProperties.Schema)
		for _, group := range [][]Schema{n.AllOf, n.AnyOf, n.OneOf} {
			for _, edge := range group {
				check(&edge)
			}
		}
	}
}

func TestSchemaMetadata(t *testing.T) {
	want := SchemaGraph{
		Components: []NamedSchema{{"Free", Schema{ID: 1}}, {"Ratio", Schema{ID: 2}}, {"Root", Schema{ID: 3}}},
		Nodes: []SchemaNode{
			{ID: 1, Default: "null", Example: `{"a":{},"z":[null,9007199254740993,false]}`, Enum: []JSONValue{"null", "false", "0", `""`, "[]", "{}"}},
			{ID: 2, Type: new("number"), Minimum: "-1.25", MultipleOf: "0.10000000000000001", Nullable: new(true), Deprecated: new(false)},
			{ID: 3, Type: new("object"), Title: "Record", Description: "Sample", Required: []string{"count", "missing"},
				MinProperties: new(uint64(0)), MaxProperties: new(uint64(10)),
				Properties:           []NamedSchema{{"count", Schema{ID: 4}}, {"data", Schema{ID: 5}}, {"label", Schema{ID: 6}}},
				AdditionalProperties: AdditionalProperties{Schema: &Schema{ID: 7}}},
			{ID: 4, Type: new("integer"), Format: new("int64"), WriteOnly: new(true), Minimum: "0", Maximum: "9007199254740993", ExclusiveMinimum: new(false), ExclusiveMaximum: new(true), Default: "0"},
			{ID: 5, Type: new("array"), MinItems: new(uint64(0)), MaxItems: new(uint64(5)), UniqueItems: new(false), Items: &Schema{ID: 3, Ref: "#/components/schemas/Root"}},
			{ID: 6, Type: new("string"), Format: new("unknown-format"), Pattern: new("["), Nullable: new(false), ReadOnly: new(true), MinLength: new(uint64(0)), MaxLength: new(uint64(12)), Example: `""`},
			{ID: 7, Type: new("boolean")},
		}}
	for _, format := range []string{"yaml", "json"} {
		data, err := os.ReadFile("testdata/schemas." + format)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 3 {
			t.Run(fmt.Sprintf("%s/%d", format, i), func(t *testing.T) {
				t.Parallel()
				doc, err := (Parser{}).Parse(t.Context(), data)
				if err != nil {
					t.Fatal(err)
				}
				checkGraph(t, doc)
				if !reflect.DeepEqual(doc.Schemas, want) {
					t.Fatal("schema metadata differed from expected graph")
				}
				doc.Schemas.Nodes[0].Enum[0] = "true"
				*doc.Schemas.Nodes[1].Type = "changed"
			})
		}
	}
}

func TestSchemaGraph(t *testing.T) {
	g := graphFor(t, `
 "A":{"$ref":"#/components/schemas/B"},
 "B":{"$ref":"#/components/schemas/C"},
 "C":{"properties":{
   "a/b~":{"type":"string"},
   "alias":{"$ref":"#/components/schemas/C/properties/a~1b~0"},
   "copy":{"type":"string"},
   "other":{"$ref":"#/components/schemas/D"}}},
 "D":{"type":"array","items":{"$ref":"#/components/schemas/A"}},
 "E":{"type":"array","items":{"type":"array","items":{"type":"integer"}}}`)
	if len(g.Nodes) != 7 || g.Components[0].Schema != (Schema{ID: 1, Ref: "#/components/schemas/B"}) || g.Components[1].Schema.ID != 1 || g.Components[2].Schema.ID != 1 {
		t.Fatal("alias chain or node count")
	}
	root := g.Nodes[0]
	if root.Type != nil || root.Properties[0].Schema.ID != root.Properties[1].Schema.ID || root.Properties[2].Schema.ID == root.Properties[0].Schema.ID {
		t.Fatal("inline identity or type inference")
	}
	if g.Nodes[3].Items.ID != 1 || g.Nodes[4].Items.ID != 6 || g.Nodes[5].Items.ID != 7 {
		t.Fatal("array links")
	}
}

func TestSchemaComposition(t *testing.T) {
	g := graphFor(t, `
 "A":{"allOf":[{"$ref":"#/components/schemas/A"},{"type":"string"}],
 "anyOf":[{"type":"number"},{"type":"integer"}],
 "oneOf":[{"$ref":"#/components/schemas/B"},{"not":{"type":"boolean"}}],
 "discriminator":{"propertyName":"kind","mapping":{"z":"B","a":"#/components/schemas/A"}}},
 "B":{"type":"object","additionalProperties":false},
 "C":{"additionalProperties":true},
 "D":{},
 "E":{"type":"array","items":{"type":"object","additionalProperties":{"$ref":"#/components/schemas/E"}}}`)
	a := g.Nodes[0]
	if a.AllOf[0].ID != 1 || *g.Nodes[a.AllOf[1].ID-1].Type != "string" || *g.Nodes[a.AnyOf[0].ID-1].Type != "number" || *g.Nodes[a.AnyOf[1].ID-1].Type != "integer" || a.OneOf[0].ID != g.Components[1].Schema.ID || g.Nodes[a.OneOf[1].ID-1].Not == nil {
		t.Fatal("composition changed")
	}
	if !reflect.DeepEqual(a.Discriminator, &Discriminator{"kind", []DiscriminatorMapping{{"a", "#/components/schemas/A"}, {"z", "B"}}}) {
		t.Fatal("mapping changed")
	}
	node := func(i int) SchemaNode { return g.Nodes[g.Components[i].Schema.ID-1] }
	if *node(1).AdditionalProperties.Allowed || !*node(2).AdditionalProperties.Allowed || node(3).AdditionalProperties != (AdditionalProperties{}) || g.Nodes[node(4).Items.ID-1].AdditionalProperties.Schema.ID != node(4).ID {
		t.Fatal("additionalProperties changed")
	}
}

func TestSchemaLimits(t *testing.T) {
	var nodes []string
	for i := range 1024 {
		nodes = append(nodes, fmt.Sprintf(`"N%d":{}`, i))
	}
	atLimit := strings.Join(nodes, ",")
	if len(graphFor(t, atLimit).Nodes) != 1024 {
		t.Fatal("missing nodes at limit")
	}
	reject(t, schemas(atLimit+`,"Extra":{}`), ErrLimit)

	// Each property hop constructs another active node. An alias hop
	// traverses another pointer but adds no new node.
	for _, alias := range []bool{false, true} {
		chain := func(hops int) string {
			var entries []string
			for i := range hops {
				value := fmt.Sprintf(`{"$ref":"#/components/schemas/N%02d"}`, i+1)
				if !alias {
					value = `{"properties":{"next":` + value + `}}`
				}
				entries = append(entries, fmt.Sprintf(`"N%02d":%s`, i, value))
			}
			return strings.Join(append(entries, fmt.Sprintf(`"N%02d":{}`, hops)), ",")
		}
		hops, count := 31, 32
		if alias {
			hops, count = 32, 1
		}
		if len(graphFor(t, chain(hops)).Nodes) != count {
			t.Fatal("unexpected chain size")
		}
		reject(t, schemas(chain(hops+1)), ErrLimit)
	}

	var headers, paths []string
	for i := range 128 {
		headers = append(headers, fmt.Sprintf(`"X%d":{"schema":{}}`, i))
	}
	for i := range 16 {
		paths = append(paths, fmt.Sprintf(`"/%d":{"get":{"responses":{"200":{"$ref":"#/components/responses/Shared"}}}}`, i))
	}
	input := extra(`"components":{"responses":{"Shared":{"description":"OK","headers":{` + strings.Join(headers, ",") + "}}}}")
	input = strings.Replace(input, `"paths":{}`, `"paths":{`+strings.Join(paths, ",")+"}", 1)
	doc, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil || len(doc.Schemas.Nodes) != 128 || len(doc.Operations) != 16 {
		t.Fatalf("expected 2048 links sharing 128 nodes: %v", err)
	}
	checkGraph(t, doc)
	reject(t, strings.Replace(input, `"components":{`, `"components":{"schemas":{"Extra":{}},`, 1), ErrLimit)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	d, err := (Parser{}).Parse(ctx, []byte(schemas(`"A":{}`)))
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(d, Document{}) {
		t.Fatal("cancelled document")
	}
}

func TestSchemaFailures(t *testing.T) {
	for _, src := range []string{
		`"PRIVATE":{"$ref":"#/components/schemas/PRIVATE"}`,
		`"A":{"$ref":"#/components/schemas/B"},"B":{"$ref":"#/components/schemas/A"}`,
		`"A":{"$ref":"#/info"}`,
		`"A":{"$ref":"#/components/schemas/PRIVATE"}`,
	} {
		d, err := (Parser{}).Parse(t.Context(), []byte(schemas(src)))
		if (!errors.Is(err, ErrReference) && !errors.Is(err, ErrInvalid)) || strings.Contains(err.Error(), "PRIVATE") || !reflect.DeepEqual(d, Document{}) {
			t.Fatal("expected sanitized graph failure")
		}
	}
}

func TestSchemaValuePresence(t *testing.T) {
	g := graphFor(t, `"A":{"example":false,"default":{},"uniqueItems":false,"pattern":"","format":""},
 "B":{"example":[],"default":"PRIVATE","deprecated":true},
 "C":{"example":null,"default":false},
 "D":{"default":18446744073709551617,"minimum":-9007199254740993}`)
	a, b, c, d := g.Nodes[0], g.Nodes[1], g.Nodes[2], g.Nodes[3]
	if a.Example != "false" || a.Default != "{}" || *a.Pattern != "" || *a.Format != "" || a.Type != nil || a.Nullable != nil || *a.UniqueItems {
		t.Fatal("absent and empty values confused")
	}
	if b.Example != "[]" || b.Default != `"PRIVATE"` || !*b.Deprecated || c.Example != "null" || c.Default != "false" {
		t.Fatal("metadata changed")
	}
	if d.Default != "18446744073709551617" || d.Minimum != "-9007199254740993" || d.Maximum != "" {
		t.Fatal("precision or presence lost")
	}
	reject(t, "openapi: 3.0.4\ninfo: {title: Test, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n    N: {minimum: 0x20}", ErrSyntax)
}

func TestSchemaPathAlias(t *testing.T) {
	input := pathsDocument(`"/a":{"$ref":"#/paths/~1z"},"/z":{"get":{"responses":{"200":{"description":"OK","content":{"text/plain":{"schema":{"default":null}}}}}}}`)
	doc, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Schemas.Nodes) != 1 || doc.Schemas.Nodes[0].Default != "null" || len(doc.Operations) != 2 {
		t.Fatal("unexpected graph")
	}
	for _, op := range doc.Operations {
		if *op.Responses[0].Content[0].Schema != (Schema{ID: 1}) {
			t.Fatal("alias changed inline schema identity")
		}
	}
}

func TestSchemaArrayCycle(t *testing.T) {
	g := graphFor(t, `"A":{"type":"array","items":{"$ref":"#/components/schemas/A"}}`)
	if len(g.Nodes) != 1 || g.Nodes[0].Items.ID != 1 {
		t.Fatal("expected a single self-linked node")
	}
}

func TestSchemaCumulativeValues(t *testing.T) {
	// Both JSON strings include two quote bytes.
	value := strings.Repeat("x", 65534)
	values := func(second string) string {
		return fmt.Sprintf(`"A":{"example":%q},"B":{"default":%q}`, value, second)
	}
	graphFor(t, values(value))
	reject(t, schemas(values(value+"x")), ErrLimit)

	key := strings.Repeat("x", 8192-len("/components/schemas/S/properties/"))
	property := func(name string) string {
		return fmt.Sprintf(`"S":{"properties":{%q:{}}}`, name)
	}
	graphFor(t, property(key))
	reject(t, schemas(property(key+"x")), ErrLimit)
}

func TestRepeatedAliasCharges(t *testing.T) {
	// Each lookup visits /A and /B, including when both were seen before.
	for _, n := range []*normalizer{
		{items: maxMetadataItems - 4},
		{bytes: maxMetadataBytes - 8},
	} {
		n.root = map[string]any{"A": map[string]any{"$ref": "#/B"}, "B": map[string]any{}}
		for range 2 {
			if p, _, err := n.source(t.Context(), "/A"); err != nil || p != "/B" {
				t.Fatalf("alias at limit: %v", err)
			}
		}
		if err := n.charge(t.Context(), "x"); !errors.Is(err, ErrLimit) {
			t.Fatal("repeated lookup escaped metadata budget")
		}
	}
}
