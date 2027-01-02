package generation

import (
	"math"
	"testing"
)

func TestConfig(t *testing.T) {
	defaults := Config{50, 500, 8, 1 << 20, 256, 20000}
	for _, tc := range []struct{ in, want Config }{
		{Config{}, defaults},
		{Config{Depth: 1}, Config{50, 500, 1, 1 << 20, 256, 20000}},
		{Config{1, 1, 1, 1, 1, 1}, Config{1, 1, 1, 1, 1, 1}},
		{Config{100, 1000, 16, 4 << 20, 8192, 80000}, Config{100, 1000, 16, 4 << 20, 8192, 80000}},
	} {
		got, err := tc.in.Effective()
		if err != nil || got != tc.want {
			t.Fatal(tc.in, got, err)
		}
		if again, err := got.Effective(); err != nil || again != got {
			t.Fatal("unstable defaults")
		}
	}
	for _, bad := range []Config{
		{CasesPerOperation: -1}, {TotalCases: -1}, {Depth: -1}, {TotalBytes: -1}, {Diagnostics: -1}, {Work: -1},
		{CasesPerOperation: 101}, {TotalCases: 1001}, {Depth: 17}, {TotalBytes: 4<<20 + 1}, {Diagnostics: 8193}, {Work: 80001},
		{TotalCases: 49}, {CasesPerOperation: 3, TotalCases: 2},
	} {
		if got, err := bad.Effective(); err != ErrConfig || got != (Config{}) {
			t.Fatal(bad, got, err)
		}
	}
}

func TestBudget(t *testing.T) {
	for _, n := range []int{-1, 0, 4<<20 + 1, math.MaxInt} {
		if b, err := NewBudget(n); b != nil || err != ErrConfig {
			t.Fatal(n, b, err)
		}
	}
	b, err := NewBudget(5)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		n    int
		want error
	}{
		{2, nil}, {0, ErrCharge}, {math.MinInt, ErrCharge}, {-1, ErrCharge}, {math.MaxInt, ErrLimit}, {4, ErrLimit},
		{1, nil}, {2, nil}, {1, ErrLimit},
	} {
		if err := b.Consume(tc.n); err != tc.want {
			t.Fatal(tc.n, err)
		}
	}
	if new(Budget).Consume(1) != ErrLimit {
		t.Fatal("zero budget allowed work")
	}
}

func TestBudgetCopiesShareAllowance(t *testing.T) {
	b, err := NewBudget(4 << 20)
	if err != nil {
		t.Fatal(err)
	}
	copyBefore := *b
	if err := b.Consume(1); err != nil {
		t.Fatal(err)
	}
	copyAfter := *b
	if err := copyBefore.Consume(4 << 20); err != ErrLimit {
		t.Fatal("copy restored capacity")
	}
	if err := copyAfter.Consume(4<<20 - 1); err != nil {
		t.Fatal(err)
	}
	if b.Consume(1) != ErrLimit {
		t.Fatal("copy bypassed aggregate exhaustion")
	}
}
