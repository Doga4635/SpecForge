package generation

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

const queryParam = `{"name":"q","in":"query","schema":{"type":"string"}}`
const pathParam = `{"name":"id","in":"path","required":true,"schema":{"type":"string"}}`
const traceParam = `{"name":"X-Trace","in":"header","schema":{"type":"string"}}`

func TestParameterStyles(t *testing.T) {
	for _, explode := range []string{"true", "false"} {
		for _, tc := range []struct {
			path, param, raw, want string
			query, headers         []Field
		}{
			{"/p/{id}", pathParam, `"a:%2F"`, "/p/a%3A%252F", nil, nil},
			{"/p", queryParam, `""`, "/p", []Field{{"q", ""}}, nil},
			{"/p", queryParam, `"a;b=c&b+#"`, "/p", []Field{{"q", "a%3Bb%3Dc%26b%2B%23"}}, nil},
			{"/p", traceParam, `"x +%&/#"`, "/p", nil, []Field{{"X-Trace", "x +%&/#"}}},
			{"/p", `{"name":"q","in":"query","schema":{"type":"number"}}`, "1.2500e+01", "/p", []Field{{"q", "1.2500e%2B01"}}, nil},
		} {
			param := strings.Replace(tc.param, `"schema":`, `"explode":`+explode+`,"schema":`, 1)
			d := requestDoc(t, tc.path, param, "")
			in := operationInput(d)
			in.Parameters = []ParameterInput{binding(t, d, 0, tc.raw)}
			r := session(t, d, Config{}).BuildRequest(t.Context(), 0, in)
			if r.Status != Generated || r.Path != tc.want || !slices.Equal(r.Query, tc.query) || !slices.Equal(r.Headers, tc.headers) {
				t.Fatal(r)
			}
		}
	}
}

func TestUnsupportedParameters(t *testing.T) {
	for _, param := range []string{
		`{"name":"id","in":"path","required":true,"style":"matrix","schema":{"type":"string"}}`,
		`{"name":"id","in":"path","required":true,"style":"label","schema":{"type":"string"}}`,
		`{"name":"q","in":"query","style":"spaceDelimited","schema":{"type":"array","items":{"type":"string"}}}`,
		`{"name":"q","in":"query","style":"pipeDelimited","schema":{"type":"array","items":{"type":"string"}}}`,
		`{"name":"q","in":"query","style":"deepObject","explode":true,"schema":{"type":"object"}}`,
		`{"name":"q","in":"query","schema":{"type":"array","items":{"type":"string"}}}`,
		`{"name":"q","in":"query","allowReserved":true,"schema":{"type":"string"}}`,
		`{"name":"q","in":"query","content":{"application/json":{"schema":{"type":"string"}}}}`,
		`{"name":"X-Trace","in":"header","schema":{"type":"object"}}`,
		`{"name":"cookie","in":"cookie","required":true,"schema":{"type":"string"}}`,
	} {
		path := "/x"
		if strings.Contains(param, `"in":"path"`) {
			path += "/{id}"
		}
		d := requestDoc(t, path, param, "")
		in := operationInput(d)
		in.Parameters = []ParameterInput{binding(t, d, 0, "")}
		r := session(t, d, Config{}).BuildRequest(t.Context(), 0, in)
		rejectRequest(t, r, Unsupported, UnsupportedSerialization)
		if r.Diagnostic.Site != 1 || r.Diagnostic.Finding == 0 {
			t.Fatal(r)
		}
	}
	d := requestDoc(t, "/x", `{"name":"q","in":"query","schema":{"type":"string","nullable":true}}`, "")
	in := operationInput(d)
	g := session(t, d, Config{})
	if r := g.BuildRequest(t.Context(), 0, in); r.Status != Generated || r.Query != nil || len(r.Request.Parameters) != 1 || r.Request.Parameters[0] != (Value{}) {
		t.Fatal(r)
	}
	in.Parameters = []ParameterInput{binding(t, d, 0, "null")}
	rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedSerialization)
}

func TestHeaderAndCookiePolicy(t *testing.T) {
	for _, name := range []string{"Authorization", "ACCEPT", "Content-Type", "Host", "Cookie", "Connection", "Content-Length", "Transfer-Encoding", "Proxy-Authorization", "Forwarded", "X-Forwarded-For", "X-HTTP-Method-Override", "X-API-Key", "X-Token"} {
		d := requestDoc(t, "/p", strings.Replace(traceParam, "X-Trace", name, 1), "")
		in := operationInput(d)
		in.Parameters = []ParameterInput{binding(t, d, 0, `"secret"`)}
		rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedSerialization)
	}
	d := requestDoc(t, "/p", traceParam+","+strings.Replace(traceParam, "X-Trace", "x-trace", 1), "")
	rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, operationInput(d)), Inconsistent, ConflictingInput)
	for _, name := range []string{"bad name", "bad:name", "bad\nname", "🌱"} {
		if headerToken(name) {
			t.Fatal("accepted invalid header name")
		}
	}
	for _, name := range []string{"session", "bad;cookie", "bad name"} {
		d = requestDoc(t, "/p", fmt.Sprintf(`{"name":%q,"in":"cookie","schema":{"type":"string"}}`, name), "")
		in := operationInput(d)
		g := session(t, d, Config{})
		if r := g.BuildRequest(t.Context(), 0, in); r.Status != Generated {
			t.Fatal(r)
		}
		item := binding(t, d, 0, `"x;y=secret\r\n"`)
		in.Parameters = []ParameterInput{item}
		rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Unsupported, UnsupportedSerialization)
		in.Parameters = append(in.Parameters, item)
		rejectRequest(t, g.BuildRequest(t.Context(), 0, in), Inconsistent, ConflictingInput)
	}
}

func TestUnsafeComponents(t *testing.T) {
	for _, tc := range []struct {
		path, param string
		values      []string
	}{
		{"/x", traceParam, []string{"a\r\nInjected: secret", "a\tb", "\x00", "\x7f", "é", " leading", "trailing "}},
		{"/x", queryParam, []string{"a\n", "\x00", "\u0085"}},
		{"/{id}", pathParam, []string{"", "/", "a/b", "a\\b", "\r", ".", ".."}},
		{"/.{id}", pathParam, []string{"."}},
	} {
		d := requestDoc(t, tc.path, tc.param, "")
		for _, text := range tc.values {
			in := operationInput(d)
			v := binding(t, d, 0, `"unused"`)
			v.Value = encodedString(t, text)
			in.Parameters = []ParameterInput{v}
			rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, in), Inconsistent, UnsafeEncoding)
		}
	}
	for _, path := range []string{"//host", "/a/../b", "/a?b", "/a#b", "/a\\b", "/%", "/%xz", "/%2f", "/%5C", "/%2E.", "/%25", "/%00", "/%C0%AF", "/%C2%85", "/a b"} {
		d := requestDoc(t, path, "", "")
		rejectRequest(t, session(t, d, Config{}).BuildRequest(t.Context(), 0, operationInput(d)), Inconsistent, UnsafeEncoding)
	}
	d := requestDoc(t, "/a%20b%3F%23//c/", "", "")
	if r := session(t, d, Config{}).BuildRequest(t.Context(), 0, operationInput(d)); r.Path != "/a%20b%3F%23//c/" {
		t.Fatal(r)
	}
}

func TestRequestLimits(t *testing.T) {
	d := requestDoc(t, "/x", queryParam, "")
	in := operationInput(d)
	in.Parameters = []ParameterInput{binding(t, d, 0, `"🌱"`)}
	const size = len("POST/x?q=%F0%9F%8C%B1")
	base := session(t, d, Config{})
	r := base.BuildRequest(t.Context(), 0, in)
	if r.Status != Generated || *base.serialized.remaining != 1<<20-size || *base.output.remaining != 1<<20-6 {
		t.Fatal(r)
	}
	cost := 20000 - *base.work.remaining
	for _, delta := range []int{-1, 0, 1} {
		for _, cfg := range []Config{{TotalBytes: size + delta}, {Work: cost + delta}} {
			g := session(t, d, cfg)
			got := g.BuildRequest(t.Context(), 0, in)
			if delta < 0 {
				code := LimitReached
				if cfg.Work != 0 {
					code = ""
				}
				rejectRequest(t, got, Exhausted, code)
			} else if !reflect.DeepEqual(got, r) {
				t.Fatal(got)
			}
		}
	}
	g := session(t, d, Config{TotalBytes: size * 2})
	copy := *g
	for i := range 3 {
		got := copy.BuildRequest(t.Context(), 0, in)
		if i == 2 {
			rejectRequest(t, got, Exhausted, LimitReached)
		} else if got.Status != Generated {
			t.Fatal(got)
		}
	}
	if *g.serialized.remaining != 0 || *g.output.remaining != size*2-12 {
		t.Fatal("shared accounting")
	}
	in.Parameters[0].Value = encodedString(t, strings.Repeat(" ", 100000))
	rejectRequest(t, session(t, d, Config{TotalBytes: 150000}).BuildRequest(t.Context(), 0, in), Exhausted, LimitReached)
	d, in = mixed(t)
	ctx := &checkpoint{Context: t.Context(), stop: 100000}
	if got := session(t, d, Config{}).BuildRequest(ctx, 0, in); got.Status != Generated {
		t.Fatal(got)
	}
	for stop := 1; stop <= ctx.calls; stop++ {
		g := session(t, d, Config{})
		got := g.BuildRequest(&checkpoint{Context: t.Context(), stop: stop}, 0, in)
		rejectRequest(t, got, Interrupted, "")
		if *g.output.remaining != 1<<20 || *g.serialized.remaining != 1<<20 || *g.origins.remaining != maxBytes {
			t.Fatal("partial debit", stop)
		}
	}
}

func FuzzRequest(f *testing.F) {
	for _, s := range []string{"", "a+b &q=?#", "%2f%25", "🌱", "a\r\nHost: x", ".", "..", "a/b", "a\\b", "%2e%2e", "a%2Fb", "?#", " ", "\u0085", "\xff", "\x00"} {
		f.Add(s)
	}
	d := requestDoc(f, "/x", queryParam+","+traceParam, "")
	paths := requestDoc(f, "/p/{id}/{id}", pathParam, "")
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 || !utf8.ValidString(s) {
			return
		}
		v := encodedString(t, s)
		control, ascii := false, true
		for _, c := range s {
			control = control || c < 32 || (127 <= c && c <= 159)
			ascii = ascii && c <= 126
		}
		pathIn := operationInput(paths)
		id := binding(t, paths, 0, `""`)
		id.Value = v
		pathIn.Parameters = []ParameterInput{id}
		path := session(t, paths, Config{}).BuildRequest(t.Context(), 0, pathIn)
		if !reflect.DeepEqual(path, session(t, paths, Config{}).BuildRequest(t.Context(), 0, pathIn)) {
			t.Fatal("nondeterministic path")
		}
		if control || s == "" || s == "." || s == ".." || strings.ContainsAny(s, "/\\") {
			rejectRequest(t, path, Inconsistent, UnsafeEncoding)
		} else {
			parts := strings.Split(path.Path, "/")
			if path.Status != Generated || len(parts) != 4 || parts[0] != "" || parts[1] != "p" || parts[2] != parts[3] || strings.ContainsAny(parts[2], "?# +") || len(parts[2]) > 3*len(s) {
				t.Fatal("path shape")
			}
			if decoded, err := url.PathUnescape(parts[2]); err != nil || decoded != s {
				t.Fatal("path round trip")
			}
		}
		in := operationInput(d)
		for _, pos := range []int{1, 0} {
			item := binding(t, d, pos, `""`)
			item.Value = v
			in.Parameters = []ParameterInput{item}
			r := session(t, d, Config{}).BuildRequest(t.Context(), 0, in)
			if !reflect.DeepEqual(r, session(t, d, Config{}).BuildRequest(t.Context(), 0, in)) {
				t.Fatal("nondeterministic")
			}
			if control || (pos == 0 && (!ascii || strings.Trim(s, " ") != s)) {
				rejectRequest(t, r, Inconsistent, UnsafeEncoding)
				continue
			}
			if r.Status != Generated {
				t.Fatal("unexpected rejection", r.Status)
			}
			if pos == 1 {
				if len(r.Query) != 1 || strings.ContainsAny(r.Query[0].Value, "&=+#? /") || len(r.Query[0].Value) > 3*len(s) {
					t.Fatal("query")
				}
				decoded, err := url.QueryUnescape(r.Query[0].Value)
				if err != nil || decoded != s {
					t.Fatal("round trip")
				}
			} else {
				if len(r.Headers) != 1 || r.Headers[0].Value != s || strings.TrimSpace(s) != s {
					t.Fatal("header")
				}
				for _, c := range s {
					if c < 32 || c > 126 {
						t.Fatal("header control")
					}
				}
			}
		}
	})
}

func BenchmarkRequest(b *testing.B) {
	for _, name := range []string{"Scalar", "Multi", "Body", "Escaping"} {
		b.Run(name, func(b *testing.B) {
			d, in := mixed(b)
			if name == "Body" {
				d = requestDoc(b, "/x", "", jsonBody)
				in = operationInput(d)
				in.Body = &ValueInput{Schema: 1, Generate: true}
			} else if name != "Multi" {
				d = requestDoc(b, "/x", queryParam, "")
				in = operationInput(d)
				item := binding(b, d, 0, `"value"`)
				if name == "Escaping" {
					item.Value = encodedString(b, strings.Repeat("🌱 &+", 128))
				}
				in.Parameters = []ParameterInput{item}
			}
			ctx := context.Background()
			g := session(b, d, Config{})
			for b.Loop() {
				*g.work.remaining = 20000
				*g.output.remaining = 1 << 20
				*g.serialized.remaining = 1 << 20
				*g.origins.remaining = maxBytes
				if r := g.BuildRequest(ctx, 0, in); r.Status != Generated {
					b.Fatal(r)
				}
			}
		})
	}
}
