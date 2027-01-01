package specification

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Support is an ordered policy assessment, never a verdict on an instance.
type Support uint8

const (
	Supported Support = iota + 1
	Limited
	Unknown
	Unsupported
)

// Capability describes the two planned consumers independently.
type Capability struct {
	Generation, Validation Support
}

func (c *Capability) include(other Capability) {
	c.Generation = max(c.Generation, other.Generation)
	c.Validation = max(c.Validation, other.Validation)
}

type Feature string
type Reason string

// Finding belongs to its containing schema. Feature names and explanations
// are policy constants and never include input strings.
type Finding struct {
	Feature     Feature
	Reason      Reason
	Explanation string
	Capability
}

type SchemaCapability struct {
	ID       SchemaID
	Overall  Capability
	Findings []Finding
}

type Capabilities struct {
	Schemas []SchemaCapability
	Uses    []SchemaUse
}

var ErrGraph = errors.New("invalid normalized schema graph")

// Allow eight findings per node on average at the maximum graph size.
// A smaller graph may use the entire allowance.
const maxFindings = 8 * maxSchemaNodes

type analysis struct {
	result                   Capabilities
	children                 [][]int
	incoming                 []int
	links, records, findings int
	nameBytes                int
}

// Classify analyzes a normalized document without resolving references.
// On failure the entire result is discarded.
func Classify(ctx context.Context, d Document) (Capabilities, error) {
	return new(analysis).classify(ctx, d)
}

func (a *analysis) classify(ctx context.Context, d Document) (Capabilities, error) {
	if err := ctx.Err(); err != nil {
		return Capabilities{}, err
	}
	size := len(d.Schemas.Nodes)
	if size > maxSchemaNodes {
		return Capabilities{}, ErrLimit
	}
	a.children = make([][]int, size)
	a.incoming = make([]int, size)
	a.result.Schemas = make([]SchemaCapability, size)
	if err := a.index(ctx, d); err != nil {
		return Capabilities{}, err
	}
	if err := a.aggregate(ctx, d.Schemas.Nodes); err != nil {
		return Capabilities{}, err
	}
	for i := range a.result.Uses {
		if err := ctx.Err(); err != nil {
			return Capabilities{}, err
		}
		u := &a.result.Uses[i]
		if u.ID != 0 {
			overall := a.result.Schemas[u.ID-1].Overall
			if u.Target == RequestGeneration {
				u.Level = overall.Generation
			} else {
				u.Level = overall.Validation
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return Capabilities{}, err
	}
	return a.result, nil
}

func (a *analysis) charge(ctx context.Context, count int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if count > maxMetadataItems-a.records {
		return ErrLimit
	}
	a.records += count
	return nil
}

func (a *analysis) link(ctx context.Context, parent int, s Schema) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	a.links++
	if a.links > maxSchemaEdges {
		return ErrLimit
	}
	if s.ID < 1 || int(s.ID) > len(a.children) || s.Ref != "" && !strings.HasPrefix(s.Ref, "#/") {
		return ErrGraph
	}
	child := int(s.ID) - 1
	a.incoming[child]++
	if parent >= 0 {
		a.children[parent] = append(a.children[parent], child)
	}
	return nil
}

// Bound the only source strings hashed for policy decisions, even if a
// caller constructs a graph directly instead of using Parser.
func (a *analysis) name(name string) error {
	if len(name) > maxMetadataBytes-a.nameBytes {
		return ErrLimit
	}
	a.nameBytes += len(name)
	return nil
}

func (a *analysis) index(ctx context.Context, d Document) error {
	for _, c := range d.Schemas.Components {
		if err := a.link(ctx, -1, c.Schema); err != nil {
			return err
		}
	}
	for i, n := range d.Schemas.Nodes {
		if err := a.charge(ctx, len(n.Required)); err != nil {
			return err
		}
		if int(n.ID) != i+1 || n.AdditionalProperties.Allowed != nil && n.AdditionalProperties.Schema != nil {
			return ErrGraph
		}
		for _, name := range n.Required {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := a.name(name); err != nil {
				return err
			}
		}
		for _, p := range n.Properties {
			if err := a.name(p.Name); err != nil {
				return err
			}
			if err := a.link(ctx, i, p.Schema); err != nil {
				return err
			}
		}
		for _, s := range []*Schema{n.AdditionalProperties.Schema, n.Items, n.Not} {
			if s != nil {
				if err := a.link(ctx, i, *s); err != nil {
					return err
				}
			}
		}
		for _, group := range [][]Schema{n.AllOf, n.AnyOf, n.OneOf} {
			for _, s := range group {
				if err := a.link(ctx, i, s); err != nil {
					return err
				}
			}
		}
	}
	for i, op := range d.Operations {
		if err := a.operationUses(ctx, i, op); err != nil {
			return err
		}
	}
	return nil
}

// Tarjan's algorithm finishes child components first. Every member of a
// strongly connected component reaches the same features. Combine the
// local policies and already finished children once for the whole group.
func (a *analysis) aggregate(ctx context.Context, nodes []SchemaNode) error {
	size := len(nodes)
	order, low := make([]int, size), make([]int, size)
	active := make([]bool, size)
	stack := make([]int, 0, size)
	next := 0
	var visit func(int) error
	visit = func(i int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		next++
		order[i], low[i] = next, next
		active[i] = true
		stack = append(stack, i)
		self := false
		for _, j := range a.children[i] {
			if err := ctx.Err(); err != nil {
				return err
			}
			self = self || j == i
			if order[j] == 0 {
				if err := visit(j); err != nil {
					return err
				}
				low[i] = min(low[i], low[j])
			} else if active[j] {
				low[i] = min(low[i], order[j])
			}
		}
		if low[i] != order[i] {
			return nil
		}
		start := len(stack) - 1
		for stack[start] != i {
			start--
		}
		members := stack[start:]
		if err := a.finish(ctx, nodes, members, active, self || len(members) > 1); err != nil {
			return err
		}
		stack = stack[:start]
		return nil
	}
	for i := range nodes {
		if order[i] == 0 {
			if err := visit(i); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *analysis) finish(ctx context.Context, nodes []SchemaNode, members []int, active []bool, recursive bool) error {
	overall := Capability{Supported, Supported}
	for _, v := range members {
		if err := ctx.Err(); err != nil {
			return err
		}
		result := &a.result.Schemas[v]
		result.ID = nodes[v].ID
		local, err := policy(ctx, nodes[v], recursive, a.incoming[v] > 1)
		if err != nil {
			return err
		}
		result.Findings = local
		a.findings += len(result.Findings)
		if a.findings > maxFindings {
			return fmt.Errorf("%w: schema findings", ErrLimit)
		}
		for _, f := range result.Findings {
			overall.include(f.Capability)
		}
		for _, child := range a.children[v] {
			if !active[child] {
				overall.include(a.result.Schemas[child].Overall)
			}
		}
	}
	for _, v := range members {
		active[v] = false
		a.result.Schemas[v].Overall = overall
	}
	return nil
}
