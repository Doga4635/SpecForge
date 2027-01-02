package generation

import (
	"encoding/json"
	"math/big"
	"strconv"
	"strings"
	"testing"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

func arithmetic(t testing.TB) *run {
	w, _ := NewBudget(20000)
	return &run{Generator: &Generator{work: w}, ctx: t.Context()}
}

func TestDecimal(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want problem
	}{
		{"", badInput}, {"01", badInput}, {"1/3", badInput}, {"NaN", badInput}, {"1.", badInput},
		{"1e999999999999999", numericLimit}, {"1e-1025", numericLimit}, {"1E+1024", ""}, {"1e-1024", ""},
		{strings.Repeat("9", 1023), ""}, {strings.Repeat("9", 1024), ""}, {strings.Repeat("9", 1025), numericLimit},
	} {
		if _, p := parseDecimal(tc.raw); p != tc.want {
			t.Errorf("%q: %s", tc.raw, p)
		}
	}
	r := arithmetic(t)
	typ := "number"
	for _, s := range []string{"-1", "0", "-0.0"} {
		if _, p := r.bounds(&spec.SchemaNode{Type: &typ, MultipleOf: spec.Decimal(s)}); p != badInput {
			t.Fatal(p)
		}
	}
	b, p := r.bounds(&spec.SchemaNode{Type: &typ, MultipleOf: "0.1"})
	if p != "" || !b.accepts(big.NewRat(3, 10)) || b.accepts(big.NewRat(31, 100)) {
		t.Fatal("divisibility")
	}
	for _, tc := range []struct {
		a, b string
		same bool
	}{
		{"1", "1e0", true}, {"1.0", "1", true}, {"1e-400", "0", false},
		{"9007199254740993", "9007199254740992", false}, {`[{"a":1}]`, `[{"a":1.0}]`, true},
	} {
		if same, p := r.equal(tc.a, tc.b); p != "" || same != tc.same {
			t.Fatal(tc, p)
		}
	}
}

func TestGrid(t *testing.T) {
	for _, tc := range []struct {
		typ          string
		lo, hi, step spec.Decimal
		open         bool
		want         string
		err          problem
	}{
		{"integer", "-2.9", "-1.1", "", false, "-2", ""},
		{"integer", "-2", "-1", "", true, "", emptyDomain},
		{"integer", "-9", "-3", "", true, "-4", ""},
		{"integer", "1.01", "2.1", "", false, "2", ""},
		{"integer", "1.1", "1.9", "", false, "", emptyDomain},
		{"integer", "1", "", "0.75", false, "3", ""},
		{"integer", "", "-1.1", "2.5", false, "-5", ""},
		{"integer", "9007199254740993", "", "", true, "9007199254740994", ""},
		{"integer", "", "-18446744073709551617", "", false, "-18446744073709551617", ""},
		{"number", "0.1", "0.11", "", true, "0.101", ""},
		{"number", "-0.125", "-0.125", "", false, "-0.125", ""},
		{"number", "2", "1", "", false, "", emptyDomain},
		{"number", "1e-400", "", "", false, "0." + strings.Repeat("0", 399) + "1", ""},
		{"number", "0.21", "0.3", "0.1", false, "0.3", ""},
		{"number", "0.21", "0.3", "0.1", true, "", emptyDomain},
		{"number", "1e1024", "", "", false, "", numericLimit},
	} {
		got, p := arithmetic(t).number(&spec.SchemaNode{Type: &tc.typ, Minimum: tc.lo, Maximum: tc.hi, MultipleOf: tc.step, ExclusiveMinimum: &tc.open, ExclusiveMaximum: &tc.open})
		if p != tc.err || got != tc.want || p == "" && !json.Valid([]byte(got)) {
			t.Errorf("%+v: %q %s", tc, got, p)
		}
	}
}

func FuzzDecimal(f *testing.F) {
	for _, s := range []string{"1e-400", "-0.125", "1e9999999999999", "9007199254740993", "0.1", "0.12345678901234567890123456789", "1/2"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		x, p := parseDecimal(s)
		if p != "" {
			if p != badInput && p != numericLimit {
				t.Fatal(p)
			}
			return
		}
		if !json.Valid([]byte(s)) {
			t.Fatal("invalid number")
		}
		typ := "number"
		raw, p := arithmetic(t).number(&spec.SchemaNode{Type: &typ, Minimum: spec.Decimal(s), Maximum: spec.Decimal(s)})
		if p == numericLimit {
			return
		}
		y, q := parseDecimal(raw)
		if p != "" || q != "" || x.Cmp(y.Rat) != 0 {
			t.Fatal("round trip", p, q)
		}
	})
}

// Enumerate small signed tenths independently of the production quotient
// arithmetic. Check integral witnesses in order of increasing magnitude.
func TestIntegerOracle(t *testing.T) {
	typ := "integer"
	tenths := func(v int) spec.Decimal {
		sign := ""
		if v < 0 {
			v = -v
			sign = "-"
		}
		return spec.Decimal(sign + strconv.Itoa(v/10) + "." + strconv.Itoa(v%10))
	}
	for _, lo := range []int{-30, -29, -15, -10, -1, 0, 1, 10, 15, 29, 30} {
		for _, hi := range []int{-30, -22, -15, -10, -1, 0, 1, 10, 15, 23, 30} {
			for _, step := range []int{0, 3, 5, 10, 15, 20} {
				for flags := range 4 {
					l, h := flags&1 != 0, flags&2 != 0
					n := spec.SchemaNode{Type: &typ, Minimum: tenths(lo), Maximum: tenths(hi), ExclusiveMinimum: &l, ExclusiveMaximum: &h}
					if step != 0 {
						n.MultipleOf = tenths(step)
					}
					want, status := "", emptyDomain
					for _, i := range []int{0, -1, 1, -2, 2, -3, 3} {
						v := 10 * i
						if v < lo || v > hi || l && v == lo || h && v == hi || step != 0 && v%step != 0 {
							continue
						}
						want, status = strconv.Itoa(i), ""
						break
					}
					if got, p := arithmetic(t).number(&n); got != want || p != status {
						t.Fatalf("%d %d %d %d got %q %s want %q %s", lo, hi, step, flags, got, p, want, status)
					}
				}
			}
		}
	}
}

func TestDecimalEdges(t *testing.T) {
	for _, s := range []string{"1e1023", "1e-1023", "1e+1024", "1e-1024", "-0e-1024", strings.Repeat("9", 1019) + "e1024", "0." + strings.Repeat("1", 1016) + "e-1024"} {
		if _, p := parseDecimal(s); p != "" {
			t.Fatal(p)
		}
	}
	for _, s := range []string{"1e1025", "1e-1025", "1e-9999999999999999999"} {
		if _, p := parseDecimal(s); p != numericLimit {
			t.Fatal(p)
		}
	}
	for _, open := range []bool{false, true} {
		typ := "number"
		n := spec.SchemaNode{Type: &typ, Minimum: "-0.0", Maximum: "0e0", ExclusiveMaximum: &open}
		raw, p := arithmetic(t).number(&n)
		if open && (p != emptyDomain || raw != "") || !open && (p != "" || raw != "0") {
			t.Fatal(raw, p)
		}
	}
	x, step := big.NewRat(-13, 10), big.NewRat(3, 10)
	for _, lower := range []bool{false, true} {
		endpoint(x, step, lower, true).SetInt64(77)
		if x.RatString() != "-13/10" || step.RatString() != "3/10" {
			t.Fatal("operand changed")
		}
	}
	r := arithmetic(t)
	*r.work.remaining = 16
	token := strings.Repeat("9", 1024)
	if same, p := r.equal(token, token); same || p != workLimit {
		t.Fatal("numeric comparison bypassed work limit", p)
	}
}
