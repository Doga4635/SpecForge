package specification

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

const minimal = `{"openapi":"3.0.4","info":{"title":"Demo","version":"1"},"paths":{}}`

func extra(field string) string { return minimal[:len(minimal)-1] + "," + field + "}" }

func TestCatalog(t *testing.T) {
	want := Document{
		OpenAPI: "3.0.3", Title: "Catalog", Description: "Sample catalog", Version: "1.2",
		Paths: []string{"/about", "/empty", "/items"},
		Schemas: SchemaGraph{
			Components: []NamedSchema{{Name: "Item", Schema: Schema{ID: 1}}},
			Nodes: []SchemaNode{
				{ID: 1, Type: new("object"), Properties: []NamedSchema{{Name: "label", Schema: Schema{ID: 2}}}},
				{ID: 2, Type: new("string"), Nullable: new(true)},
			},
		},
		Operations: []Operation{
			{Path: "/about", Method: "HEAD", Responses: []Response{{Key: "default", Description: "Available"}}},
			{Path: "/items", Method: "GET", ID: "listItems", Summary: "List items",
				Responses: []Response{{Key: "200", Description: "OK", Content: []MediaType{
					{Name: "application/json", Schema: &Schema{ID: 1, Ref: "#/components/schemas/Item"}},
				}}}},
			{Path: "/items", Method: "POST", Responses: []Response{{Key: "201", Description: "Created"}}},
		},
	}
	for _, format := range []string{"yaml", "json"} {
		data, err := os.ReadFile("testdata/catalog." + format)
		if err != nil {
			t.Fatal(err)
		}
		for range 10 {
			got, err := (Parser{}).Parse(t.Context(), data)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s got %+v, %v", format, got, err)
			}
		}
	}
}

func TestSupported(t *testing.T) {
	for _, version := range []string{"3.0.0", "3.0.1", "3.0.2", "3.0.4", "3.0.12"} {
		doc, err := (Parser{}).Parse(t.Context(), []byte(strings.Replace(minimal, "3.0.4", version, 1)))
		if err != nil || doc.OpenAPI != version || doc.Description != "" || len(doc.Operations) != 0 {
			t.Fatalf("%s: %+v %v", version, doc, err)
		}
	}
	for _, schema := range []string{
		`{"type":"object","properties":{"child":{"$ref":"#/components/schemas/Node"}}}`,
		`{"oneOf":[{"type":"integer","minimum":0,"exclusiveMinimum":true},{"type":"string"}]}`,
		`{"type":"object","properties":{"a/b~":{"type":"string"},"copy":{"$ref":"#/components/schemas/Node/properties/a~1b~0"}}}`,
	} {
		input := extra(`"components":{"schemas":{"Node":` + schema + `}}`)
		if _, err := (Parser{}).Parse(t.Context(), []byte(input)); err != nil {
			t.Error(schema, err)
		}
	}
}

func reject(t *testing.T, input string, want error) {
	t.Helper()
	got, err := (Parser{}).Parse(t.Context(), []byte(input))
	if !errors.Is(err, want) || !reflect.DeepEqual(got, Document{}) {
		t.Fatalf("got %+v, %v, want %v", got, err, want)
	}
	if strings.Contains(err.Error(), "PRIVATE") {
		t.Fatal("input leaked through error")
	}
}

func TestInvalid(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        error
	}{
		{"empty", "", ErrEmpty}, {"space", " \t\n", ErrEmpty},
		{"json", minimal[:len(minimal)-1] + ",}", ErrSyntax},
		{"yaml", "openapi: [PRIVATE", ErrSyntax},
		{"duplicate JSON", extra(`"open\u0061pi":"3.0.4"`), ErrSyntax},
		{"duplicate YAML", "openapi: 3.0.0\ninfo: {title: PRIVATE, title: test}", ErrSyntax},
		{"multiple YAML", "openapi: 3.0.3\n---\nopenapi: 3.0.3", ErrSyntax},
		{"alias", "openapi: 3.0.0\nx-a: &a [*a]", ErrSyntax},
		{"merge", "openapi: 3.0.3\ninfo: {<<: {title: demo}}", ErrSyntax},
		{"tag", "openapi: 3.0.3\nx-a: !private PRIVATE", ErrSyntax},
		{"missing version", `{}`, ErrVersion}, {"swagger", `{"swagger":"2.0"}`, ErrVersion},
		{"numeric", `{"openapi":3.0}`, ErrVersion},
		{"missing info", `{"openapi":"3.0.3","paths":{}}`, ErrInvalid},
		{"missing paths", `{"openapi":"3.0.12","info":{"title":"t","version":"1"}}`, ErrInvalid},
		{"title", strings.Replace(minimal, "Demo", "", 1), ErrInvalid},
		{"invalid type", strings.Replace(minimal, `"Demo"`, `["PRIVATE"]`, 1), ErrInvalid},
		{"unresolved", extra(`"components":{"schemas":{"A":{"$ref":"#/components/schemas/PRIVATE"}}}`), ErrReference},
		{"bad reference", extra(`"components":{"schemas":{"A":{"$ref":42}}}`), ErrReference},
		{"nested JSON", extra(`"x-data":` + strings.Repeat("[", 100) + "0" + strings.Repeat("]", 100)), ErrLimit},
		{"nodes", extra(`"x-data":[` + strings.Repeat("0,", maxNodes) + "0]"), ErrLimit},
		{"refs", extra(`"x-data":[` + strings.Repeat(`{"$ref":"#/info"},`, maxRefs) + `{"$ref":"#/info"}]`), ErrLimit},
	} {
		t.Run(tc.name, func(t *testing.T) { reject(t, tc.input, tc.want) })
	}
	for _, v := range []string{"2.0", "3.1.0", "3.2.0", "4.0.0", "3.0", "3.0.01", "3.0.x", "3.0.0-beta", "PRIVATE"} {
		reject(t, strings.Replace(minimal, "3.0.4", v, 1), ErrVersion)
	}
	for _, item := range []string{`null`, `{"get":null}`, `{"get":{}}`, `{"get":{"responses":{}}}`, `{"connect":{}}`, `{"PRIVATE":{}}`} {
		reject(t, strings.Replace(minimal, `"paths":{}`, `"paths":{"/PRIVATE":`+item+`}`, 1), ErrInvalid)
	}
}

func TestLimitsAndCancellation(t *testing.T) {
	data := []byte(minimal)
	if _, err := (Parser{MaxBytes: len(data)}).Parse(t.Context(), data); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int{-1, len(data) - 1, DefaultMaxBytes + 1} {
		if _, err := (Parser{MaxBytes: n}).Parse(t.Context(), data); !errors.Is(err, ErrLimit) {
			t.Error(err)
		}
	}
	reject(t, strings.Repeat(" ", DefaultMaxBytes+1), ErrLimit)
	deep := "openapi: 3.0.3\nx-a: " + strings.Repeat("[", 100) + "0" + strings.Repeat("]", 100)
	if _, err := (Parser{}).Parse(t.Context(), []byte(deep)); !errors.Is(err, ErrSyntax) && !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := (Parser{}).Parse(ctx, data); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestOffline(t *testing.T) {
	var hits, connections atomic.Int32
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits.Add(1) })
	observe := func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server := httptest.NewUnstartedServer(handler)
	server.Config.ConnState = observe
	server.Start()
	defer server.Close()
	tlsServer := httptest.NewUnstartedServer(handler)
	tlsServer.Config.ConnState = observe
	tlsServer.StartTLS()
	defer tlsServer.Close()
	file := filepath.Join(t.TempDir(), "PRIVATE.json")
	if err := os.WriteFile(file, []byte(`{"type":"string"}`), 0600); err != nil {
		t.Fatal(err)
	}
	// Exercise the loader policy independently, including a readable local file.
	loader := offlineLoader(t.Context())
	if loader.IsExternalRefsAllowed || loader.ReadFromURIFunc == nil {
		t.Fatal("missing offline reader")
	}
	for _, ref := range []string{server.URL + "/PRIVATE", tlsServer.URL, file, "file://" + file, "../PRIVATE.yaml", "urn:PRIVATE", "//example.invalid/PRIVATE"} {
		uri, err := url.Parse(ref)
		if err != nil {
			t.Fatal(err)
		}
		if data, err := loader.ReadFromURIFunc(loader, uri); data != nil || !errors.Is(err, ErrExternal) {
			t.Fatal("reader allowed external resource")
		}
		input := extra(fmt.Sprintf(`"components":{"schemas":{"S":{"type":"object","properties":{"a":{"$ref":%q}}}}}`, ref))
		reject(t, input, ErrExternal)
		reject(t, schemas(fmt.Sprintf(`"S":{"discriminator":{"propertyName":"kind","mapping":{"k":%q}}}`, ref)), ErrExternal)
		reject(t, "openapi: 3.0.4\npaths: {}\nx-a:\n  - $ref: '"+ref+"'", ErrExternal)
	}
	input := extra(fmt.Sprintf(`"servers":[{"url":%q}]`, server.URL))
	if _, err := (Parser{}).Parse(t.Context(), []byte(input)); err != nil {
		t.Fatal(err)
	}
	server.Close()
	tlsServer.Close()
	if hits.Load() != 0 || connections.Load() != 0 {
		t.Fatal("network request during parsing")
	}
}
