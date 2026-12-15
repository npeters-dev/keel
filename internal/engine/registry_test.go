package engine_test

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

// validate checks a value against the subset of JSON Schema the op schemas
// use: type, properties, required, additionalProperties, enum, items and
// $ref into $defs of the root schema.
func validate(root map[string]any, schema map[string]any, v any, at string) []string {
	if ref, ok := schema["$ref"].(string); ok {
		target := any(root)
		for _, seg := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			m, ok := target.(map[string]any)
			if !ok {
				return []string{at + ": bad $ref " + ref}
			}
			target = m[seg]
		}
		tm, ok := target.(map[string]any)
		if !ok {
			return []string{at + ": unresolved $ref " + ref}
		}
		return validate(root, tm, v, at)
	}
	var errs []string
	if typ, ok := schema["type"].(string); ok {
		okType := false
		switch typ {
		case "object":
			_, okType = v.(map[string]any)
		case "array":
			_, okType = v.([]any)
		case "string":
			_, okType = v.(string)
		case "boolean":
			_, okType = v.(bool)
		case "integer":
			f, isNum := v.(float64)
			okType = isNum && f == float64(int64(f))
		}
		if !okType {
			return []string{fmt.Sprintf("%s: want %s, got %T", at, typ, v)}
		}
	}
	if enum, ok := schema["enum"].([]any); ok {
		found := false
		for _, e := range enum {
			if e == v {
				found = true
			}
		}
		if !found {
			errs = append(errs, fmt.Sprintf("%s: %v not in %v", at, v, enum))
		}
	}
	if obj, ok := v.(map[string]any); ok {
		props, _ := schema["properties"].(map[string]any)
		if req, ok := schema["required"].([]any); ok {
			for _, r := range req {
				if _, has := obj[r.(string)]; !has {
					errs = append(errs, fmt.Sprintf("%s: missing required %q", at, r))
				}
			}
		}
		for k, val := range obj {
			ps, known := props[k].(map[string]any)
			if !known {
				if schema["additionalProperties"] == false || props != nil {
					errs = append(errs, fmt.Sprintf("%s: field %q is not in the schema", at, k))
				}
				continue
			}
			errs = append(errs, validate(root, ps, val, at+"."+k)...)
		}
	}
	if arr, ok := v.([]any); ok {
		if items, ok := schema["items"].(map[string]any); ok {
			for i, e := range arr {
				errs = append(errs, validate(root, items, e, fmt.Sprintf("%s[%d]", at, i))...)
			}
		}
	}
	return errs
}

func parseSchema(t testing.TB, name, text string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("%s is not valid JSON: %v", name, err)
	}
	return m
}

func TestRegistry(t *testing.T) {
	want := []string{"check", "schema", "outline", "inspect", "patch", "insert", "remove", "move", "write", "fix", "fmt", "render", "build"}
	var got []string
	seen := map[string]bool{}
	for _, op := range engine.Ops() {
		got = append(got, op.Name)
		if seen[op.Name] {
			t.Errorf("duplicate op %s", op.Name)
		}
		seen[op.Name] = true
		if !regexp.MustCompile(`^[a-z]+$`).MatchString(op.Name) {
			t.Errorf("op name %q must be lowercase letters", op.Name)
		}
		if len(op.Doc) < 40 || !strings.HasSuffix(op.Doc, ".") {
			t.Errorf("%s: write a real doc sentence: %q", op.Name, op.Doc)
		}
		if op.In == nil {
			t.Errorf("%s: no input type", op.Name)
		}
		parseSchema(t, op.Name+" input", op.Input)
		parseSchema(t, op.Name+" output", op.Output)
		if l, ok := engine.Lookup(op.Name); !ok || l.Name != op.Name {
			t.Errorf("Lookup(%s)", op.Name)
		}
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("ops %v, want %v", got, want)
	}
	mutating := map[string]bool{"patch": true, "insert": true, "remove": true, "move": true, "write": true, "fix": true}
	for _, op := range engine.Ops() {
		if op.Mutates != mutating[op.Name] {
			t.Errorf("%s: Mutates = %v", op.Name, op.Mutates)
		}
	}
	if _, ok := engine.Lookup("nope"); ok {
		t.Error("Lookup of an unknown op")
	}
}

// Every field of an input struct is described by the input schema and the
// other way round, and mutating ops take ifHash and dryRun.
func TestInputSchemasMatchTheStructs(t *testing.T) {
	for _, op := range engine.Ops() {
		s := parseSchema(t, op.Name, op.Input)
		props, _ := s["properties"].(map[string]any)
		var inSchema, inStruct []string
		for k := range props {
			inSchema = append(inSchema, k)
		}
		for i := 0; i < op.In.NumField(); i++ {
			inStruct = append(inStruct, strings.Split(op.In.Field(i).Tag.Get("json"), ",")[0])
		}
		sort.Strings(inSchema)
		sort.Strings(inStruct)
		if strings.Join(inSchema, ",") != strings.Join(inStruct, ",") {
			t.Errorf("%s: schema has %v, struct has %v", op.Name, inSchema, inStruct)
		}
		if s["additionalProperties"] != false {
			t.Errorf("%s: input schemas must forbid additional properties", op.Name)
		}
		if op.Mutates {
			for _, k := range []string{"ifHash", "dryRun"} {
				if _, has := props[k]; !has && op.Name != "write" || !has && k == "ifHash" {
					t.Errorf("%s lacks %s", op.Name, k)
				}
			}
		}
		for k, v := range props {
			if _, ok := v.(map[string]any)["type"]; !ok {
				t.Errorf("%s.%s has no type", op.Name, k)
			}
		}
	}
}

// Real results of every op validate against the op's output schema, and
// real inputs against the input schema.
func TestSchemasDescribeRealPayloads(t *testing.T) {
	p, _ := project(t, map[string]string{"todo.keel": example(t, "todo"), "bad.keel": `(App (Buton))`})
	h := call(t, p, "check", map[string]any{"file": "todo.keel"}).(*engine.CheckResult).SourceHash
	cases := []struct {
		op string
		in map[string]any
	}{
		{"check", map[string]any{"file": "todo.keel"}},
		{"check", map[string]any{"file": "bad.keel"}},
		{"schema", nil},
		{"schema", map[string]any{"kind": "Button"}},
		{"schema", map[string]any{"diagnostics": true}},
		{"outline", map[string]any{"file": "todo.keel", "path": "App/VStack[0]", "depth": 2, "limit": 5}},
		{"outline", map[string]any{"file": "bad.keel"}},
		{"inspect", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/HStack[1]/Button[1]"}},
		{"inspect", map[string]any{"file": "todo.keel", "path": "state:todos"}},
		{"inspect", map[string]any{"file": "todo.keel", "path": "state:filter/:init"}},
		{"fmt", map[string]any{"file": "todo.keel"}},
		{"fmt", map[string]any{"source": "(App"}},
		{"render", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]"}},
		{"render", map[string]any{"file": "bad.keel"}},
		{"build", map[string]any{"file": "todo.keel", "outDir": "out"}},
		{"build", map[string]any{"file": "bad.keel", "outDir": "out"}},
		{"patch", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]/:text", "form": `"Tasks"`, "dryRun": true, "ifHash": h}},
		{"patch", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]/:text", "form": `1`}},
		{"patch", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]/:text", "form": `(`}},
		{"insert", map[string]any{"file": "todo.keel", "parent": "App/VStack[0]", "position": "first", "form": `(Text :text "x")`, "dryRun": true}},
		{"remove", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]", "dryRun": true}},
		{"move", map[string]any{"file": "todo.keel", "path": "App/VStack[0]/Heading[0]", "to": "App/VStack[0]", "position": "last", "dryRun": true}},
		{"fix", map[string]any{"file": "bad.keel", "dryRun": true}},
		{"fix", map[string]any{"file": "todo.keel", "codes": []string{"E0101"}, "path": "App", "ifHash": h}},
		{"write", map[string]any{"file": "w.keel", "source": `(App (Text :text "x"))`, "dryRun": true}},
		{"write", map[string]any{"file": "w.keel", "source": `(App (Text :text "x"))`, "overwrite": true, "ifHash": ""}},
	}
	for _, c := range cases {
		op, _ := engine.Lookup(c.op)
		var in any = map[string]any{}
		if c.in != nil {
			in = parseAny(t, c.in)
		}
		if errs := validate(parseSchema(t, c.op, op.Input), parseSchema(t, c.op, op.Input), in, "input"); len(errs) > 0 {
			t.Errorf("%s input %v: %v", c.op, c.in, errs)
		}
		raw, _ := json.Marshal(c.in)
		res, err := p.Call(c.op, raw)
		if err != nil {
			t.Errorf("%s %v: %v", c.op, c.in, err)
			continue
		}
		out, _ := json.Marshal(res)
		root := parseSchema(t, c.op, op.Output)
		if errs := validate(root, root, parseAny(t, json.RawMessage(out)), "output"); len(errs) > 0 {
			t.Errorf("%s %v: %v\n%s", c.op, c.in, errs, out)
		}
		if res.Text() == "" {
			t.Errorf("%s: empty text form", c.op)
		}
	}
}

func parseAny(t testing.TB, v any) any {
	t.Helper()
	raw, _ := json.Marshal(v)
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A schema that is wrong must be noticed by the validator itself.
func TestValidatorCatchesMistakes(t *testing.T) {
	s := parseSchema(t, "x", `{"type":"object","required":["a"],"additionalProperties":false,"properties":{"a":{"type":"integer"},"b":{"type":"string","enum":["x"]}}}`)
	for _, bad := range []string{`{}`, `{"a":"1"}`, `{"a":1.5}`, `{"a":1,"c":2}`, `{"a":1,"b":"y"}`, `[]`} {
		if errs := validate(s, s, parseAny(t, json.RawMessage(bad)), "v"); len(errs) == 0 {
			t.Errorf("%s should not validate", bad)
		}
	}
}
