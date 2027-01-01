package specification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// Cancel synchronously at a checkpoint inside normalize, without a timer or
// any dependence on the number of checks during parsing and validation.
type cancelDuringGraph struct {
	context.Context
	cancel    context.CancelFunc
	remaining int
}

func (c *cancelDuringGraph) Err() error {
	c.remaining--
	if c.remaining == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCancelDuringNormalization(t *testing.T) {
	input := schemas(`"A":{},"B":{"properties":{"x":{"enum":[1,2,3,4,5,6,7,8]}}}`)
	root, data, err := decode([]byte(input))
	if err != nil {
		t.Fatal(err)
	}
	var spec openapi3.T
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	// A is complete after four charges. B is still under construction at
	// checkpoint ten. With no paths, only one charge follows the graph.
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	doc, err := normalize(&cancelDuringGraph{ctx, cancel, 10}, &spec, nil, root)
	if !errors.Is(err, context.Canceled) || !reflect.DeepEqual(doc, Document{}) {
		t.Fatal("normalization failed to discard a cancelled graph")
	}
}

func TestSchemaNumberSpellings(t *testing.T) {
	for _, number := range []string{"1", "1.0", "1e0", "0", "-0", "18446744073709551617", "0.12345678901234567890123456789", "1e-400"} {
		fields := fmt.Sprintf(`{"minimum":%[1]s,"default":%[1]s,"example":[%[1]s],"enum":[%[1]s]}`, number)
		g := graphFor(t, `"N":`+fields)
		n := g.Nodes[0]
		if n.Minimum != Decimal(number) || n.Maximum != "" || n.Default != JSONValue(number) || n.Example != JSONValue("["+number+"]") || !reflect.DeepEqual(n.Enum, []JSONValue{JSONValue(number)}) {
			t.Fatalf("number %s changed", number)
		}
		yaml := "openapi: 3.0.4\ninfo: {title: Test, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n    N: " + fields
		doc, err := (Parser{}).Parse(t.Context(), []byte(yaml))
		if err != nil || !reflect.DeepEqual(doc.Schemas, g) {
			t.Fatalf("YAML differed for %s: %v", number, err)
		}
	}
	// These fail in the pinned typed decoder or validator before extraction.
	reject(t, schemas(`"N":{"minimum":1e400}`), ErrInvalid)
	reject(t, schemas(`"N":{"multipleOf":1e-400}`), ErrInvalid)
}

func TestSchemaMappingDestinations(t *testing.T) {
	const target = "#/components/schemas/A/properties/a~1b~0"
	g := graphFor(t, `"A":{"properties":{"a/b~":{}},"discriminator":{"propertyName":"kind","mapping":{"a":"`+target+`","b":"A"}}}`)
	if !reflect.DeepEqual(g.Nodes[0].Discriminator.Mapping, []DiscriminatorMapping{{"a", target}, {"b", "A"}}) || len(g.Nodes) != 2 {
		t.Fatal("mapping changed or expanded")
	}
	mapping := func(value string) string {
		return schemas(`"A":{"discriminator":{"propertyName":"kind","mapping":{"k":` + value + `}}}`)
	}
	for _, dest := range []string{`C:\PRIVATE\data.yaml`, `..\PRIVATE`, "./PRIVATE", "file:PRIVATE"} {
		reject(t, mapping(fmt.Sprintf("%q", dest)), ErrExternal)
	}
	for _, dest := range []string{"#/PRIVATE~2", "#/PRIVATE%ZZ", "#/PRIVATE%7E2"} {
		reject(t, mapping(fmt.Sprintf("%q", dest)), ErrReference)
	}
	reject(t, mapping("null"), ErrInvalid)
}

func TestSchemaPointerIdentity(t *testing.T) {
	const root = `"A":{"oneOf":[{}],"properties":{"00":{}}},`
	reject(t, schemas(root+`"B":{"$ref":"#/components/schemas/A/oneOf/00"}`), ErrReference)
	g := graphFor(t, root+`"B":{"$ref":"#/components/schemas/A/oneOf/0"},"C":{"$ref":"#/components/schemas/A/properties/00"}`)
	if len(g.Nodes) != 3 || g.Components[1].Schema.ID != g.Nodes[0].OneOf[0].ID || g.Components[2].Schema.ID != g.Nodes[0].Properties[0].Schema.ID {
		t.Fatal("incorrect pointer identity")
	}
}

func TestSchemaResultIsolation(t *testing.T) {
	const input = `"A":{"type":"object","required":["x"],"properties":{"x":{"enum":[1]}}}`
	a, b := graphFor(t, input), graphFor(t, input)
	*a.Nodes[0].Type = "changed"
	a.Nodes[0].Required[0] = "changed"
	a.Nodes[0].Properties[0].Schema.ID = 0
	a.Nodes[1].Enum[0] = "2"
	a.Components[0].Schema.ID = 0
	checkGraph(t, Document{Schemas: b})
	if *b.Nodes[0].Type != "object" || b.Nodes[0].Required[0] != "x" || b.Nodes[1].Enum[0] != "1" {
		t.Fatal("shared mutable graph")
	}
}
