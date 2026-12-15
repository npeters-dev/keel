package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

// Whatever an agent sends, an op must not panic, and the file on disk is
// either untouched or free of errors and canonical.
func FuzzMutations(f *testing.F) {
	f.Add("patch", "App/VStack[0]/Heading[0]/:text", "", `"x"`)
	f.Add("patch", "App/VStack[0]/Button[0]/:disabled", "", `(= remaining 0)`)
	f.Add("insert", "App/VStack[0]", "first", `(Text :text "a")`)
	f.Add("insert", "", "after:keel", `(type :name T (Record :a Int))`)
	f.Add("insert", "state:todos", "last", `1`)
	f.Add("remove", "App/VStack[0]/For[3]", "", "")
	f.Add("move", "App/VStack[0]/HStack[1]", "App/VStack[0]/HStack[2]", "first")
	f.Add("move", "state:todos", "", "last")
	f.Add("write", "t.keel", "", `(App (Text :text "x"))`)
	f.Add("fix", "", "", "")
	f.Add("fix", "App/VStack[0]", "", "E0101")
	f.Add("patch", "#nope", "", `(`)
	f.Add("insert", "App", "before:App", `"atom"`)

	todo := example(f, "todo")
	f.Fuzz(func(t *testing.T, op, path, extra, form string) {
		dir := t.TempDir()
		file := filepath.Join(dir, "todo.keel")
		if err := os.WriteFile(file, []byte(todo), 0o644); err != nil {
			t.Fatal(err)
		}
		p, err := engine.Open(dir, engine.Options{})
		if err != nil {
			t.Fatal(err)
		}
		in := map[string]any{"file": "todo.keel"}
		switch op {
		case "patch":
			in["path"], in["form"] = path, form
		case "insert":
			in["parent"], in["position"], in["form"] = path, extra, form
		case "remove":
			in["path"] = path
		case "move":
			in["path"], in["to"], in["position"] = path, extra, form
		case "write":
			in["file"], in["source"], in["overwrite"] = path, form, true
		case "fix":
			in["path"] = path
			if form != "" {
				in["codes"] = []string{form}
			}
		default:
			t.Skip()
		}
		raw, _ := json.Marshal(in)
		res, e := p.Call(op, raw)
		if e != nil {
			return
		}
		var m *engine.MutationResult
		switch r := res.(type) {
		case *engine.MutationResult:
			m = r
		case *engine.FixResult:
			m = &r.MutationResult
		default:
			t.Fatalf("unexpected result %T", res)
		}
		target := file
		if op == "write" {
			target = filepath.Join(dir, path)
		}
		data, rerr := os.ReadFile(target)
		if !m.Applied {
			if op != "write" && string(data) != todo {
				t.Fatalf("a mutation that was not applied changed the file")
			}
			return
		}
		if rerr != nil {
			t.Fatal(rerr)
		}
		chk, ferr := p.Call("check", mustJSON(map[string]any{"file": filepath.Base(target)}))
		if ferr != nil || !chk.Passed() {
			t.Fatalf("an applied mutation left errors: %v %v\n%s", ferr, chk, data)
		}
		fm, _ := p.Call("fmt", mustJSON(map[string]any{"file": filepath.Base(target)}))
		if fm.(*engine.FmtResult).Changed {
			t.Fatalf("an applied mutation wrote a file that is not canonical:\n%s", data)
		}
	})
}

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
