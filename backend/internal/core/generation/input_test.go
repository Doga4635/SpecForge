package generation

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

func fixture(t *testing.T, name string) spec.Document {
	t.Helper()
	data, err := os.ReadFile("../specification/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	d, err := (spec.Parser{}).Parse(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPrepare(t *testing.T) {
	a, err := Prepare(t.Context(), fixture(t, "catalog.yaml"))
	if err != nil || a.Operations[0].Generation != spec.NotApplicable {
		t.Fatal("input-free operation", err)
	}
	d := fixture(t, "operations.json")
	a, err = Prepare(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	get, put := a.Operations[0], a.Operations[1]
	if get.Generation != spec.Supported || get.Sites[1].ID != 3 || put.Generation != spec.Unsupported || put.Validation != spec.Limited || len(put.Responses) != 4 {
		t.Fatal("changed request or response assessment")
	}
	site := put.Sites[5]
	usage, err := site.Context(d)
	if err != nil || usage.Method != "PUT" || usage.Path != "/items/{id}" || usage.MediaType != "application/json" || site.Location != "/requestBody/content/0" || site.ID != 1 || site.Target != spec.RequestGeneration || site.Diagnostics[0].Definition != "#/schemas/nodes/0" {
		t.Fatal("lost request body provenance", err)
	}
	other, err := Prepare(t.Context(), fixture(t, "operations.yaml"))
	if err != nil || !reflect.DeepEqual(a, other) {
		t.Fatal("encoding changed analysis", err)
	}
	site.Diagnostics[0].Definition = "changed"
	again, err := Prepare(t.Context(), d)
	if err != nil || !reflect.DeepEqual(again, other) || !reflect.DeepEqual(d, fixture(t, "operations.yaml")) {
		t.Fatal("shared analysis or changed input", err)
	}
}

func rejected(t *testing.T, ctx context.Context, d spec.Document, want error) {
	t.Helper()
	got, err := Prepare(ctx, d)
	if !errors.Is(err, want) || !reflect.DeepEqual(got, spec.Analysis{}) {
		t.Fatalf("want empty analysis and %v, got %v", want, err)
	}
}

func TestPrepareInconsistent(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*spec.Document)
	}{
		{"version", func(d *spec.Document) { d.OpenAPI = "3.1.0" }},
		{"missing metadata", func(d *spec.Document) { d.Title = "" }},
		{"path order", func(d *spec.Document) { d.Paths = append(d.Paths, d.Paths[0]) }},
		{"unknown path", func(d *spec.Document) { d.Operations[0].Path = "/other" }},
		{"method", func(d *spec.Document) { d.Operations[0].Method = "get" }},
		{"duplicate operation", func(d *spec.Document) { d.Operations[1].Method = "GET" }},
		{"duplicate parameter", func(d *spec.Document) { d.Operations[0].Parameters[1] = d.Operations[0].Parameters[0] }},
		{"location", func(d *spec.Document) { d.Operations[0].Parameters[0].In = "other" }},
		{"optional path", func(d *spec.Document) { d.Operations[0].Parameters[1].Required = false }},
		{"missing schema", func(d *spec.Document) { d.Operations[0].Parameters[0].Schema = nil }},
		{"ambiguous use", func(d *spec.Document) {
			d.Operations[0].Parameters[0].Content = []spec.MediaType{{Name: "application/json"}}
		}},
		{"body link", func(d *spec.Document) { d.Operations[1].RequestBody.Content[0].Schema.ID = 99 }},
		{"duplicate media", func(d *spec.Document) { d.Operations[1].RequestBody.Content[1].Name = "application/json" }},
		{"node identity", func(d *spec.Document) { d.Schemas.Nodes[0].ID = 2 }},
		{"response", func(d *spec.Document) { d.Operations[0].Responses = nil }},
		{"status", func(d *spec.Document) { d.Operations[0].Responses[0].Key = "2xx" }},
		{"header", func(d *spec.Document) { d.Operations[0].Responses[0].Headers[0].Name = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fixture(t, "operations.json")
			tc.edit(&d)
			rejected(t, t.Context(), d, ErrInput)
		})
	}
}

func TestPrepareFailures(t *testing.T) {
	d, err := (spec.Parser{}).Parse(t.Context(), []byte(`{"openapi":"3.0.4","info":{"title":"Demo","version":"1"},"paths":{"/":{"get":{}}}}`))
	if !errors.Is(err, spec.ErrInvalid) || !reflect.DeepEqual(d, spec.Document{}) {
		t.Fatal("expected rejected import", err)
	}
	rejected(t, t.Context(), d, ErrInput)
	d = fixture(t, "catalog.json")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rejected(t, ctx, d, context.Canceled)
	d.Paths = make([]string, 20001)
	rejected(t, t.Context(), d, ErrLimit)
	d.Schemas.Nodes = make([]spec.SchemaNode, 1025)
	rejected(t, t.Context(), d, spec.ErrLimit)
}

// Count the checkpoints in one successful traversal, then cancel at each
// in turn. This covers Analyze, both inventory loops and final publication
// without hard-coding the number of checks inside specification.
type checkpointContext struct {
	context.Context
	calls, stop int
	cancel      context.CancelFunc
}

func (c *checkpointContext) Err() error {
	c.calls++
	if c.calls == c.stop {
		c.cancel()
	}
	return c.Context.Err()
}

func TestPrepareCancellation(t *testing.T) {
	d := fixture(t, "catalog.yaml")
	count := &checkpointContext{Context: t.Context()}
	if _, err := Prepare(count, d); err != nil {
		t.Fatal(err)
	}
	for stop := 1; stop <= count.calls; stop++ {
		base, cancel := context.WithCancel(t.Context())
		ctx := &checkpointContext{Context: base, stop: stop, cancel: cancel}
		rejected(t, ctx, d, context.Canceled)
		cancel()
	}
}

func TestPrepareAssociations(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*spec.Operation)
	}{
		{"renamed path parameter", func(op *spec.Operation) { op.Parameters[1].Name = "other" }},
		{"missing path slot", func(op *spec.Operation) { op.Parameters = op.Parameters[2:] }},
		{"case folded header collision", func(op *spec.Operation) { op.Responses[0].Headers[1].Name = "etag" }},
		{"response schema link", func(op *spec.Operation) { op.Responses[0].Content[0].Schema.ID = 0 }},
		{"header schema link", func(op *spec.Operation) { op.Responses[0].Headers[0].Schema.ID = 99 }},
		{"parameter order", func(op *spec.Operation) { op.Parameters[1], op.Parameters[2] = op.Parameters[2], op.Parameters[1] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fixture(t, "operations.yaml")
			tc.edit(&d.Operations[0])
			rejected(t, t.Context(), d, ErrInput)
		})
	}
	d := fixture(t, "operations.yaml")
	d.Operations[0], d.Operations[1] = d.Operations[1], d.Operations[0]
	rejected(t, t.Context(), d, ErrInput)
	d = fixture(t, "operations.yaml")
	d.Operations[0].Parameters[1].Schema.ID = 0
	_, err := Prepare(t.Context(), d)
	if !errors.Is(err, spec.ErrGraph) || !errors.Is(err, ErrInput) {
		t.Fatal("lost graph classification", err)
	}
}

func TestEffectiveSlots(t *testing.T) {
	d := fixture(t, "operations.yaml")
	a, err := Prepare(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	op := d.Operations[1]
	request := Request{Operation: Operation{op.Path, op.Method}, Parameters: make([]Value, len(op.Parameters))}
	// Intentionally omit required path id and send null for query id.
	request.Parameters[4], err = NewValue("null")
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"cookie/session", "header/X-Token", "path/id", "query/filter", "query/id"} {
		usage, err := a.Operations[1].Sites[i].Context(d)
		if err != nil || usage.ParameterIn+"/"+usage.ParameterName != want {
			t.Fatal(i, err)
		}
	}
	c := Case{Request: request, Category: Negative, Validity: Unverified, Origins: []Origin{{Site: 3, Rule: "required", Reason: "omitted"}}}
	if c.ValidateMetadata() != nil || request.Parameters[2].JSON() != "" || request.Parameters[4].JSON() != "null" {
		t.Fatal("omission shifted another slot")
	}
}

func TestPrepareDerivesCurrentAnalysis(t *testing.T) {
	d := fixture(t, "operations.json")
	before, err := Prepare(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	// An in-range substitution cannot be authenticated by Prepare. It
	// must still derive the actual current restrictions, never stale ones.
	d.Operations[0].Parameters[1].Schema.ID = 1
	after, err := Prepare(t.Context(), d)
	if err != nil || before.Operations[0].Generation != spec.Supported || after.Operations[0].Generation != spec.Unsupported || after.Operations[0].Sites[1].ID != 1 {
		t.Fatal("stale assessment", err)
	}
}
