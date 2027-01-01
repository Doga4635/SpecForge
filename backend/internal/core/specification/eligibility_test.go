package specification

import (
	"slices"
	"strings"
	"testing"
)

func TestOperationEligibility(t *testing.T) {
	const (
		ok       = `"200":{"description":"ok","content":{"application/json":{"schema":{"type":"integer"}}}}`
		empty    = `"204":{"description":"empty"}`
		other    = `"400":{"description":"other","content":{"text/plain":{"schema":{"type":"string"}}}}`
		body     = `"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"integer"}}}},`
		optional = `"parameters":[{"name":"q","in":"query","schema":{"type":"string","pattern":"x"}}],`
		required = `"parameters":[{"name":"q","in":"query","required":true,"schema":{"type":"string","pattern":"x"}}],`
	)
	for _, tc := range []struct {
		name, request, responses string
		generation, validation   Support
		statuses                 []Support
	}{
		{"simple", body, ok, Supported, Supported, []Support{Supported}},
		{"empty", "", empty, NotApplicable, NotApplicable, []Support{NotApplicable}},
		{"optional parameter", optional, ok, Limited, Supported, []Support{Supported}},
		{"required parameter", required, ok, Unsupported, Supported, []Support{Supported}},
		{"optional body", `"requestBody":{"content":{"text/plain":{"schema":{"type":"string"}}}},`, ok, Limited, Supported, []Support{Supported}},
		{"required body", `"requestBody":{"required":true,"content":{"text/plain":{"schema":{"type":"string"}}}},`, ok, Unsupported, Supported, []Support{Supported}},
		{"media alternatives", `"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object"}},"text/plain":{}}},`, `"200":{"description":"ok","content":{"application/json":{"schema":{"type":"object"}},"text/plain":{}}}`, Limited, Limited, []Support{Limited}},
		{"status alternatives", body, other + "," + ok, Supported, Limited, []Support{Supported, Unsupported}},
		{"unknown schema", `"requestBody":{"required":true,"content":{"application/json":{}}},`, `"200":{"description":"ok","content":{"application/json":{}}}`, Unknown, Unknown, []Support{Unknown}},
		{"response range", body, `"2XX":{"description":"ok","content":{"application/json":{"schema":{"type":"boolean"}}}}`, Supported, Unknown, []Support{Unknown}},
		{"directional", `"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"string","readOnly":true}}}},`, other, Limited, Unsupported, []Support{Unsupported}},
		{"optional child", `"requestBody":{"required":true,"content":{"application/json":{"schema":{"type":"object","properties":{"q":{"type":"string","pattern":"x"}}}}}},`, ok, Unsupported, Supported, []Support{Supported}},
		{"structured", `"parameters":[{"in":"query","name":"q","required":true,"schema":{"type":"object"}}],`, ok, Unsupported, Supported, []Support{Supported}},
		{"unknown and unsupported", `"requestBody":{"required":true,"content":{"application/json":{},"text/plain":{}}},`, other, Unknown, Unsupported, []Support{Unsupported}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := parseAnalysisInput(t, pathsDocument(`"/test":{"post":{`+tc.request+`"responses":{`+tc.responses+`}}}`))
			op := analyze(t, d).Operations[0]
			if op.Generation != tc.generation || op.Validation != tc.validation || !slices.Equal(op.Responses, tc.statuses) {
				t.Fatal(op)
			}
			for _, site := range op.Sites {
				if site.Eligibility != Supported && len(site.Diagnostics) == 0 {
					t.Fatal("missing reason")
				}
				if contextFor(t, d, site).Path != "/test" {
					t.Fatal("wrong context")
				}
			}
		})
	}
}

func TestAnalysisRejectsInvalidAssociations(t *testing.T) {
	d := Document{Schemas: SchemaGraph{Nodes: []SchemaNode{{ID: 1, Type: new("string")}}}, Operations: []Operation{{Parameters: []Parameter{{Schema: &Schema{ID: 1}, Content: []MediaType{{}}}}}}}
	rejectReview(t, t.Context(), d, ErrGraph, "")
}

func TestAlternativeCoverage(t *testing.T) {
	for _, tc := range []struct{ a, b, want Support }{
		{Supported, Limited, Limited}, {Supported, Unknown, Limited}, {Supported, Unsupported, Limited},
		{Limited, Unknown, Limited}, {Limited, Unsupported, Limited}, {Unknown, Unsupported, Unknown},
		{Unknown, Unknown, Unknown}, {Unsupported, Unsupported, Unsupported},
		{NotApplicable, Supported, Supported}, {NotApplicable, Limited, Limited},
		{NotApplicable, Unknown, Unknown}, {NotApplicable, Unsupported, Unsupported},
	} {
		if alternatives(tc.a, tc.b) != tc.want || alternatives(tc.b, tc.a) != tc.want {
			t.Fatalf("alternatives %d and %d", tc.a, tc.b)
		}
	}
}

func TestMandatoryChecks(t *testing.T) {
	const body = `"content":{"application/json":{"schema":{"type":"string"}}}`
	const header = `"headers":{"X-ID":{"required":true,"schema":{"type":"string","pattern":"x"}}}`
	const bad = `"200":{"description":"ok",` + body + `,` + header + `}`
	const fallback = `"default":{"description":"other",` + body + `}`
	const parameter = `"parameters":[{"name":"id","in":"query","required":true,"schema":{"type":"string","pattern":"x"}}],`
	for _, tc := range []struct {
		name, params, responses string
		generation, validation  Support
		levels                  []Support
	}{
		{"required parameter", parameter, fallback, Unsupported, Supported, []Support{Supported}},
		{"required header", "", bad, Supported, Unsupported, []Support{Unsupported}},
		{"unknown required header", "", strings.Replace(bad, `"type":"string","pattern":"x"`, `"type":"string","format":"custom"`, 1), Supported, Unknown, []Support{Unknown}},
		{"separate default", "", bad + "," + fallback, Supported, Limited, []Support{Unsupported, Supported}},
		{"optional header", "", strings.Replace(bad, `"required":true`, `"required":false`, 1), Supported, Limited, []Support{Limited}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := parseAnalysisInput(t, pathsDocument(`"/x":{"post":{`+tc.params+`"requestBody":{"required":true,`+body+`},"responses":{`+tc.responses+`}}}`))
			op := analyze(t, d).Operations[0]
			if op.Generation != tc.generation || op.Validation != tc.validation || !slices.Equal(op.Responses, tc.levels) {
				t.Fatal(op.Generation, op.Validation, op.Responses)
			}
		})
	}
}

func TestNoInputOrBodyChecks(t *testing.T) {
	d := parseAnalysisInput(t, pathsDocument(`"/api/products":{"get":{"responses":{"204":{"description":"empty"},"default":{"description":"other","content":{"application/json":{"schema":{"type":"string"}}}}}}}`))
	op := analyze(t, d).Operations[0]
	if op.Generation != NotApplicable || op.Validation != Supported || !slices.Equal(op.Responses, []Support{NotApplicable, Supported}) {
		t.Fatal(op)
	}
}
