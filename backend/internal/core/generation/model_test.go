package generation

import (
	"encoding/json/jsontext"
	"strings"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

func TestValue(t *testing.T) {
	var missing Value
	if missing.JSON() != "" {
		t.Fatal("zero value must be absent")
	}
	for _, raw := range []spec.JSONValue{`null`, `""`, `[]`, `{}`, `0`, `false`, `-0`, `18446744073709551617`, `1e-400`, `0.12345678901234567890123456789`} {
		v, err := NewValue(raw)
		if err != nil || v == missing || v.JSON() != raw {
			t.Fatal(raw, err)
		}
	}
	const ordered = `{"a":[1.0,1e0],"b":9007199254740993}`
	b := []byte(` { "b":9007199254740993, "a": [1.0, 1e0] }`)
	v, err := NewValue(spec.JSONValue(b))
	b[4] = 'c'
	if err != nil || v.JSON() != ordered {
		t.Fatal("lost precision or object order", err)
	}
	for _, bad := range []spec.JSONValue{"", " ", "NaN", "1 2", `{"a":1,"a":2}`, "[", "\xff"} {
		if got, err := NewValue(bad); err != ErrModel || got != missing {
			t.Fatal("accepted invalid JSON", bad, err)
		}
	}
	for _, tc := range []struct {
		raw  string
		want error
	}{
		{strings.Repeat("[", 16) + strings.Repeat("]", 16), nil},
		{strings.Repeat("[", 17) + strings.Repeat("]", 17), ErrLimit},
		{strings.Repeat("1", 128<<10), nil},
		{strings.Repeat("1", 128<<10+1), ErrLimit},
	} {
		if _, err := NewValue(spec.JSONValue(tc.raw)); err != tc.want {
			t.Fatal(len(tc.raw), err)
		}
	}
}

func TestCaseMetadata(t *testing.T) {
	null, err := NewValue("null")
	if err != nil {
		t.Fatal(err)
	}
	c := Case{Request: Request{Operation: Operation{"/items/{id}", "PUT"}, Parameters: []Value{{}, null}, Body: null, MediaType: "application/json"},
		Origins: []Origin{{Site: 1, Reason: "baseline"}, {Site: 6, Pointer: "/a~1b", Rule: "minimum", Reason: "lower_neighbor"}}}
	for _, cat := range []Category{Positive, Negative, Boundary} {
		for _, validity := range []Validity{Valid, Invalid, Unverified} {
			c.Category, c.Validity = cat, validity
			if err := c.ValidateMetadata(); err != nil {
				t.Fatal(cat, validity, err)
			}
		}
	}
	for _, edit := range []func(*Case){
		func(c *Case) { c.Request.Operation.Path = "https://invalid" },
		func(c *Case) { c.Request.Operation.Method = "put" },
		func(c *Case) { c.Request.Body = Value{} },
		func(c *Case) { c.Request.MediaType = "" },
		func(c *Case) { c.Validity = "unknown" },
		func(c *Case) { c.Category = "unsupported" },
		func(c *Case) { c.Origins = nil },
		func(c *Case) { c.Origins = []Origin{{}} },
		func(c *Case) { c.Origins = []Origin{{Reason: "test", Site: -1}} },
		func(c *Case) { c.Origins = []Origin{{Reason: "test", Pointer: "/a"}} },
		func(c *Case) { c.Origins = []Origin{{Reason: "test", Site: 1, Pointer: "/~2"}} },
		func(c *Case) { c.Origins = make([]Origin, 20001) },
		func(c *Case) { c.Origins = []Origin{{Reason: "test", Site: 20001}} },
		func(c *Case) { c.Origins = []Origin{{Reason: spec.Reason(strings.Repeat("x", 129))}} },
		func(c *Case) { c.Origins = []Origin{{Reason: "test", Rule: spec.Feature(strings.Repeat("x", 129))}} },
		func(c *Case) { c.Expectation.ConfiguredStatus = 201 },
	} {
		bad := c
		edit(&bad)
		if bad.ValidateMetadata() != ErrModel {
			t.Fatal("accepted inconsistent metadata")
		}
	}
}

func TestExpectations(t *testing.T) {
	doc := []Alternative{{"200", []Assertion{CheckStatus, CheckMedia, CheckSchema}}, {"2XX", nil}, {"default", nil}}
	for _, e := range []Expectation{{}, {Documented: doc}, {ConfiguredStatus: 422, PolicyID: "rejection"}, {doc, 201, "creation"}} {
		if err := e.Validate(); err != nil {
			t.Fatal(e, err)
		}
	}
	for _, e := range []Expectation{
		{ConfiguredStatus: 400}, {PolicyID: "policy"}, {ConfiguredStatus: 99, PolicyID: "policy"}, {ConfiguredStatus: 600, PolicyID: "policy"},
		{Documented: []Alternative{{Key: "200"}, {Key: "200"}}},
		{Documented: []Alternative{{Key: "default"}, {Key: "200"}}},
		{Documented: []Alternative{{Key: "600"}}},
		{Documented: []Alternative{{"200", []Assertion{99}}}},
		{Documented: []Alternative{{"200", []Assertion{CheckMedia, CheckMedia}}}},
		{Documented: []Alternative{{"200", []Assertion{CheckSchema, CheckStatus}}}},
	} {
		if e.Validate() != ErrModel {
			t.Fatal("accepted invalid expectation", e)
		}
	}
}

func TestOutcomes(t *testing.T) {
	for _, tc := range []struct {
		outcome         Outcome
		empty, nonempty bool
	}{
		{Complete, false, true}, {Partial, false, true}, {NoEligible, true, false}, {InvalidInput, true, false},
		{ResourceLimited, true, true}, {Cancelled, true, true}, {"", false, false},
	} {
		s := Suite{Outcome: tc.outcome}
		if (s.ValidateOutcome() == nil) != tc.empty {
			t.Fatal("empty", tc.outcome)
		}
		s.Cases = []Case{{}}
		if (s.ValidateOutcome() == nil) != tc.nonempty {
			t.Fatal("nonempty", tc.outcome)
		}
	}
}

func TestDiagnostics(t *testing.T) {
	op := Operation{"/private-marker", "POST"}
	for _, d := range []Diagnostic{
		{UnsupportedCapability, op, 1, 1}, {Code: IneligibleOperation, Operation: op}, {Code: InvalidConfig},
		{Code: InconsistentInput}, {Code: LimitReached}, {Code: StrategyLimitation, Operation: op},
	} {
		msg := d.Message()
		if d.Validate() != nil || msg == "" || len(msg) > 128 || strings.Contains(msg, "private-marker") || msg != d.Message() {
			t.Fatal(d.Code)
		}
	}
	for _, d := range []Diagnostic{
		{Code: "private-marker"}, {Code: UnsupportedCapability}, {Code: InvalidConfig, Operation: op},
		{Code: LimitReached, Operation: Operation{Path: "/x"}}, {Code: LimitReached, Site: 1},
		{LimitReached, op, 0, 1}, {LimitReached, op, -1, 0}, {LimitReached, op, 1, -1}, {LimitReached, op, 20001, 0}, {LimitReached, op, 1, 8193},
	} {
		if d.Validate() != ErrModel || strings.Contains(d.Message(), "private-marker") {
			t.Fatal("accepted unsafe metadata")
		}
	}
}

func TestMetadataText(t *testing.T) {
	for _, bad := range []string{"\xff", " \t"} {
		e := Expectation{ConfiguredStatus: 422, PolicyID: bad}
		if e.Validate() != ErrModel {
			t.Errorf("accepted invalid policy identity %q", bad)
		}
	}
	for _, path := range []string{"/\xff", "/items/{id", "/{}", "/a}", "/{a/b}"} {
		d := Diagnostic{Code: IneligibleOperation, Operation: Operation{path, "GET"}}
		if d.Validate() != ErrModel {
			t.Errorf("accepted malformed path %q", path)
		}
	}
	c := Case{Category: Boundary, Validity: Unverified, Request: Request{Operation: Operation{"/", "GET"}}}
	for _, bad := range []Origin{
		{Reason: "\xff"}, {Reason: " "}, {Reason: "test", Rule: "\xff"},
		{Reason: "test", Site: 1, Pointer: "/\xff"},
		{Reason: "test", Site: 1, Pointer: jsontext.Pointer("/" + strings.Repeat("a", 8192))},
	} {
		c.Origins = []Origin{bad}
		if c.ValidateMetadata() != ErrModel {
			t.Error("accepted malformed origin")
		}
	}
	c.Origins = []Origin{{Reason: "test"}}
	c.Request.Body, _ = NewValue("false")
	for _, bad := range []string{"\xff", " "} {
		c.Request.MediaType = bad
		if c.ValidateMetadata() != ErrModel {
			t.Error("accepted malformed media metadata")
		}
	}
}

func TestOriginTextBudget(t *testing.T) {
	// 8191 pointer bytes plus a one-byte reason per origin.
	o := Origin{Site: 1, Pointer: jsontext.Pointer("/" + strings.Repeat("a", 8190)), Reason: "x"}
	c := Case{Category: Negative, Validity: Unverified, Request: Request{Operation: Operation{"/", "POST"}}}
	for range 512 {
		c.Origins = append(c.Origins, o)
	}
	if err := c.ValidateMetadata(); err != nil {
		t.Fatal(err)
	}
	c.Origins[0].Pointer += "b"
	if err := c.ValidateMetadata(); err != ErrLimit {
		t.Fatal("excessive aggregate provenance accepted", err)
	}
}

func TestStrictValueRepresentation(t *testing.T) {
	for _, raw := range []spec.JSONValue{`"\ud800"`, `"\udfff"`, `"\q"`, `{"a":1,"\u0061":2}`, "\"\xff\""} {
		if got, err := NewValue(raw); err != ErrModel || got != (Value{}) {
			t.Fatal("malformed string or duplicate accepted")
		}
	}
	const want = `{"a":[1e+00,-0.00,1E3],"b":{"a":null,"z":false}}`
	for _, raw := range []spec.JSONValue{want, `{"b":{"z":false,"a":null},"\u0061":[1e+00,-0.00,1E3]}`} {
		got, err := NewValue(raw)
		if err != nil || got.JSON() != want {
			t.Fatal("array order or numeric spelling changed", err)
		}
		owned := []byte(got.JSON())
		owned[0] = '!'
		if got.JSON() != want {
			t.Fatal("mutable accessor")
		}
	}
	for _, s := range []string{
		strings.Repeat("[", 15) + "0" + strings.Repeat("]", 15),
		`"` + strings.Repeat("a", (128<<10)-3) + `"`,
		`"` + strings.Repeat("\u2028", 43690) + `"`,
		`"` + strings.Repeat(`\u0001`, 21845) + `"`,
	} {
		v, err := NewValue(spec.JSONValue(s))
		if err != nil || len(v.JSON()) > len(s) {
			t.Fatal("representation expanded or rejected", len(s), err)
		}
	}
}
