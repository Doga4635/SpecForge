package specification

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestInputCeilings(t *testing.T) {
	const yaml = "openapi: 3.0.4\ninfo: {title: Demo, version: '1'}\npaths: {}\nx-data: "
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			wrap := func(value string) string {
				if format == "yaml" {
					return yaml + value
				}
				return extra(`"x-data":` + value)
			}
			for _, delta := range []int{-1, 0, 1} {
				prefix := wrap("0")
				inputs := []string{
					prefix + strings.Repeat(" ", DefaultMaxBytes-len(prefix)+delta),
					wrap(strings.Repeat("[", 62+delta) + "0" + strings.Repeat("]", 62+delta)),
					// Six base values including the root and one more for the sequence.
					wrap("[" + strings.Repeat("0,", 19992+delta) + "0]"),
					wrap("[" + strings.Repeat(`{"$ref":"#/info"},`, 255+delta) + `{"$ref":"#/info"}]`),
				}
				for i, src := range inputs {
					d, err := (Parser{}).Parse(t.Context(), []byte(src))
					if delta <= 0 {
						if err != nil || d.Title != "Demo" {
							t.Errorf("boundary %d offset %d: %v", i, delta, err)
						}
					} else if !reflect.DeepEqual(d, Document{}) || (!errors.Is(err, ErrLimit) && !(i == 1 && format == "yaml" && errors.Is(err, ErrSyntax))) {
						t.Errorf("excess %d: %v", i, err)
					}
				}
			}
		})
	}
}

func TestPipelineDeadlines(t *testing.T) {
	d := parseAnalysisInput(t, minimal)
	ctx, cancel := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer cancel()
	if got, err := (Parser{}).Parse(ctx, []byte(minimal)); !errors.Is(err, context.DeadlineExceeded) || !reflect.DeepEqual(got, Document{}) {
		t.Fatal("parse deadline")
	}
	rejectAnalysis(t, ctx, d, context.DeadlineExceeded)
	rejectReview(t, ctx, d, context.DeadlineExceeded, "")
}

func TestPipelineEquivalence(t *testing.T) {
	for _, name := range []string{"catalog", "operations", "schemas"} {
		t.Run(name, func(t *testing.T) {
			var first Document
			var report Analysis
			var locations []UsageContext
			for i := range 4 {
				data := fixture(t, name+[]string{".json", ".yaml"}[i%2])
				d := parseAnalysisInput(t, string(data))
				checkGraph(t, d)
				a := analyze(t, d)
				var contexts []UsageContext
				for _, op := range a.Operations {
					for _, site := range op.Sites {
						contexts = append(contexts, contextFor(t, d, site))
						if site.ID != 0 {
							root := a.Capabilities.Schemas[site.ID-1]
							want := root.Overall.Generation
							if site.Target == ResponseValidation {
								want = root.Overall.Validation
							}
							if root.ID != site.ID || site.Level != want {
								t.Fatal("wrong root level")
							}
						}
						for _, diag := range site.Diagnostics {
							if diag.ID == 0 {
								continue
							}
							local := a.Capabilities.Schemas[diag.ID-1]
							found := false
							for _, f := range local.Findings {
								level := f.Generation
								if site.Target == ResponseValidation {
									level = f.Validation
								}
								if f.Feature == diag.Feature && f.Reason == diag.Reason && level == diag.Level {
									found = true
								}
							}
							if !found || diag.Definition != fmt.Sprintf("#/schemas/nodes/%d", local.ID-1) {
								t.Fatal("untraceable finding")
							}
						}
					}
				}
				if i == 0 {
					first, report, locations = d, a, contexts
					continue
				}
				if !reflect.DeepEqual(first, d) || !reflect.DeepEqual(report, a) || !reflect.DeepEqual(locations, contexts) {
					t.Fatal("pipeline changed across encodings or runs")
				}
			}
		})
	}
}

func TestSharedPipeline(t *testing.T) {
	data := sharedWorkload(96)
	original := bytes.Clone(data)
	d, err := (Parser{}).Parse(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	a := analyze(t, d)
	if bytes.Count(data, []byte(`"$ref"`)) != 193 || len(a.Operations) != 96 || len(d.Schemas.Nodes) != 99 || !bytes.Equal(data, original) {
		t.Fatal("unexpected shared workload")
	}
	for i, op := range a.Operations {
		if op.Operation != i || op.Generation != Unsupported || op.Validation != Unsupported || len(op.Sites) != 3 {
			t.Fatal("lost restriction")
		}
		for _, site := range op.Sites[1:] {
			if site.ID != 1 || contextFor(t, d, site).Path != fmt.Sprintf("/groups/%03d/{id}", i) {
				t.Fatal("shared identity mismatch")
			}
			if !reflect.DeepEqual(siteReasons(site), []Reason{"recursive_target", "recursive_target", "pattern_outside_scope"}) {
				t.Fatal(siteReasons(site))
			}
		}
	}
}

func TestInvalidSchemaRelationships(t *testing.T) {
	for _, key := range []string{"allOf", "anyOf", "oneOf", "not", "items", "properties", "additionalProperties", "discriminator", "required"} {
		values := []string{"null"}
		if strings.HasSuffix(key, "Of") {
			values = append(values, "[]")
		}
		for _, value := range values {
			t.Run(key+"/"+value, func(t *testing.T) {
				for _, input := range []string{
					schemas(fmt.Sprintf(`"PRIVATE":{"type":"object",%q:%s}`, key, value)),
					"openapi: 3.0.4\ninfo: {title: Demo, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n    PRIVATE: {type: object, " + key + ": " + value + "}",
				} {
					reject(t, input, ErrInvalid)
				}
			})
		}
	}
}

func TestSchemaFieldLoss(t *testing.T) {
	for _, field := range []string{
		`"required":[]`, `"required":[null]`, `"required":["x","x"]`,
		`"title":null`, `"description":null`,
		`"discriminator":{}`, `"discriminator":{"propertyName":null}`, `"discriminator":{"propertyName":"kind","mapping":null}`,
	} {
		t.Run(field, func(t *testing.T) {
			reject(t, schemas(`"PRIVATE":{`+field+`}`), ErrInvalid)
			reject(t, "openapi: 3.0.4\ninfo: {title: Demo, version: '1'}\npaths: {}\ncomponents:\n  schemas:\n    PRIVATE: {"+field+"}", ErrInvalid)
		})
	}
}

func TestSchemaRelationshipLocations(t *testing.T) {
	const bad = `{"allOf":[]}`
	for _, src := range []string{
		schemas(`"A":{"properties":{"PRIVATE":` + bad + `}}`),
		schemas(`"A":{"type":"array","items":` + bad + `}`),
		schemas(`"A":{"oneOf":[` + bad + `]}`),
		schemas(`"A":{"additionalProperties":` + bad + `}`),
		pathsDocument(`"/x":{"post":{"requestBody":{"content":{"application/json":{"schema":` + bad + `}}},"responses":{"204":{"description":"ok"}}}}`),
		pathsDocument(`"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":{"schema":` + bad + `}}}}}}`),
		strings.Replace(string(sharedWorkload(2)), `"pattern":"[a-z]+"`, `"allOf":[]`, 1),
	} {
		reject(t, src, ErrInvalid)
	}
	g := graphFor(t, `"A":{"properties":{},"required":[""]},"B":{"type":"string","nullable":true,"default":null,"example":null}`)
	if !reflect.DeepEqual(g.Nodes[0].Required, []string{""}) || g.Nodes[1].Default != "null" || g.Nodes[1].Example != "null" {
		t.Fatal("valid empty name or null annotation lost")
	}
}

func TestNullSchemaUses(t *testing.T) {
	const media = `"content":{"application/json":{"schema":null}}`
	for name, path := range map[string]string{
		"null media": `"/x":{"get":{"responses":{"200":{"description":"ok","content":{"application/json":null}}}}}`,
		"response":   `"/x":{"get":{"responses":{"200":{"description":"ok",` + media + `}}}}`,
		"request":    `"/x":{"post":{"requestBody":{` + media + `},"responses":{"204":{"description":"ok"}}}}`,
		"parameter":  `"/x":{"get":{"parameters":[{"name":"q","in":"query","schema":null,"content":{"application/json":{}}}],"responses":{"204":{"description":"ok"}}}}`,
		"header":     `"/x":{"get":{"responses":{"200":{"description":"ok","headers":{"X":{"schema":null,"content":{"application/json":{}}}}}}}}`,
	} {
		t.Run(name, func(t *testing.T) { reject(t, pathsDocument(path), ErrInvalid) })
	}
}
