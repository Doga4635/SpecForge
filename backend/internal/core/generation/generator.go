package generation

import (
	"context"
	"errors"

	spec "github.com/Doga4635/SpecForge/backend/internal/core/specification"
)

type CandidateStatus string

const (
	Generated     CandidateStatus = "generated"
	Unsupported   CandidateStatus = "unsupported"
	Unsatisfiable CandidateStatus = "unsatisfiable"
	Inconclusive  CandidateStatus = "inconclusive"
	Inconsistent  CandidateStatus = "inconsistent"
	Exhausted     CandidateStatus = "exhausted"
	Interrupted   CandidateStatus = "interrupted"
)

// Candidate refers to the unchanged document via Use and the one-based site.
// Definition identifies the relevant normalized node, possibly below Use.ID.
type Candidate struct {
	Status     CandidateStatus
	Validity   Validity
	Value      Value
	Use        spec.SchemaUse
	Definition spec.SchemaID
	Origin     Origin
	Diagnostic Diagnostic
	Reason     spec.Reason
}

// Generator borrows one successful immutable parse. Copies share allowances.
// Use sequentially, including through copies. Do not mutate any storage
// reachable from the document during the session or reuse it across revisions.
type Generator struct {
	doc                                         spec.Document
	analysis                                    spec.Analysis
	depth                                       int
	work, output, messages, origins, serialized *Budget
}

func NewGenerator(ctx context.Context, d spec.Document, c Config) (*Generator, error) {
	cfg, err := c.Effective()
	if err != nil {
		return nil, err
	}
	a, err := Prepare(ctx, d)
	if err != nil {
		return nil, err
	}
	// Effective has checked all four positive, bounded capacities.
	w, _ := NewBudget(cfg.Work)
	out, _ := NewBudget(cfg.TotalBytes)
	messages, _ := NewBudget(cfg.Diagnostics)
	origins, _ := NewBudget(maxBytes)
	serialized, _ := NewBudget(cfg.TotalBytes)
	return &Generator{doc: d, analysis: a, depth: cfg.Depth, work: w, output: out, messages: messages, origins: origins, serialized: serialized}, nil
}

type run struct {
	*Generator
	ctx        context.Context
	response   bool
	definition spec.SchemaID
	finding    int
}

type problem string

const (
	cancelled     problem = "cancelled"
	badInput      problem = "invalid_input"
	blocked       problem = "unsupported_schema"
	recursion     problem = "recursive_target"
	emptyDomain   problem = "empty_domain"
	mismatch      problem = "evaluation_failed"
	uncertain     problem = "no_witness"
	workLimit     problem = "work_limit"
	depthLimit    problem = "depth_limit"
	byteLimit     problem = "byte_limit"
	locationLimit problem = "location_limit"
	numericLimit  problem = "numeric_limit"
	originLimit   problem = "origin_limit"
)

func (r *run) charge(n int) problem {
	if r.ctx.Err() != nil {
		return cancelled
	}
	if r.work.Consume(n) != nil {
		return workLimit
	}
	return ""
}

func (r *run) failure(c Candidate, d Diagnostic, p problem) Candidate {
	c.Definition = r.definition
	c.Reason = spec.Reason(p)
	switch p {
	case cancelled:
		c.Status = Interrupted
		return c
	case missingInput, invalidValue, unsafeEncoding, conflict:
		c.Status = Inconsistent
		d.Code = Code(p)
	case unsupportedWire, headerDenied:
		c.Status = Unsupported
		d.Code = UnsupportedSerialization
	case invariant:
		c.Status = Inconclusive
		d.Code = InternalInvariant
	case badInput:
		c.Status = Inconsistent
		d.Code = InconsistentInput
	case blocked, recursion:
		c.Status = Unsupported
		d.Code = UnsupportedCapability
	case emptyDomain:
		c.Status = Unsatisfiable
		d.Code = StrategyLimitation
	case uncertain, mismatch, witnessGap:
		c.Status = Inconclusive
		d.Code = StrategyLimitation
	default:
		c.Status = Exhausted
		d.Code = LimitReached
	}
	if r.ctx.Err() != nil {
		c.Status = Interrupted
		c.Reason = "cancelled"
		return c
	}
	if r.work.Consume(1) != nil {
		c.Status = Exhausted
		c.Reason = "work_limit"
		return c
	}
	if r.messages.Consume(1) != nil {
		c.Status = Exhausted
		c.Reason = "diagnostic_limit"
		return c
	}
	d.Finding = r.finding
	c.Diagnostic = d
	return c
}

// Generate selects a zero-based operation and one-based analysis site.
// Direction comes from the site. Success establishes only schema constraints.
func (g *Generator) Generate(ctx context.Context, operation, site int) Candidate {
	c := Candidate{Validity: Unverified}
	if g == nil || g.work == nil {
		c.Status = Inconsistent
		c.Reason = "invalid_input"
		return c
	}
	r := run{Generator: g, ctx: ctx}
	var d Diagnostic
	if p := r.charge(1); p != "" {
		return r.failure(c, d, p)
	}
	if operation < 0 || operation >= len(g.analysis.Operations) || site < 1 || site > len(g.analysis.Operations[operation].Sites) {
		return r.failure(c, d, badInput)
	}
	s := g.analysis.Operations[operation].Sites[site-1]
	_, err := s.Context(g.doc)
	if err != nil && !errors.Is(err, spec.ErrLimit) {
		return r.failure(c, d, badInput)
	}
	op := g.doc.Operations[operation]
	d = Diagnostic{Operation: Operation{op.Path, op.Method}, Site: site}
	c.Use = s.SchemaUse
	r.response = s.Target == spec.ResponseValidation
	r.definition = s.ID
	// Site.Context checks associations before constructing the bounded pointer.
	if err != nil {
		return r.failure(c, d, locationLimit)
	}
	if p := r.policy(s); p != "" {
		return r.failure(c, d, p)
	}
	left := min(128<<10, *g.output.remaining)
	v, p := r.witness(s, left)
	if p != "" {
		return r.failure(c, d, p)
	}
	r.definition = s.ID
	if p = r.charge(1); p != "" {
		return r.failure(c, d, p)
	}
	const rule = "type"
	const reason = "schema_witness"
	// The final context observation precedes both retained-output charges.
	if ctx.Err() != nil {
		return r.failure(c, d, cancelled)
	}
	if g.origins.Consume(len(rule)+len(reason)) != nil {
		return r.failure(c, d, originLimit)
	}
	if g.output.Consume(len(v.raw)) != nil {
		return r.failure(c, d, byteLimit)
	}
	c.Definition = s.ID
	c.Status, c.Validity, c.Value = Generated, Valid, v
	c.Origin = Origin{Site: site, Rule: rule, Reason: reason}
	return c
}

// Even omitted descendants contribute to the generation aggregate. Response
// validation alone cannot authorize a generation strategy.
func (r *run) policy(s spec.Site) problem {
	for i, f := range s.Diagnostics {
		if p := r.charge(1); p != "" {
			return p
		}
		if f.Level >= spec.Unknown || f.Reason == "recursive_target" {
			r.finding = i + 1
			if f.ID != 0 {
				r.definition = f.ID
			}
			if f.Reason == "recursive_target" {
				return recursion
			}
			return blocked
		}
	}
	if s.ID == 0 || s.Eligibility >= spec.Unknown || r.analysis.Capabilities.Schemas[s.ID-1].Overall.Generation >= spec.Unknown {
		return blocked
	}
	return ""
}

// witness constructs and checks a value without publishing it. The enclosing
// value or request owns the single retained-output debit.
func (r *run) witness(s spec.Site, left int) (Value, problem) {
	raw, p := r.build(s.ID, 0, left)
	if p != "" {
		return Value{}, p
	}
	r.definition = s.ID
	if p = r.charge(1 + len(raw)/256); p != "" {
		return Value{}, p
	}
	v, err := NewValue(spec.JSONValue(raw))
	if err != nil {
		return Value{}, mismatch
	}
	if p = r.check(s.ID, string(v.raw), 0, true); p != "" {
		return Value{}, p
	}
	return v, ""
}
