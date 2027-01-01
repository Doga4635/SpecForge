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

func parseAnalysisInput(t *testing.T, src string) Document {
	t.Helper()
	d, err := (Parser{}).Parse(t.Context(), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func analyze(t *testing.T, d Document) Analysis {
	t.Helper()
	got, err := Analyze(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func siteReasons(site Site) []Reason {
	var codes []Reason
	for _, d := range site.Diagnostics {
		codes = append(codes, d.Reason)
	}
	return codes
}

func TestLocatedFixtures(t *testing.T) {
	for _, name := range []string{"operations", "catalog", "schemas"} {
		var first Analysis
		for _, format := range []string{"json", "yaml"} {
			data, err := os.ReadFile("testdata/" + name + "." + format)
			if err != nil {
				t.Fatal(err)
			}
			d := parseAnalysisInput(t, string(data))
			original := parseAnalysisInput(t, string(data))
			got := analyze(t, d)
			if !reflect.DeepEqual(got.Capabilities, classify(t, d)) || !reflect.DeepEqual(original, d) {
				t.Fatal("classification changed or input mutated")
			}
			if format == "json" {
				first = got
			} else if !reflect.DeepEqual(first, got) {
				t.Fatal("fixture mismatch", name)
			}
			if name != "operations" {
				continue
			}
			get, put := got.Operations[0], got.Operations[1]
			if get.Generation != Supported || get.Validation != Limited || put.Generation != Unsupported || put.Validation != Limited {
				t.Fatal(get.Generation, get.Validation, put.Generation, put.Validation)
			}
			if !slices.Equal(put.Responses, []Support{Limited, NotApplicable, NotApplicable, NotApplicable}) {
				t.Fatal(put.Responses)
			}
			for i, in := range []string{"cookie", "header", "path", "query", "query"} {
				c := contextFor(t, d, put.Sites[i])
				if c.ParameterIn != in || c.ParameterName != original.Operations[1].Parameters[i].Name || c.Method != "PUT" || c.Path != "/items/{id}" {
					t.Fatal(c)
				}
			}
			for _, s := range []Site{get.Sites[3], put.Sites[5], put.Sites[7]} {
				if s.ID != 1 || s.Diagnostics[0].Definition != "#/schemas/nodes/0" || s.Diagnostics[0].Reason != "recursive_target" || contextFor(t, d, s).MediaType != "application/json" {
					t.Fatal(s)
				}
			}
			if put.Sites[5].Target != RequestGeneration || put.Sites[7].Target != ResponseValidation || !put.Sites[5].Required || put.Sites[6].ID != 0 {
				t.Fatal("request and response sites")
			}
			if h := contextFor(t, d, put.Sites[10]); h.Header != "X-Trace" || h.Status != "200" {
				t.Fatal(h)
			}
		}
	}
}

func TestLocatedSharedGraph(t *testing.T) {
	const input = `{"openapi":"3.0.4","info":{"title":"Test","version":"1"},"paths":{
 "/PRIVATE~a%20":{"get":{"responses":{
 "200":{"description":"OK","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Root"}},"text/plain":{"schema":{"$ref":"#/components/schemas/Root"}}}},
 "400":{"description":"Error","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Root"}}}}
 }}}},
 "components":{"schemas":{
 "Root":{"type":"object","properties":{
 "a/b~":{"type":"string","pattern":"[PRIVATE","example":"PRIVATE"},
 "left":{"type":"array","items":{"$ref":"#/components/schemas/Root/properties/a~1b~0"}},
 "right":{"type":"object","properties":{"leaf":{"$ref":"#/components/schemas/Root/properties/a~1b~0"}}}
 }}}}}`
	d := parseAnalysisInput(t, input)
	got := analyze(t, d)
	if strings.Contains(fmt.Sprint(got), "PRIVATE") {
		t.Fatal("untrusted diagnostic content")
	}
	op := got.Operations[0]
	if len(op.Sites) != 3 || op.Validation != Unsupported {
		t.Fatal(op)
	}
	for i, s := range op.Sites {
		codes := []Reason{"pattern_outside_scope"}
		if i == 1 {
			codes = append(codes, "media_outside_scope")
		}
		if !slices.Equal(siteReasons(s), codes) || s.Diagnostics[0].ID != 2 || s.Diagnostics[0].Definition != "#/schemas/nodes/1" {
			t.Fatal(s)
		}
	}
	if c := contextFor(t, d, op.Sites[0]); c.Fragment != "#/paths/~1PRIVATE~0a%2520/get/responses/200/content/application~1json/schema" {
		t.Fatal(c)
	}
	if contextFor(t, d, op.Sites[2]).Status != "400" {
		t.Fatal("merged statuses")
	}
}

func TestLocatedInlineHeader(t *testing.T) {
	d := parseAnalysisInput(t, pathsDocument(`"/x":{"get":{"responses":{"default":{"description":"OK","headers":{"X-Test":{"content":{"application/json":{"schema":{"type":"string","format":"custom"}}}}}}}}}`))
	site := analyze(t, d).Operations[0].Sites[0]
	c := contextFor(t, d, site)
	if c.Header != "X-Test" || c.Status != "default" || c.Fragment != "#/paths/~1x/get/responses/default/headers/X-Test/content/application~1json/schema" || site.Diagnostics[0].Definition != "#/schemas/nodes/0" || !slices.Equal(siteReasons(site), []Reason{"unknown_format", "content_encoding"}) {
		t.Fatal(site, c)
	}
}

func TestConcurrentAnalysis(t *testing.T) {
	data, err := os.ReadFile("testdata/operations.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d := parseAnalysisInput(t, string(data))
	want := analyze(t, d)
	for range 4 {
		t.Run("independent", func(t *testing.T) {
			t.Parallel()
			got := analyze(t, d)
			if !reflect.DeepEqual(got, want) {
				t.Fatal("unstable analysis")
			}
			got.Operations[0].Sites[3].Diagnostics[0].Reason = "changed"
			got.Operations[1].Responses[0] = Unknown
			got.Capabilities.Schemas[0].Findings[0].Reason = "changed"
			if !reflect.DeepEqual(want, analyze(t, d)) {
				t.Fatal("shared mutable output")
			}
		})
	}
}

func rejectReview(t *testing.T, ctx context.Context, d Document, want error, detail string) {
	t.Helper()
	got, err := Analyze(ctx, d)
	if !errors.Is(err, want) || !reflect.DeepEqual(got, Analysis{}) || !strings.Contains(err.Error(), detail) {
		t.Fatalf("expected empty analysis and %v, got error %v", want, err)
	}
}

func TestDiagnosticLimits(t *testing.T) {
	// Each use follows a root plus 19 edges to the same leaf.
	root := SchemaNode{ID: 1, Type: new("object")}
	for i := range 19 {
		root.Properties = append(root.Properties, NamedSchema{fmt.Sprint(i), Schema{ID: 2}})
	}
	doc := func(root SchemaNode, count int) Document {
		d := Document{Schemas: SchemaGraph{Nodes: []SchemaNode{root, {ID: 2, Type: new("boolean")}}}}
		for i := range count {
			d.Operations = append(d.Operations, Operation{Path: fmt.Sprintf("/%d", i), Method: "POST", RequestBody: &RequestBody{Content: []MediaType{{Name: "application/json", Schema: &Schema{ID: 1}}}}})
		}
		return d
	}
	extra := Operation{Path: "/extra", Method: "GET", Parameters: []Parameter{{In: "query", Style: "form", Schema: &Schema{ID: 2}}}}
	d := doc(root, 1000)
	analyze(t, d)
	d.Operations = append(d.Operations, extra)
	rejectReview(t, t.Context(), d, ErrLimit, "diagnostic traversal")
	// Eight generation restrictions per request and one extra unknown.
	root = SchemaNode{ID: 1, Type: new("string"), Nullable: new(true), Enum: []JSONValue{"null"}, Default: "null", Example: "null", ReadOnly: new(true), MinLength: new(uint64(0)), Pattern: new("["), Format: new("date")}
	d = doc(root, 1024)
	d.Schemas.Nodes[1].Type = nil
	if got := analyze(t, d); len(got.Operations[1023].Sites[0].Diagnostics) != 8 {
		t.Fatal("missing diagnostics")
	}
	d.Operations = append(d.Operations, extra)
	rejectReview(t, t.Context(), d, ErrLimit, "located diagnostics")
}

func TestAnalyzeFailure(t *testing.T) {
	d := parseAnalysisInput(t, pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"array","items":{"type":"string","pattern":"["}}}}}}}}`))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rejectReview(t, ctx, d, context.Canceled, "")
	// Count checks on a successful synchronous run. Cancel inside the last
	// child visit, before the final public context check.
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	count := &cancelDuringGraph{ctx, cancel, 0}
	if _, err := Analyze(count, d); err != nil {
		t.Fatal(err)
	}
	rejectReview(t, &cancelDuringGraph{ctx, cancel, -count.remaining - 1}, d, context.Canceled, "")
	d.Schemas.Nodes[0].Items.ID = 0
	rejectReview(t, t.Context(), d, ErrGraph, "")
}

func contextFor(t *testing.T, d Document, s Site) UsageContext {
	t.Helper()
	c, err := s.Context(d)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestContextMissingLocation(t *testing.T) {
	d := parseAnalysisInput(t, pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{}}}}}}`))
	site := analyze(t, d).Operations[0].Sites[0]
	d.Operations[0].Responses[0].Content = nil
	if c, err := site.Context(d); !errors.Is(err, ErrGraph) || c != (UsageContext{}) {
		t.Fatal("missing media location")
	}
}

func TestContextAssociation(t *testing.T) {
	d := parseAnalysisInput(t, pathsDocument(`"/x":{"post":{"requestBody":{"content":{"application/json":{"schema":{"type":"integer"}}}},"responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"type":"string"}}}}}}}`))
	site := analyze(t, d).Operations[0].Sites[0]
	check := func(s Site) {
		t.Helper()
		if c, err := s.Context(d); !errors.Is(err, ErrGraph) || c != (UsageContext{}) {
			t.Errorf("accepted mismatched site %v", s.Location)
		}
	}
	check(Site{})
	changed := site
	changed.Operation = -1
	check(changed)
	changed = site
	changed.Target = ResponseValidation
	check(changed)
	changed = site
	changed.Location = "/parameters/0"
	check(changed)
	media := d.Operations[0].RequestBody.Content
	media[0].Schema = d.Operations[0].Responses[0].Content[0].Schema
	check(site)
	media[0].Schema = nil
	check(site)
}

func TestContextPointerBudget(t *testing.T) {
	const prefix = "/paths/~1x/get/responses/200/content/"
	media := strings.Repeat("a", maxPointerBytes-len(prefix))
	parse := func(name string) Document {
		return parseAnalysisInput(t, pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","content":{"`+name+`":{}}}}}}`))
	}
	d := parse(media)
	if c := contextFor(t, d, analyze(t, d).Operations[0].Sites[0]); c.Fragment != "#"+prefix+media {
		t.Fatal("unexpected location")
	}
	d = parse(media + "a")
	if c, err := analyze(t, d).Operations[0].Sites[0].Context(d); !errors.Is(err, ErrLimit) || c != (UsageContext{}) {
		t.Fatal("unbounded effective pointer")
	}
}

func TestContextEscapedIdentifiers(t *testing.T) {
	d := Document{Schemas: SchemaGraph{Nodes: []SchemaNode{{ID: 1, Type: new("string")}}}, Operations: []Operation{{
		Method: "GET", Path: "/café/{id}",
		Parameters: []Parameter{{In: "query", Name: "ü/~%", Style: "form", Schema: &Schema{ID: 1}}},
		Responses:  []Response{{Key: "default", Headers: []Header{{Name: "X/~%雪", Content: []MediaType{{Name: "application/x~雪", Schema: &Schema{ID: 1}}}}}}},
	}}}
	op := analyze(t, d).Operations[0]
	p := contextFor(t, d, op.Sites[0])
	if p.ParameterName != "ü/~%" || p.Fragment != "#/paths/~1caf%C3%A9~1%7Bid%7D/get/parameters/0/schema" {
		t.Fatal(p)
	}
	h := contextFor(t, d, op.Sites[1])
	if h.Header != "X/~%雪" || h.Fragment != "#/paths/~1caf%C3%A9~1%7Bid%7D/get/responses/default/headers/X~1~0%25%E9%9B%AA/content/application~1x~0%E9%9B%AA/schema" {
		t.Fatal(h)
	}
}

func TestOperationDiagnosticLimit(t *testing.T) {
	// Each non-JSON media entry with no schema emits two operation rules,
	// even though it has no graph root to visit.
	content := make([]MediaType, 4096)
	for i := range content {
		content[i].Name = fmt.Sprintf("text/x-%d", i)
	}
	body := &RequestBody{Content: content}
	d := Document{Operations: []Operation{{RequestBody: body}}}
	if sites := analyze(t, d).Operations[0].Sites; len(sites) != 4096 || len(sites[4095].Diagnostics) != 2 {
		t.Fatal("unexpected site accounting")
	}
	body.Content = append(body.Content, MediaType{Name: "application/json"})
	rejectReview(t, t.Context(), d, ErrLimit, "located diagnostics")
}
