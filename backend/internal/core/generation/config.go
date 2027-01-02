package generation

import "errors"

var (
	ErrConfig = errors.New("invalid generation limits")
	ErrLimit  = errors.New("generation limit exceeded")
	ErrCharge = errors.New("invalid generation budget charge")
)

// Config has no strategy switches until strategies exist. Each zero selects
// its default independently. All limits are inclusive.
type Config struct {
	CasesPerOperation int
	TotalCases        int
	Depth             int
	TotalBytes        int
	Diagnostics       int
	Work              int
}

const (
	maxDepth = 16
	maxBytes = 4 << 20
)

func (c Config) Effective() (Config, error) {
	for _, field := range []struct {
		value             *int
		fallback, ceiling int
	}{
		{&c.CasesPerOperation, 50, 100},
		{&c.TotalCases, 500, 1000},
		{&c.Depth, 8, maxDepth},
		{&c.TotalBytes, 1 << 20, maxBytes},
		{&c.Diagnostics, 256, maxFindings},
		{&c.Work, 20_000, 80_000},
	} {
		if *field.value < 0 || *field.value > field.ceiling {
			return Config{}, ErrConfig
		}
		if *field.value == 0 {
			*field.value = field.fallback
		}
	}
	if c.CasesPerOperation > c.TotalCases {
		return Config{}, ErrConfig
	}
	return c, nil
}

// Budget is a single-owner counter. Construct one per finite allowance.
// Copies share the same allowance. Concurrent use is unsupported.
// The zero value has no capacity.
type Budget struct{ remaining *int }

func NewBudget(limit int) (*Budget, error) {
	if limit <= 0 || limit > maxBytes {
		return nil, ErrConfig
	}
	return &Budget{remaining: &limit}, nil
}

// Consume reserves units before work or allocation. Rejection is atomic.
func (b *Budget) Consume(units int) error {
	if units <= 0 {
		return ErrCharge
	}
	if b.remaining == nil || units > *b.remaining {
		return ErrLimit
	}
	*b.remaining -= units
	return nil
}
