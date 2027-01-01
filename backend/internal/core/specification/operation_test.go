package specification

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestOperationInventory(t *testing.T) {
	node := &Schema{ID: 1, Ref: "#/components/schemas/Node"}
	token := Parameter{Name: "X-Token", In: "header", Style: "simple", Description: "Token", Ref: "#/components/parameters/Token", Schema: &Schema{ID: 2}}
	id := Parameter{Name: "id", In: "path", Style: "simple", Required: true, Schema: &Schema{ID: 3}}
	jsonMedia := MediaType{Name: "application/json", Schema: node}
	ok := Response{Key: "200", Description: "OK", Ref: "#/components/responses/Result",
		Headers: []Header{
			{Name: "ETag", Schema: &Schema{ID: 6}},
			{Name: "X-Trace", Description: "Trace", Ref: "#/components/headers/Trace", Schema: &Schema{ID: 7}},
		},
		Content: []MediaType{jsonMedia, {Name: "text/plain", Schema: &Schema{ID: 5}}},
	}
	want := Document{OpenAPI: "3.0.4", Title: "Inventory", Version: "1", Paths: []string{"/items/{id}"}, Operations: []Operation{
		{Path: "/items/{id}", Method: "GET", Parameters: []Parameter{token, id,
			{Name: "id", In: "query", Description: "inherited", Required: true, Style: "form", Explode: true, Schema: &Schema{ID: 4}},
		}, Responses: []Response{ok}},
		{Path: "/items/{id}", Method: "PUT", Description: "Replace item", Deprecated: true, Tags: []string{"stock", "admin"},
			Parameters: []Parameter{
				{Name: "session", In: "cookie", Style: "form", Explode: true, Schema: &Schema{ID: 8}},
				token, id,
				{Name: "filter", In: "query", Content: []MediaType{jsonMedia}},
				{Name: "id", In: "query", Style: "form", Deprecated: true, AllowReserved: true, Schema: &Schema{ID: 9}},
			},
			RequestBody: &RequestBody{Required: true, Description: "Payload", Ref: "#/components/requestBodies/Input", Content: []MediaType{jsonMedia, {Name: "text/plain"}}},
			Responses:   []Response{ok, {Key: "204", Description: "Empty"}, {Key: "2XX", Description: "Success"}, {Key: "default", Description: "Error"}},
		},
	}}
	want.Schemas = SchemaGraph{
		Components: []NamedSchema{{Name: "Node", Schema: Schema{ID: 1}}},
		Nodes:      []SchemaNode{{ID: 1, Type: new("object"), Properties: []NamedSchema{{Name: "child", Schema: *node}}}},
	}
	for i, typ := range []string{"string", "string", "integer", "string", "string", "string", "string", "string"} {
		want.Schemas.Nodes = append(want.Schemas.Nodes, SchemaNode{ID: SchemaID(i + 2), Type: &typ})
	}
	for _, format := range []string{"json", "yaml"} {
		data, err := os.ReadFile("testdata/operations." + format)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 4 {
			t.Run(fmt.Sprintf("%s/%d", format, i), func(t *testing.T) {
				t.Parallel()
				got, err := (Parser{}).Parse(t.Context(), data)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("got %+v, %v", got, err)
				}
				checkGraph(t, got)
				got.Operations[0].Responses[0].Headers[0].Schema.Ref = "changed"
				if !reflect.DeepEqual(got.Operations[1], want.Operations[1]) {
					t.Fatal("shared mutable response metadata")
				}
			})
		}
	}
}

func pathsDocument(paths string) string {
	return strings.Replace(minimal, `"paths":{}`, `"paths":{`+paths+"}", 1)
}

func TestPathReferences(t *testing.T) {
	input := pathsDocument(`
 "/alias":{"$ref":"#/paths/~1middle"},
 "/middle":{"$ref":"#/paths/~1z~0items"},
 "/z~items":{"post":{
 "requestBody":{"content":{"text/plain":{}}},
 "responses":{"201":{"description":"Created"}}
 }}`)
	got, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Operations) != 3 {
		t.Fatalf("missing operations: %+v", got)
	}
	for i, ref := range []string{"#/paths/~1middle", "#/paths/~1z~0items", ""} {
		op := got.Operations[i]
		if op.Path != got.Paths[i] || op.Method != "POST" || op.PathItemRef != ref || op.RequestBody == nil || op.RequestBody.Required {
			t.Errorf("unexpected alias %+v", op)
		}
	}
}

func TestReferencedPathItemValidation(t *testing.T) {
	input := extra(`"x-item":{"get":null}`)
	input = strings.Replace(input, `"paths":{}`, `"paths":{"/alias":{"$ref":"#/x-item"}}`, 1)
	reject(t, input, ErrInvalid)
}

func TestParameterStyles(t *testing.T) {
	input := pathsDocument(`"/items/{key}":{
 "parameters":[{"name":"X-ID","in":"header","schema":{}}],
 "get":{"parameters":[
 {"name":"x-id","in":"header","schema":{}},
 {"name":"key","in":"path","style":"matrix","explode":true,"required":true,"schema":{}},
 {"name":"a","in":"query","style":"pipeDelimited","schema":{"type":"array","items":{}}},
 {"name":"b","in":"query","style":"deepObject","explode":true,"schema":{"type":"object"}}
 ],"responses":{"200":{"description":"OK"}}}}`)
	d, err := (Parser{}).Parse(t.Context(), []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range d.Operations[0].Parameters {
		got = append(got, fmt.Sprintf("%s %s %t", p.Name, p.Style, p.Explode))
	}
	want := []string{"X-ID simple false", "x-id simple false", "key matrix true", "a pipeDelimited false", "b deepObject true"}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestInvalidOperations(t *testing.T) {
	const query = `{"name":"PRIVATE","in":"query","schema":{}}`
	const path = `{"name":"id","in":"path","required":true,"schema":{}}`
	const responses = `"responses":{"200":{"description":"OK"}}`
	for _, tc := range []struct {
		name, paths string
		want        error
	}{
		{"duplicate inherited", `"/":{"parameters":[` + query + "," + query + `],"get":{` + responses + "}}", ErrInvalid},
		{"duplicate local", `"/":{"get":{"parameters":[` + query + "," + query + `],` + responses + "}}", ErrInvalid},
		{"path optional", `"/{id}":{"parameters":[` + strings.Replace(path, "true", "false", 1) + `],"get":{` + responses + "}}", ErrInvalid},
		{"unbalanced", `"/{PRIVATE":{"get":{` + responses + "}}", ErrInvalid},
		{"decorated", `"/{id:PRIVATE}":{"parameters":[` + path + `],"get":{` + responses + "}}", ErrInvalid},
		{"invalid location", `"/":{"parameters":[{"name":"x","in":"PRIVATE","schema":{}}],"get":{` + responses + "}}", ErrInvalid},
		{"multiple content types", `"/":{"parameters":[{"name":"x","in":"query","content":{"text/plain":{},"application/json":{}}}],"get":{` + responses + "}}", ErrInvalid},
		{"path missing", `"/{id}":{"get":{` + responses + "}}", ErrInvalid},
		{"path extra", `"/":{"parameters":[` + path + `],"get":{` + responses + "}}", ErrInvalid},
		{"no representation", `"/":{"parameters":[{"name":"PRIVATE","in":"query"}],"get":{` + responses + "}}", ErrInvalid},
		{"bad range", `"/":{"get":{"responses":{"2xx":{"description":"PRIVATE"}}}}`, ErrInvalid},
		{"bad code", `"/":{"get":{"responses":{"600":{"description":"PRIVATE"}}}}`, ErrInvalid},
		{"header collision", `"/":{"get":{"responses":{"200":{"description":"OK","headers":{"X":{"schema":{}},"x":{"schema":{}}}}}}}`, ErrInvalid},
		{"siblings", `"/":{"$ref":"#/paths/~1other","description":"PRIVATE"},"/other":{}`, ErrInvalid},
		{"cycle", `"/":{"$ref":"#/paths/~1"}`, ErrReference},
		{"missing", `"/":{"$ref":"#/paths/~1PRIVATE"}`, ErrReference},
		{"wrong type", `"/":{"get":{"parameters":[{"$ref":"#/paths/~1/get/responses/200"}],` + responses + "}}", ErrReference},
	} {
		t.Run(tc.name, func(t *testing.T) { reject(t, pathsDocument(tc.paths), tc.want) })
	}
}

func TestExternalOperationRefs(t *testing.T) {
	const ref = `{"$ref":"file:///PRIVATE"}`
	for _, item := range []string{
		ref, `{"parameters":[` + ref + "]}", `{"get":{"requestBody":` + ref + "}}",
		`{"get":{"responses":{"200":` + ref + "}}}",
		`{"get":{"responses":{"200":{"headers":{"X":` + ref + "}}}}}",
		`{"get":{"responses":{"200":{"content":{"application/json":{"schema":` + ref + "}}}}}}",
	} {
		reject(t, pathsDocument(`"/":`+item), ErrExternal)
	}
}

func TestNormalizationBudget(t *testing.T) {
	for _, description := range []string{strings.Repeat("a", 50000), ""} {
		var paths []string
		for i := range 100 {
			paths = append(paths, fmt.Sprintf(`"/%d":{"get":{"responses":{"200":{"$ref":"#/components/responses/Shared"}}}}`, i))
		}
		headers := []string{}
		if description == "" {
			for i := range 110 {
				headers = append(headers, fmt.Sprintf(`"X-%d":{"schema":{}}`, i))
			}
		}
		input := extra(fmt.Sprintf(`"components":{"responses":{"Shared":{"description":%q,"headers":{%s}}}}`, description, strings.Join(headers, ",")))
		input = strings.Replace(input, `"paths":{}`, `"paths":{`+strings.Join(paths, ",")+"}", 1)
		reject(t, input, ErrLimit)
	}
}
