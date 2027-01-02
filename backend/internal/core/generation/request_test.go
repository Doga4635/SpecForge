package generation

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

func parseRequest(t testing.TB, source string) spec.Document {
	t.Helper()
	d, err := (spec.Parser{}).Parse(t.Context(), []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func requestDoc(t testing.TB, path, params, body string) spec.Document {
	t.Helper()
	if body != "" {
		body = `,"requestBody":` + body
	}
	return parseRequest(t, fmt.Sprintf(`{"openapi":"3.0.3","info":{"title":"T","version":"1"},"paths":{%q:{"post":{"parameters":[%s]%s,"responses":{"204":{"description":"ok"}}}}}}`, path, params, body))
}

func logical(t testing.TB, raw string) Value {
	t.Helper()
	v, err := NewValue(spec.JSONValue(raw))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func operationInput(d spec.Document) RequestInput {
	op := d.Operations[0]
	return RequestInput{Operation: Operation{op.Path, op.Method}}
}

func binding(t testing.TB, d spec.Document, pos int, raw string) ParameterInput {
	t.Helper()
	p := d.Operations[0].Parameters[pos]
	s := p.Schema
	if s == nil {
		s = p.Content[0].Schema
	}
	input := ParameterInput{In: p.In, Name: p.Name}
	if s != nil {
		input.Schema = s.ID
	}
	if raw == "" {
		input.Generate = true
	} else {
		input.Value = logical(t, raw)
	}
	return input
}

func rejectRequest(t testing.TB, r RequestResult, status CandidateStatus, code Code) {
	t.Helper()
	if r.Status != status || r.Diagnostic.Code != code || r.Reason == "" || !reflect.DeepEqual(r.Request, Request{}) || r.Path != "" || r.Query != nil || r.Headers != nil || r.Origins != nil {
		t.Fatalf("unexpected result %+v", r)
	}
	if code != "" && (r.Diagnostic.Validate() != nil || len(r.Diagnostic.Message()) > 128 || strings.Contains(r.Diagnostic.Message(), "secret")) {
		t.Fatal("diagnostic", r.Diagnostic)
	}
}

const mixedParams = `{"name":"id","in":"query","schema":{"type":"integer"}},{"name":"id","in":"path","required":true,"schema":{"type":"string"}},{"name":"X-Trace","in":"header","schema":{"type":"boolean"}},{"name":"a +","in":"query","explode":false,"schema":{"type":"string"}}`
const jsonBody = `{"required":true,"content":{"text/plain":{},"application/json":{"schema":{"type":"object","required":["id","server"],"properties":{"id":{"type":"integer","minimum":42},"server":{"type":"string","readOnly":true}}}}}}`

func mixed(t testing.TB) (spec.Document, RequestInput) {
	d := requestDoc(t, "/v1/{id}/copy/{id}", mixedParams, jsonBody)
	in := operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 3, "18446744073709551617"), binding(t, d, 1, `"a +%?#🌱"`), binding(t, d, 2, `" +%2F/?&=#🌱"`), binding(t, d, 0, "")}
	in.Body = &ValueInput{Schema: d.Operations[0].RequestBody.Content[0].Schema.ID, Generate: true}
	return d, in
}

func TestBuildRequest(t *testing.T) {
	d, in := mixed(t)
	before, original := mixed(t)
	g := session(t, d, Config{})
	r := g.BuildRequest(t.Context(), 0, in)
	const want = "/v1/a%20%2B%25%3F%23%F0%9F%8C%B1/copy/a%20%2B%25%3F%23%F0%9F%8C%B1"
	if r.Status != Generated || r.Path != want || r.Request.Operation != in.Operation ||
		!slices.Equal(r.Query, []Field{{"a%20%2B", "%20%2B%252F%2F%3F%26%3D%23%F0%9F%8C%B1"}, {"id", "18446744073709551617"}}) ||
		!slices.Equal(r.Headers, []Field{{"X-Trace", "false"}}) || r.Request.Body.JSON() != `{"id":42}` || r.Request.MediaType != "application/json" || len(r.Origins) != 5 || r.Origins[4].Site != 5 || r.Request.Parameters[1].JSON() != `"a +%?#🌱"` {
		t.Fatalf("%+v", r)
	}
	if !reflect.DeepEqual(before, d) || !reflect.DeepEqual(in, original) {
		t.Fatal("mutated input")
	}
	slices.Reverse(in.Parameters)
	other := session(t, d, Config{})
	again := other.BuildRequest(t.Context(), 0, in)
	if !reflect.DeepEqual(again, r) || *g.work.remaining != *other.work.remaining || *g.output.remaining != *other.output.remaining || *g.serialized.remaining != *other.serialized.remaining {
		t.Fatal("unstable")
	}
	r.Query[0] = Field{}
	r.Headers[0] = Field{}
	r.Request.Parameters[0] = Value{}
	r.Origins[0] = Origin{}
	if !reflect.DeepEqual(g.BuildRequest(t.Context(), 0, in), again) {
		t.Fatal("aliased result")
	}
}

func TestRequestYAML(t *testing.T) {
	const yaml = `openapi: 3.0.3
info: {title: T, version: "1"}
paths:
  /v1/{id}:
    parameters:
      - {name: id, in: path, required: true, schema: {$ref: '#/components/schemas/ID'}}
    post:
      parameters:
        - {name: q, in: query, schema: {$ref: '#/components/schemas/ID'}}
      responses: {'204': {description: ok}}
components:
  schemas: {ID: {type: integer, minimum: 9007199254740993}}
`
	const source = `{"components":{"schemas":{"ID":{"minimum":9007199254740993,"type":"integer"}}},"openapi":"3.0.3","info":{"title":"T","version":"1"},"paths":{"/v1/{id}":{"post":{"parameters":[{"in":"query","name":"q","schema":{"$ref":"#/components/schemas/ID"}},{"in":"path","name":"id","required":true,"schema":{"$ref":"#/components/schemas/ID"}}],"responses":{"204":{"description":"ok"}}}}}}`
	var previous RequestResult
	for i, src := range []string{source, yaml} {
		d := parseRequest(t, src)
		in := operationInput(d)
		in.Parameters = []ParameterInput{binding(t, d, 0, ""), binding(t, d, 1, "")}
		r := session(t, d, Config{}).BuildRequest(t.Context(), 0, in)
		if r.Status != Generated || r.Path != "/v1/9007199254740993" || !slices.Equal(r.Query, []Field{{"q", "9007199254740993"}}) || i > 0 && !reflect.DeepEqual(previous, r) {
			t.Fatal(r)
		}
		previous = r
	}
}

func TestRequestAssociation(t *testing.T) {
	d, in := mixed(t)
	for _, tc := range []struct {
		edit func(*RequestInput)
		code Code
	}{
		{func(i *RequestInput) { i.Operation.Method = "GET" }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].In = "cookie" }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].Name = "unknown" }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].Schema++ }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].Generate = true }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].Value = Value{} }, InconsistentInput},
		{func(i *RequestInput) { i.Parameters[0].Value = logical(t, `"42"`) }, InvalidValue},
		{func(i *RequestInput) { i.Parameters = append(i.Parameters, i.Parameters[0]) }, ConflictingInput},
		{func(i *RequestInput) { i.Parameters = nil }, MissingInput},
		{func(i *RequestInput) { i.Body = nil }, MissingInput},
		{func(i *RequestInput) { i.MediaType = "absent" }, InconsistentInput},
		{func(i *RequestInput) { i.Body.Schema++ }, InconsistentInput},
		{func(i *RequestInput) { i.Body.Generate = false; i.Body.Value = logical(t, `{"id":41}`) }, InvalidValue},
	} {
		_, bad := mixed(t)
		tc.edit(&bad)
		g := session(t, d, Config{})
		first := g.BuildRequest(t.Context(), 0, bad)
		rejectRequest(t, first, Inconsistent, tc.code)
		if !reflect.DeepEqual(first, g.BuildRequest(t.Context(), 0, bad)) {
			t.Fatal("unstable failure")
		}
	}
	g := session(t, d, Config{})
	for _, index := range []int{-1, 1} {
		rejectRequest(t, g.BuildRequest(t.Context(), index, in), Inconsistent, InconsistentInput)
	}
	in.MediaType = "text/plain"
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedSerialization)
}

func TestRequestBody(t *testing.T) {
	for _, tc := range []struct{ schema, raw string }{
		{`{"type":"string","nullable":true}`, "null"},
		{`{"type":"array","items":{"type":"number"}}`, "[]"},
		{`{"type":"object"}`, "{}"},
		{`{"type":"string"}`, `""`},
		{`{"type":"number"}`, "1e-400"},
		{`{"type":"number"}`, "0.12345678901234567890123456789"},
	} {
		d := requestDoc(t, "/x", "", `{"content":{"Application/JSON":{"schema":`+tc.schema+`}}}`)
		in := operationInput(d)
		g := session(t, d, Config{})
		absent := g.BuildRequest(t.Context(), 0, in)
		if absent.Status != Generated || absent.Request.Body.raw != "" || absent.Request.MediaType != "" || absent.Path != "/x" {
			t.Fatal(absent)
		}
		in.Body = &ValueInput{Schema: 1, Value: logical(t, tc.raw)}
		r := g.BuildRequest(t.Context(), 0, in)
		if r.Status != Generated || string(r.Request.Body.raw) != tc.raw || r.Request.MediaType != "Application/JSON" || len(r.Headers) > 0 {
			t.Fatal(r)
		}
	}
	d := requestDoc(t, "/x", "", "")
	in := operationInput(d)
	in.Body = &ValueInput{Schema: 1, Generate: true}
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Inconsistent, InconsistentInput)
	d = requestDoc(t, "/x", "", `{"content":{"application/xml":{"schema":{"type":"string"}}}}`)
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedSerialization)
}

func encodedString(t testing.TB, s string) Value {
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return logical(t, string(data))
}

func TestRequestRestrictions(t *testing.T) {
	d := requestDoc(t, "/x", "", `{"content":{"text/plain":{"schema":{"type":"object"}},"Application/JSON":{"schema":{"type":"integer"}}}}`)
	in := operationInput(d)
	in.Body = &ValueInput{Schema: 1, Generate: true}
	g := session(t, d, Config{})
	in.MediaType = "Application/JSON"
	if r := g.BuildRequest(t.Context(), 0, in); r.Status != Generated || r.Request.Body.raw != "0" {
		t.Fatal(r)
	}
	in.Body = nil
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, InconsistentInput)
	d = requestDoc(t, "/x", "", `{"content":{"application/json":{"schema":{"type":"object"}}}}`)
	in.MediaType = ""
	in.Body = &ValueInput{Schema: 1, Value: logical(t, `{"nested":[]}`)}
	rejectRequest(t, session(t, d, Config{Depth: 1}).BuildRequest(t.Context(), 0, in), Exhausted, LimitReached)
	d = requestDoc(t, "/x", "", `{"content":{"application/json":{"schema":{"type":"number","multipleOf":0.1}}}}`)
	in.Body.Value = logical(t, "0.3")
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedCapability)
	d = requestDoc(t, "/x", `{"name":"q","in":"query","schema":{"type":"integer","minimum":1,"maximum":0}}`, "")
	in = operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 0, "")}
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Unsatisfiable, StrategyLimitation)
	d = requestDoc(t, "/x", `{"name":"bad name","in":"header","schema":{"type":"string"}}`, "")
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, operationInput(d)), Inconsistent, UnsafeEncoding)
}

func TestRequestSharedResources(t *testing.T) {
	d := requestDoc(t, "/", queryParam, "")
	in := operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 0, `"a"`)}
	g := session(t, d, Config{TotalBytes: 10, Diagnostics: 1})
	for range 4 {
		expect(t, g.Generate(t.Context(), 0, 1), Generated, `""`)
	}
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Exhausted, LimitReached)
	if *g.output.remaining != 2 || *g.serialized.remaining != 10 {
		t.Fatal("debits")
	}
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Exhausted, "")
	g = session(t, d, Config{})
	*g.origins.remaining = 1
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Exhausted, LimitReached)
	if *g.output.remaining != 1<<20 || *g.serialized.remaining != 1<<20 {
		t.Fatal("partial debit")
	}
	in.Parameters = make([]ParameterInput, maxRecords+1)
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, InconsistentInput)
}

func TestHeaderEligibility(t *testing.T) {
	for _, name := range []string{"X-Trace", "x-TrAcE", "X-Tenant-ID", "Authorization", "Host"} {
		for _, required := range []bool{true, false} {
			param := fmt.Sprintf(`{"name":%q,"in":"header","required":%t,"schema":{"type":"string"}}`, name, required)
			d := requestDoc(t, "/x", param, "")
			g := session(t, d, Config{})
			op := g.analysis.Operations[0]
			if op.Generation != spec.Supported || op.Sites[0].Eligibility != spec.Supported {
				t.Fatalf("unexpected capability for %s", name)
			}
			in := operationInput(d)
			omitted := g.BuildRequest(t.Context(), 0, in)
			if required {
				rejectRequest(t, omitted, Inconsistent, MissingInput)
			} else if omitted.Status != Generated || len(omitted.Headers) != 0 || omitted.Request.Parameters[0] != (Value{}) {
				t.Fatal("optional omission")
			}
			in.Parameters = []ParameterInput{binding(t, d, 0, `"secret"`)}
			r := g.BuildRequest(t.Context(), 0, in)
			if strings.EqualFold(name, "X-Trace") {
				if r.Status != Generated || !slices.Equal(r.Headers, []Field{{name, "secret"}}) {
					t.Fatal("allowed header")
				}
				continue
			}
			rejectRequest(t, r, Unsupported, UnsupportedSerialization)
			if r.Reason != "header_not_allowed" || r.Diagnostic.Site != 1 || r.Diagnostic.Finding != 0 || r.Definition != 1 {
				t.Errorf("lost header policy scope: %s", r.Reason)
			}
		}
	}
}

func TestRequestWitnessGaps(t *testing.T) {
	for _, tc := range []struct {
		path, param string
		explicit    string
		code        Code
	}{
		{"/{id}", pathParam, `""`, UnsafeEncoding},
		{"/{id}", strings.Replace(pathParam, `"type":"string"`, `"type":"string","enum":["/","ok"]`, 1), `"/"`, UnsafeEncoding},
		{"/.{id}", strings.Replace(pathParam, `"type":"string"`, `"type":"string","enum":[".","ok"]`, 1), `"."`, UnsafeEncoding},
		{"/x", strings.Replace(queryParam, `"type":"string"`, `"type":"string","nullable":true`, 1), "null", UnsupportedSerialization},
		{"/x", strings.Replace(traceParam, `"type":"string"`, `"type":"string","enum":["a\nb","ok"]`, 1), `"a\nb"`, UnsafeEncoding},
	} {
		d := requestDoc(t, tc.path, tc.param, "")
		g := session(t, d, Config{})
		in := operationInput(d)
		in.Parameters = []ParameterInput{binding(t, d, 0, "")}
		r := g.BuildRequest(t.Context(), 0, in)
		if r.Status != Inconclusive || r.Reason != "unencodable_witness" {
			t.Errorf("generated %s classified as %s/%s", tc.explicit, r.Status, r.Reason)
			continue
		}
		rejectRequest(t, r, Inconclusive, StrategyLimitation)
		if r.Diagnostic.Site != 1 || r.Definition != 1 {
			t.Fatal("missing witness location")
		}
		in.Parameters[0] = binding(t, d, 0, tc.explicit)
		status := Inconsistent
		if tc.code == UnsupportedSerialization {
			status = Unsupported
		}
		rejectRequest(t, g.BuildRequest(t.Context(), 0, in), status, tc.code)
		in.Parameters[0] = binding(t, d, 0, `"ok"`)
		if r := g.BuildRequest(t.Context(), 0, in); r.Status != Generated {
			t.Fatal("safe alternative rejected", r.Status)
		}
	}
}

func TestStrictStrategyBoundary(t *testing.T) {
	d := requestDoc(t, "/", `{"name":"n","in":"query","required":true,"schema":{"type":"integer","minimum":0,"maximum":2,"enum":[0,2]}}`, jsonBody)
	in := operationInput(d)
	in.Body = &ValueInput{Schema: d.Operations[0].RequestBody.Content[0].Schema.ID, Generate: true}
	g := session(t, d, Config{})
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, MissingInput)
	for _, v := range []string{"-1", "3", "1", `"0"`} {
		in.Parameters = []ParameterInput{binding(t, d, 0, v)}
		rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, InvalidValue)
	}
	in.Parameters = []ParameterInput{binding(t, d, 0, "2")}
	in.Body.Generate = false
	in.Body.Value = logical(t, "{}")
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, InvalidValue)
	in.Body.Value = logical(t, `{"id":42}`)
	r := g.BuildRequest(t.Context(), 0, in)
	if r.Status != Generated || !slices.Equal(r.Query, []Field{{"n", "2"}}) {
		t.Fatal(r)
	}
}

func TestMixedRequestDebits(t *testing.T) {
	d, in := mixed(t)
	const path = "/v1/a%20%2B%25%3F%23%F0%9F%8C%B1/copy/a%20%2B%25%3F%23%F0%9F%8C%B1"
	const query = "?a%20%2B=%20%2B%252F%2F%3F%26%3D%23%F0%9F%8C%B1&id=18446744073709551617"
	const wire = len("POST" + path + query + "X-Trace: false\r\n" + "application/json" + `{"id":42}`)
	const logicalBytes = len(`false"a +%?#🌱"" +%2F/?&=#🌱"18446744073709551617{"id":42}`)
	for _, delta := range []int{-1, 0, 1} {
		g := session(t, d, Config{TotalBytes: wire + delta})
		other := *g
		r := other.BuildRequest(t.Context(), 0, in)
		if delta < 0 {
			rejectRequest(t, r, Exhausted, LimitReached)
			if *g.output.remaining != wire-1 || *g.serialized.remaining != wire-1 || *g.origins.remaining != maxBytes || *g.work.remaining == 20000 {
				t.Fatal("partial debit or refunded work")
			}
			continue
		}
		if r.Status != Generated || *g.serialized.remaining != delta || *g.output.remaining != wire+delta-logicalBytes {
			t.Fatal("request costs", r.Status, *g.output.remaining, *g.serialized.remaining)
		}
		expect(t, g.Generate(t.Context(), 0, 1), Generated, "false")
		if *other.output.remaining != wire+delta-logicalBytes-5 || *other.serialized.remaining != delta {
			t.Fatal("standalone charging")
		}
		rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Exhausted, LimitReached)
	}
}

func TestRequestFailureLocation(t *testing.T) {
	d := requestDoc(t, "/x", "", `{"required":true,"content":{"application/json":{"schema":{"type":"integer"}}}}`)
	c := session(t, d, Config{}).BuildRequest(t.Context(), 0, operationInput(d))
	rejectRequest(t, c, Inconsistent, MissingInput)
	if c.Diagnostic.Site != 1 || c.Definition != 1 {
		t.Error("missing unique body location")
	}
	d = requestDoc(t, "/{id}suffix", pathParam, "")
	in := operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 0, `"a"`)}
	c = session(t, d, Config{TotalBytes: len("POST/a")}).BuildRequest(t.Context(), 0, in)
	rejectRequest(t, c, Exhausted, LimitReached)
	if c.Diagnostic.Site != 0 || c.Definition != 0 {
		t.Error("literal charged to previous slot")
	}
}

func TestMixedDotSegment(t *testing.T) {
	first := strings.Replace(pathParam, `"type":"string"`, `"type":"string","enum":[".","ok"]`, 1)
	d := requestDoc(t, "/{id}{next}", first+","+strings.Replace(pathParam, "id", "next", 1), "")
	in := operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 0, ""), binding(t, d, 1, `"."`)}
	r := session(t, d, Config{}).BuildRequest(t.Context(), 0, in)
	rejectRequest(t, r, Inconclusive, StrategyLimitation)
	if r.Diagnostic.Site != 1 || r.Definition != 1 {
		t.Fatal("misattributed generated dot")
	}
}

func TestRequestDefensiveLimits(t *testing.T) {
	for _, g := range []*Generator{nil, {}} {
		rejectRequest(t, g.BuildRequest(t.Context(), 0, RequestInput{}), Inconsistent, "")
	}
	// Exercise the independent context pointer ceiling on prepared metadata.
	long := requestDoc(t, "/x", queryParam, "")
	long.Paths[0] = "/" + strings.Repeat("a", 8192)
	long.Operations[0].Path = long.Paths[0]
	input := operationInput(long)
	input.Parameters = []ParameterInput{binding(t, long, 0, "")}
	got := session(t, long, Config{}).BuildRequest(t.Context(), 0, input)
	rejectRequest(t, got, Exhausted, LimitReached)
	if got.Reason != "location_limit" || got.Diagnostic.Site != 1 || got.Definition != 1 {
		t.Fatal("lost location scope")
	}

	d, in := mixed(t)
	in.Parameters[0].Name = strings.Repeat("a", spec.DefaultMaxBytes+1)
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Inconsistent, InconsistentInput)
	for _, tc := range []struct {
		param, body string
		limit       int
	}{
		{queryParam, "", len("POST?")},
		{traceParam, "", len("POSTX-Trace: x\r")},
		{"", jsonBody, len("POST/xapplication/jso")},
		{"", "", len("POST")},
	} {
		d := requestDoc(t, "/x", tc.param, tc.body)
		in := operationInput(d)
		if tc.param != "" {
			in.Parameters = []ParameterInput{binding(t, d, 0, `"x"`)}
		}
		if tc.body != "" {
			in.Body = &ValueInput{Schema: 1, Generate: true}
		}
		g := session(t, d, Config{TotalBytes: tc.limit})
		r := g.BuildRequest(t.Context(), 0, in)
		rejectRequest(t, r, Exhausted, LimitReached)
		if r.Reason != "serialized_limit" || *g.serialized.remaining != tc.limit || *g.output.remaining != tc.limit || *g.origins.remaining != maxBytes {
			t.Fatal("failed reservation", r.Reason)
		}
	}
}
