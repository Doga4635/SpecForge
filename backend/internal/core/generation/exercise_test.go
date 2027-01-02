package generation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

const nested = `{"type":"array","minItems":2,"items":{"type":"array","minItems":2,"items":{"type":"integer","minimum":1,"enum":[0,2]}}}`

func TestAllowances(t *testing.T) {
	d := document(t, nested, "")
	const want = "[[2,2],[2,2]]"
	g := session(t, d, Config{})
	expect(t, g.Generate(t.Context(), 0, 1), Generated, want)
	cost := 20000 - *g.work.remaining
	for _, delta := range []int{-1, 0, 1} {
		for _, cfg := range []Config{{Depth: 2 + delta}, {Work: cost + delta}, {TotalBytes: len(want) + delta}} {
			c := session(t, d, cfg).Generate(t.Context(), 0, 1)
			if delta < 0 {
				expect(t, c, Exhausted, "")
			} else {
				expect(t, c, Generated, want)
			}
		}
		g = session(t, d, Config{})
		*g.origins.remaining = len("typeschema_witness") + delta
		c := g.Generate(t.Context(), 0, 1)
		if delta < 0 {
			expect(t, c, Exhausted, "")
		} else {
			expect(t, c, Generated, want)
		}
	}
	g = session(t, d, Config{TotalBytes: len(want), Diagnostics: 2})
	copy := *g
	expect(t, g.Generate(t.Context(), 0, 1), Generated, want)
	for i := range 3 {
		c := copy.Generate(t.Context(), 0, 1)
		expect(t, c, Exhausted, "")
		if (c.Diagnostic.Code == LimitReached) != (i < 2) || i == 2 && c.Reason != "diagnostic_limit" {
			t.Fatal(c)
		}
	}
	for _, s := range []string{`{"type":"array","minItems":1000000000,"items":{"type":"integer"}}`, `{"type":"string","minLength":1000000000}`} {
		expect(t, session(t, document(t, s, ""), Config{}).Generate(t.Context(), 0, 1), Exhausted, "")
	}
	for _, site := range []int{-1, 0, 3} {
		expect(t, g.Generate(t.Context(), 0, site), Exhausted, "")
	}
	expect(t, session(t, d, Config{}).Generate(t.Context(), -1, 1), Inconsistent, "")
}

type checkpoint struct {
	context.Context
	calls, stop int
}

func (c *checkpoint) Err() error {
	c.calls++
	if c.calls >= c.stop {
		return context.Canceled
	}
	return nil
}

func TestInterruptEveryCheckpoint(t *testing.T) {
	for _, schema := range []string{nested, `{"type":"object","required":["x"],"properties":{"x":{"type":"number","minimum":0.1}}}`} {
		d := document(t, schema, "")
		ctx := &checkpoint{Context: t.Context(), stop: 100000}
		if c := session(t, d, Config{}).Generate(ctx, 0, 1); c.Status != Generated {
			t.Fatal(c)
		}
		for i := 1; i <= ctx.calls; i++ {
			g := session(t, d, Config{})
			c := g.Generate(&checkpoint{Context: t.Context(), stop: i}, 0, 1)
			expect(t, c, Interrupted, "")
			if *g.origins.remaining != maxBytes || *g.output.remaining != 1<<20 || (*g.work.remaining == 20000) != (i == 1) {
				t.Fatal(i, c)
			}
		}
	}
}

func TestChecker(t *testing.T) {
	d := document(t, `{"type":"object","required":["a"],"additionalProperties":false,"properties":{"a":{"type":"integer","enum":[1,3],"maximum":2}}}`, "")
	r := run{Generator: session(t, d, Config{}), ctx: t.Context()}
	for _, raw := range []string{"null", "{}", `{"a":1,"x":2}`, `{"a":3}`, `{"a":2}`, `{"a":true}`} {
		if p := r.check(1, raw, 0, true); p != mismatch {
			t.Fatal(raw, p)
		}
	}
	if p := r.check(1, `{"a":1e0}`, 0, true); p != "" {
		t.Fatal(p)
	}
}

func FuzzGenerate(f *testing.F) {
	f.Add(uint8(0), uint8(1), "🌱")
	f.Add(uint8(10), uint8(255), "")
	f.Add(uint8(3), uint8(3), "abc")
	f.Fuzz(func(t *testing.T, lo, hi uint8, s string) {
		if len(s) > 512 {
			return
		}
		token, _ := json.Marshal(s)
		schema := fmt.Sprintf(`{"type":"array","minItems":2,"items":{"type":"string","minLength":%d,"maxLength":%d,"enum":[%s,"ok"]}}`, lo, hi, token)
		d, err := (spec.Parser{}).Parse(t.Context(), []byte(fmt.Sprintf(envelope, schema, "")))
		if err != nil {
			return
		}
		c := session(t, d, Config{}).Generate(t.Context(), 0, 1)
		if c != session(t, d, Config{}).Generate(t.Context(), 0, 1) {
			t.Fatal("unstable")
		}
		var normalized string
		if json.Unmarshal(token, &normalized) != nil {
			t.Fatal("seed")
		}
		for _, v := range []string{normalized, "ok"} {
			if length := len([]rune(v)); length >= int(lo) && length <= int(hi) {
				var values []string
				if c.Status != Generated || c.Validity != Valid || json.Unmarshal([]byte(c.Value.JSON()), &values) != nil || len(values) != 2 || values[0] != v || values[1] != v {
					t.Fatal("incorrect candidate", c.Status)
				}
				return
			}
		}
		expect(t, c, Unsatisfiable, "")
	})
}

func BenchmarkExact(b *testing.B) {
	typ := "number"
	n := spec.SchemaNode{Type: &typ, Minimum: spec.Decimal("0." + strings.Repeat("123456789", 12)), MultipleOf: "1e-400"}
	for b.Loop() {
		if _, p := arithmetic(b).number(&n); p != "" {
			b.Fatal(p)
		}
	}
}

func BenchmarkGenerate(b *testing.B) {
	for _, tc := range []struct{ name, schema, more string }{
		{"Scalar", `{"type":"integer","minimum":9007199254740993}`, ""},
		{"Object", `{"type":"object","required":["a"],"properties":{"a":{"type":"object","required":["b"],"properties":{"b":{"type":"string"}}}}}`, ""},
		{"Array", nested, ""}, {"Shared", shared, extra},
	} {
		b.Run(tc.name, func(b *testing.B) {
			d := document(b, tc.schema, tc.more)
			g := session(b, d, Config{})
			for b.Loop() {
				*g.work.remaining = 20000
				*g.output.remaining = 1 << 20
				*g.origins.remaining = maxBytes
				if c := g.Generate(b.Context(), 0, 1); c.Status != Generated {
					b.Fatal(c)
				}
			}
		})
	}
}

func TestEnumLimits(t *testing.T) {
	d := document(t, `{"type":"object","enum":[{"x":[[]]}]}`, "")
	c := session(t, d, Config{Depth: 2}).Generate(t.Context(), 0, 1)
	expect(t, c, Exhausted, "")
	if c.Reason != "depth_limit" {
		t.Fatal(c)
	}
	d = document(t, `{"type":"string","enum":["<"]}`, "")
	expect(t, session(t, d, Config{TotalBytes: 3}).Generate(t.Context(), 0, 1), Generated, `"<"`)
	d = document(t, `{"type":"integer","minimum":1,"enum":[0,1]}`, "")
	g := session(t, d, Config{Work: 7})
	expect(t, g.Generate(t.Context(), 0, 1), Exhausted, "")
	if *g.work.remaining != 0 || *g.output.remaining != 1<<20 {
		t.Fatal("rejected work")
	}
}

func TestFailureScope(t *testing.T) {
	// A later key can exhaust the parent object after a successful child.
	d := document(t, shared, extra)
	c := session(t, d, Config{TotalBytes: 8}).Generate(t.Context(), 0, 1)
	expect(t, c, Exhausted, "")
	if c.Definition != c.Use.ID {
		t.Errorf("previous child leaked into parent failure: %+v", c)
	}

	// A media type without a schema still has a located finding.
	raw := strings.Replace(fmt.Sprintf(envelope, `{"type":"boolean"}`, ""), `"schema":`+self, "", 1)
	missing, err := (spec.Parser{}).Parse(t.Context(), []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	c = session(t, missing, Config{}).Generate(t.Context(), 0, 1)
	expect(t, c, Unsupported, "")
	if c.Diagnostic.Finding != 1 || c.Diagnostic.Site != 1 || c.Definition != 0 {
		t.Errorf("missing finding: %+v", c)
	}

	// A context pointer limit is independent of the output byte allowance.
	d.Paths[0] = "/" + strings.Repeat("a", 8192)
	d.Operations[0].Path = d.Paths[0]
	c = session(t, d, Config{}).Generate(t.Context(), 0, 1)
	expect(t, c, Exhausted, "")
	if c.Diagnostic.Site != 1 || c.Use.ID != 1 || c.Definition != 1 || c.Reason != "location_limit" {
		t.Error("lost location limit scope")
	}

	d = document(t, `{"type":"object","properties":{"private":{"type":"string","pattern":"sensitive"}}}`, "")
	g := session(t, d, Config{})
	c = g.Generate(t.Context(), 0, 1)
	expect(t, c, Unsupported, "")
	if c.Diagnostic.Finding < 1 || c.Diagnostic.Operation != (Operation{"/x", "POST"}) || c.Diagnostic.Site != 1 || c.Use.Location != "/requestBody/content/0" {
		t.Fatal(c)
	}
	f := g.analysis.Operations[0].Sites[0].Diagnostics[c.Diagnostic.Finding-1]
	if c.Definition != f.ID || f.ID == c.Use.ID || f.Reason != "pattern_outside_scope" || strings.Contains(c.Diagnostic.Message(), "sensitive") {
		t.Fatal(c)
	}
}

func TestSessions(t *testing.T) {
	d := document(t, `{"type":"boolean"}`, "")
	if g, err := NewGenerator(t.Context(), d, Config{Work: -1}); g != nil || err != ErrConfig {
		t.Fatal(err)
	}
	expect(t, new(Generator).Generate(t.Context(), 0, 1), Inconsistent, "")
	g := session(t, d, Config{TotalBytes: 5})
	h := session(t, d, Config{TotalBytes: 5})
	for _, site := range []int{-1, 0, 3} {
		expect(t, g.Generate(t.Context(), 0, site), Inconsistent, "")
	}
	c := g.Generate(t.Context(), 0, 1)
	expect(t, c, Generated, "false")
	expect(t, g.Generate(t.Context(), 0, 1), Exhausted, "")
	if c != h.Generate(t.Context(), 0, 1) {
		t.Fatal("independent session affected")
	}
}

func TestEvaluationFailures(t *testing.T) {
	for _, tc := range []struct {
		schema, bad string
		want        problem
	}{
		{`{"type":"boolean"}`, "0", mismatch},
		{`{"type":"integer"}`, "-0.1", mismatch},
		{`{"type":"number","minimum":0.3,"exclusiveMinimum":true}`, "3e-1", mismatch},
		{`{"type":"number","maximum":0.3}`, "0.300000000000000000001", mismatch},
		{`{"type":"number"}`, "1e-9999999", numericLimit},
		{`{"type":"string","maxLength":1}`, `"a🌱"`, mismatch},
		{`{"type":"string","format":"date"}`, `"2020-02-29"`, uncertain},
		{`{"type":"array","minItems":1,"items":{"type":"boolean"}}`, "[]", mismatch},
		{`{"type":"array","items":{"type":"boolean"}}`, "[true,0]", mismatch},
		{`{"type":"object","minProperties":1}`, "{}", mismatch},
		{`{"type":"object","properties":{"r":{"type":"boolean","readOnly":true}}}`, `{"r":true}`, uncertain},
		{`{"type":"string","nullable":true,"enum":["a"]}`, "null", mismatch},
	} {
		r := run{Generator: session(t, document(t, tc.schema, ""), Config{}), ctx: t.Context()}
		if p := r.check(1, tc.bad, 0, true); p != tc.want {
			t.Errorf("%s: %s", tc.schema, p)
		}
	}
}

func TestEscapedBudget(t *testing.T) {
	const schema = `{"type":"object","properties":{"🌱\n\"":{"type":"string","enum":["\u0001"]}},"required":["🌱\n\""]}`
	const want = `{"🌱\n\"":"\u0001"}`
	d := document(t, schema, "")
	expect(t, session(t, d, Config{TotalBytes: len(want) - 1}).Generate(t.Context(), 0, 1), Exhausted, "")
	g := session(t, d, Config{TotalBytes: len(want)})
	expect(t, g.Generate(t.Context(), 0, 1), Generated, want)
	if *g.output.remaining != 0 {
		t.Fatal("incorrect byte charge")
	}
	for _, delta := range []int{-1, 0, 1} {
		size := (128 << 10) - 2 + delta
		d = document(t, fmt.Sprintf(`{"type":"string","minLength":%d}`, size), "")
		c := session(t, d, Config{}).Generate(t.Context(), 0, 1)
		if delta > 0 {
			expect(t, c, Exhausted, "")
		} else {
			expect(t, c, Generated, `"`+strings.Repeat("a", size)+`"`)
		}
	}
}
