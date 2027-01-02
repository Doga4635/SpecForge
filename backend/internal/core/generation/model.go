package generation

import (
	"encoding/json/jsontext"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

var ErrModel = errors.New("inconsistent generation metadata or value")

// Value is immutable. Only the zero value is missing.
type Value struct{ raw specification.JSONValue }

func (v Value) JSON() specification.JSONValue { return v.raw }

// NewValue checks representation, never schema validity. Limit the input
// before copying or sorting. Preserve number spellings even in nested data.
func NewValue(raw specification.JSONValue) (Value, error) {
	return boundedValue(raw, maxDepth)
}

func boundedValue(raw specification.JSONValue, depth int) (Value, error) {
	if len(raw) > 128<<10 {
		return Value{}, ErrLimit
	}
	decoder := jsontext.NewDecoder(strings.NewReader(string(raw)))
	for {
		_, err := decoder.ReadToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Value{}, ErrModel
		}
		if decoder.StackDepth() > depth {
			return Value{}, ErrLimit
		}
	}
	data := jsontext.Value(raw)
	if err := data.Format(jsontext.ReorderRawObjects(true)); err != nil {
		return Value{}, ErrModel
	}
	return Value{raw: specification.JSONValue(data)}, nil
}

type Operation struct{ Path, Method string }

func (o Operation) valid() bool {
	return validMethod(o.Method) && validPath(o.Path) && validTemplate(o.Path, nil)
}

// Parameters align with the effective parameter slice, including missing
// entries. The declaration supplies location, name and serialization policy.
type Request struct {
	Operation  Operation
	Parameters []Value
	Body       Value
	MediaType  string
}

type Category string

const (
	Positive Category = "positive"
	Negative Category = "negative"
	Boundary Category = "boundary"
)

type Validity string

const (
	Valid      Validity = "valid"
	Invalid    Validity = "intentionally_invalid"
	Unverified Validity = "unverified"
)

// Origin identifies a request site in the operation's ordered analysis.
// Site is one-based, zero for an operation-wide reason. Pointer is relative
// to the input value. Rule and Reason are engine codes.
type Origin struct {
	Site    int
	Pointer jsontext.Pointer
	Rule    specification.Feature
	Reason  specification.Reason
}

type Assertion uint8

const (
	CheckStatus Assertion = iota + 1
	CheckMedia
	CheckSchema
)

// A documented alternative refers to the exact normalized response key.
// Assertions apply only if that alternative is selected later.
type Alternative struct {
	Key        string
	Assertions []Assertion
}

// Expectation keeps conditional contract checks and an optional explicit
// status assertion independent. Zero means no established behavior.
type Expectation struct {
	Documented       []Alternative
	ConfiguredStatus int
	PolicyID         string
}

func validLabel(s string) bool {
	return utf8.ValidString(s) && strings.TrimSpace(s) != ""
}

func (e Expectation) Validate() error {
	if (e.ConfiguredStatus == 0) != (e.PolicyID == "") {
		return ErrModel
	}
	if e.ConfiguredStatus != 0 && (e.ConfiguredStatus < 100 || e.ConfiguredStatus > 599 || !validLabel(e.PolicyID)) {
		return ErrModel
	}
	previous := ""
	for _, alt := range e.Documented {
		if alt.Key <= previous || !status.MatchString(alt.Key) {
			return ErrModel
		}
		previous = alt.Key
		var last Assertion
		for _, a := range alt.Assertions {
			if a <= last || a > CheckSchema {
				return ErrModel
			}
			last = a
		}
	}
	return nil
}

// Case is output data. Task 021 assigns ID after deduplication.
type Case struct {
	ID, Title   string
	Category    Category
	Validity    Validity
	Request     Request
	Expectation Expectation
	Origins     []Origin
}

// ValidateMetadata checks local shape only. Binding to a revision and
// proving a particular rule or response applies require later planning.
func (c Case) ValidateMetadata() error {
	if !c.Request.Operation.valid() || (c.Request.Body.raw == "") != (c.Request.MediaType == "") ||
		c.Category != Positive && c.Category != Negative && c.Category != Boundary ||
		c.Validity != Valid && c.Validity != Invalid && c.Validity != Unverified || len(c.Origins) == 0 || len(c.Origins) > maxRecords {
		return ErrModel
	}
	if c.Request.MediaType != "" && !validLabel(c.Request.MediaType) {
		return ErrModel
	}
	// Bound cumulative validation work even if many entries reuse a string.
	remaining := maxBytes
	for _, o := range c.Origins {
		if o.Site < 0 || o.Site > maxRecords || len(o.Reason) > 128 || len(o.Rule) > 128 ||
			!validLabel(string(o.Reason)) || o.Rule != "" && !validLabel(string(o.Rule)) {
			return ErrModel
		}
		if len(o.Pointer) > 8192 || o.Site == 0 && o.Pointer != "" {
			return ErrModel
		}
		size := len(o.Pointer) + len(o.Reason) + len(o.Rule)
		if size > remaining {
			return ErrLimit
		}
		remaining -= size
		if !o.Pointer.IsValid() {
			return ErrModel
		}
	}
	return c.Expectation.Validate()
}

type Outcome string

const (
	Complete        Outcome = "complete"
	Partial         Outcome = "partial"
	NoEligible      Outcome = "no_eligible_cases"
	InvalidInput    Outcome = "invalid_input"
	ResourceLimited Outcome = "resource_limited"
	Cancelled       Outcome = "cancelled"
)

// Suite belongs to a single immutable specification revision.
type Suite struct {
	Revision, EngineVersion string
	Config                  Config
	Outcome                 Outcome
	Cases                   []Case
	Diagnostics             []Diagnostic
}

func (s Suite) ValidateOutcome() error {
	switch s.Outcome {
	case Complete, Partial:
		if len(s.Cases) == 0 {
			return ErrModel
		}
	case NoEligible, InvalidInput:
		if len(s.Cases) != 0 {
			return ErrModel
		}
	case ResourceLimited, Cancelled:
		// An incomplete prefix may be empty.
	default:
		return ErrModel
	}
	return nil
}
