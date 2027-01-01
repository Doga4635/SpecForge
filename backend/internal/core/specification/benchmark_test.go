package specification

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// A bounded fan-out workload. Each operation reuses two schema references.
func sharedWorkload(count int) []byte {
	paths := make([]string, count)
	for i := range paths {
		paths[i] = fmt.Sprintf(`"/groups/%03d/{id}":{"post":{
 "parameters":[{"in":"path","name":"id","required":true,"schema":{"type":"integer","minimum":0}}],
 "requestBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Group"}}}},
 "responses":{"200":{"description":"ok","content":{"application/json":{"schema":{"$ref":"#/components/schemas/Group"}}}}}
 }}`, i)
	}
	input := schemas(`"Group":{"type":"object","properties":{
 "children":{"type":"array","items":{"$ref":"#/components/schemas/Group"}},
 "label":{"type":"string","pattern":"[a-z]+"}}}`)
	return []byte(strings.Replace(input, `"paths":{}`, `"paths":{`+strings.Join(paths, ",")+"}", 1))
}

func BenchmarkEngine(b *testing.B) {
	for _, work := range []struct {
		name string
		data []byte
	}{
		{"Catalog", fixture(b, "catalog.json")},
		{"Inventory", fixture(b, "operations.yaml")},
		{"Shared96", sharedWorkload(96)},
	} {
		b.Run(work.name, func(b *testing.B) {
			ctx := b.Context()
			doc, err := (Parser{}).Parse(ctx, work.data)
			if err != nil {
				b.Fatal(err)
			}
			if _, err := Analyze(ctx, doc); err != nil {
				b.Fatal(err)
			}
			// Prepare read-only source and typed inputs once for isolated normalization.
			root, encoded, err := decode(work.data)
			if err != nil {
				b.Fatal(err)
			}
			var spec openapi3.T
			if err := json.Unmarshal(encoded, &spec); err != nil {
				b.Fatal(err)
			}
			refs, err := preparePathRefs(ctx, root, spec.Paths)
			if err != nil {
				b.Fatal(err)
			}
			if err := offlineLoader(ctx).ResolveRefsIn(&spec, nil); err != nil {
				b.Fatal(err)
			}
			for _, stage := range []struct {
				name string
				run  func() error
			}{
				{"Parse", func() error { _, err := (Parser{}).Parse(ctx, work.data); return err }},
				{"Normalize", func() error { _, err := normalize(ctx, &spec, refs, root); return err }},
				{"Classify", func() error { _, err := Classify(ctx, doc); return err }},
				{"Analyze", func() error { _, err := Analyze(ctx, doc); return err }},
				{"Pipeline", func() error {
					d, err := (Parser{}).Parse(ctx, work.data)
					if err != nil {
						return err
					}
					_, err = Analyze(ctx, d)
					return err
				}},
			} {
				b.Run(stage.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if err := stage.run(); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}
