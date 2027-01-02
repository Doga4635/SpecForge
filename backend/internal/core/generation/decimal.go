package generation

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

const (
	maxToken     = 1024
	maxExponent  = 1024
	maxExpansion = 2048
)

var decimalSyntax = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

type decimal struct {
	*big.Rat
	scale int
}

// Bound both sides of the decimal point before big.Rat builds a power.
func parseDecimal(s string) (decimal, problem) {
	if len(s) > maxToken {
		return decimal{}, numericLimit
	}
	if !decimalSyntax.MatchString(s) {
		return decimal{}, badInput
	}
	mantissa := strings.TrimPrefix(s, "-")
	exponent := 0
	if i := strings.IndexAny(mantissa, "eE"); i >= 0 {
		e, err := strconv.ParseInt(mantissa[i+1:], 10, 32)
		if err != nil || e < -maxExponent || e > maxExponent {
			return decimal{}, numericLimit
		}
		exponent = int(e)
		mantissa = mantissa[:i]
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	scale := max(0, len(fraction)-exponent)
	if max(1, len(whole)+exponent)+scale > maxExpansion {
		return decimal{}, numericLimit
	}
	x, ok := new(big.Rat).SetString(s)
	if !ok {
		return decimal{}, badInput
	}
	return decimal{x, scale}, ""
}

type interval struct {
	lower, upper, step            decimal
	openLower, openUpper, integer bool
}

func (r *run) bounds(n *spec.SchemaNode) (interval, problem) {
	b := interval{integer: *n.Type == "integer", openLower: on(n.ExclusiveMinimum), openUpper: on(n.ExclusiveMaximum)}
	for _, pair := range []struct {
		raw spec.Decimal
		out *decimal
	}{{n.Minimum, &b.lower}, {n.Maximum, &b.upper}, {n.MultipleOf, &b.step}} {
		if pair.raw == "" {
			continue
		}
		if p := r.charge(1 + len(pair.raw)/64); p != "" {
			return b, p
		}
		x, p := parseDecimal(string(pair.raw))
		if p != "" {
			return b, p
		}
		*pair.out = x
	}
	if b.step.Rat != nil && b.step.Sign() <= 0 {
		return b, badInput
	}
	return b, ""
}

func (b interval) accepts(x *big.Rat) bool {
	if b.integer && !x.IsInt() {
		return false
	}
	if b.lower.Rat != nil {
		if c := x.Cmp(b.lower.Rat); c < 0 || c == 0 && b.openLower {
			return false
		}
	}
	if b.upper.Rat != nil {
		if c := x.Cmp(b.upper.Rat); c > 0 || c == 0 && b.openUpper {
			return false
		}
	}
	return b.step.Rat == nil || new(big.Rat).Quo(x, b.step.Rat).IsInt()
}

// Div floors with a positive denominator, including for negative quotients.
func endpoint(x, step *big.Rat, lower, open bool) *big.Int {
	q := new(big.Rat).Quo(x, step)
	i := new(big.Int).Div(q.Num(), q.Denom())
	if lower && (open || !q.IsInt()) {
		i.Add(i, big.NewInt(1))
	}
	if !lower && open && q.IsInt() {
		i.Sub(i, big.NewInt(1))
	}
	return i
}

// A grid one decimal place finer than both endpoints separates even
// adjacent open bounds. For reduced p/q, integral multiples lie on pZ.
func (r *run) number(n *spec.SchemaNode) (string, problem) {
	b, p := r.bounds(n)
	if p != "" {
		return "", p
	}
	if p = r.charge(4); p != "" {
		return "", p
	}
	step := b.step
	switch {
	case b.integer:
		unit := big.NewInt(1)
		if step.Rat != nil {
			unit = step.Num()
		}
		step = decimal{new(big.Rat).SetInt(unit), 0}
	case step.Rat == nil:
		scale := max(b.lower.scale, b.upper.scale) + 1
		power := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
		step = decimal{new(big.Rat).SetFrac(big.NewInt(1), power), scale}
	}
	i := new(big.Int)
	if b.lower.Rat != nil {
		if p = r.charge(3); p != "" {
			return "", p
		}
		i = endpoint(b.lower.Rat, step.Rat, true, b.openLower)
		if i.Sign() < 0 {
			i.SetInt64(0)
		}
	}
	if b.upper.Rat != nil {
		if p = r.charge(3); p != "" {
			return "", p
		}
		hi := endpoint(b.upper.Rat, step.Rat, false, b.openUpper)
		if i.Cmp(hi) > 0 {
			i = hi
		}
	}
	if p = r.charge(5); p != "" {
		return "", p
	}
	value := new(big.Rat).Mul(new(big.Rat).SetInt(i), step.Rat)
	if !b.accepts(value) {
		return "", emptyDomain
	}
	if p = r.charge(1 + step.scale/64); p != "" {
		return "", p
	}
	// Multiplication by an integer never increases the step's scale.
	s := value.FloatString(step.scale)
	if step.scale > 0 {
		s = strings.TrimSuffix(strings.TrimRight(s, "0"), ".")
	}
	if len(s) > maxToken {
		return "", numericLimit
	}
	return s, ""
}
