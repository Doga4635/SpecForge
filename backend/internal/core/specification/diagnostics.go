package specification

import (
	"context"
	"fmt"
)

// Diagnostic is local to a Site. ID zero denotes an operation rule with
// no definition. Definition addresses the normalized graph, never source.
type Diagnostic struct {
	ID          SchemaID
	Definition  string
	Feature     Feature
	Reason      Reason
	Level       Support
	Explanation string
}

// Site keeps the original schema assessment separate from operation rules.
// Identifiers from the document are available only through Context.
type Site struct {
	SchemaUse
	Required    bool
	Eligibility Support
	Diagnostics []Diagnostic
	position    sitePosition
}

// OperationAnalysis follows the document's operation and response order.
// Generation covers declared request inputs only. Validation and Responses
// assess documented body and header schemas only. NotApplicable leaves
// baseline generation, status and body-presence checks undecided.
type OperationAnalysis struct {
	Operation              int
	Generation, Validation Support
	Responses              []Support
	Sites                  []Site
}

type Analysis struct {
	Capabilities Capabilities
	Operations   []OperationAnalysis
}

// Analyze evaluates planned capability only. It never authorizes execution,
// checks satisfiability, projects schemas, generates cases or validates data.
func Analyze(ctx context.Context, d Document) (Analysis, error) {
	var a analysis
	caps, err := a.classify(ctx, d)
	if err != nil {
		return Analysis{}, err
	}
	b := assessment{nodes: d.Schemas.Nodes, analysis: &a, seen: make([]int, len(a.children))}
	out := Analysis{Capabilities: caps}
	for i, op := range d.Operations {
		if err := ctx.Err(); err != nil {
			return Analysis{}, err
		}
		r, err := b.operation(ctx, i, op)
		if err != nil {
			return Analysis{}, err
		}
		out.Operations = append(out.Operations, r)
	}
	if err := ctx.Err(); err != nil {
		return Analysis{}, err
	}
	if b.cursor != len(caps.Uses) {
		return Analysis{}, ErrGraph
	}
	return out, nil
}

type assessment struct {
	*analysis
	nodes                 []SchemaNode
	cursor                int
	seen                  []int
	queue                 []int
	serial, work, emitted int
}

func (b *assessment) emit(site *Site, d Diagnostic) error {
	if b.emitted >= maxFindings {
		return fmt.Errorf("%w: located diagnostics", ErrLimit)
	}
	b.emitted++
	site.Diagnostics = append(site.Diagnostics, d)
	return nil
}

// One visit per distinct node per use. Count even duplicate and back edges
// before deduplication. A bounded queue avoids recursive path expansion.
func (b *assessment) locate(ctx context.Context, site *Site) error {
	b.serial++
	b.queue = b.queue[:0]
	enqueue := func(i int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if b.work >= maxMetadataItems {
			return fmt.Errorf("%w: diagnostic traversal", ErrLimit)
		}
		b.work++
		if b.seen[i] != b.serial {
			b.seen[i] = b.serial
			b.queue = append(b.queue, i)
		}
		return nil
	}
	if err := enqueue(int(site.ID) - 1); err != nil {
		return err
	}
	for head := 0; head < len(b.queue); head++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		i := b.queue[head]
		s := b.result.Schemas[i]
		for _, f := range s.Findings {
			level := f.Generation
			if site.Target == ResponseValidation {
				level = f.Validation
			}
			if level == Supported {
				continue
			}
			d := Diagnostic{ID: s.ID, Definition: fmt.Sprintf("#/schemas/nodes/%d", i), Feature: f.Feature, Reason: f.Reason, Level: level, Explanation: f.Explanation}
			if err := b.emit(site, d); err != nil {
				return err
			}
		}
		for _, child := range b.children[i] {
			if err := enqueue(child); err != nil {
				return err
			}
		}
	}
	return nil
}
