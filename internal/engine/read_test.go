package engine_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

func TestCheck(t *testing.T) {
	p, _ := project(t, map[string]string{
		"ok.keel":  example(t, "todo"),
		"bad.keel": `(App (VStack (Buton :label "x")))`,
	})
	ok := call(t, p, "check", map[string]any{"file": "ok.keel"}).(*engine.CheckResult)
	if !ok.OK || len(ok.Diagnostics) != 0 || ok.Counts.Error != 0 || ok.Diagnostics == nil {
		t.Errorf("%+v", ok)
	}
	bad := call(t, p, "check", map[string]any{"file": "bad.keel"}).(*engine.CheckResult)
	if bad.OK || bad.Counts.Error != 1 || bad.Diagnostics[0].Code != "E0101" {
		t.Errorf("%+v", bad)
	}
	if !strings.Contains(bad.Text(), "E0101 error") || !strings.Contains(bad.Text(), "1 errors, 0 warnings") {
		t.Errorf("text:\n%s", bad.Text())
	}
	if ok.Text() != "ok\n" {
		t.Errorf("text %q", ok.Text())
	}
}

func TestOutline(t *testing.T) {
	p, _ := project(t, map[string]string{"todo.keel": example(t, "todo")})
	r := call(t, p, "outline", map[string]any{"depth": 2}).(*engine.OutlineResult)
	var paths []string
	for _, e := range r.Entries {
		paths = append(paths, e.Path)
	}
	want := []string{"keel", "App", "state:todos", "state:draft", "state:filter", "derived:visible", "derived:remaining",
		"action:add-todo", "App/VStack[0]"}
	for _, w := range want {
		found := false
		for _, g := range paths {
			if g == w {
				found = true
			}
		}
		if !found {
			t.Errorf("outline lacks %s: %v", w, paths)
		}
	}
	for _, e := range r.Entries {
		if strings.Count(e.Path, "/") > 1 && !strings.HasPrefix(e.Path, "state:") {
			t.Errorf("depth 2 shows %s", e.Path)
		}
	}

	// types
	for _, e := range r.Entries {
		switch e.Path {
		case "state:todos":
			if e.Type != "(List Todo)" {
				t.Errorf("state type %q", e.Type)
			}
		case "derived:remaining":
			if e.Type != "Int" {
				t.Errorf("derived type %q", e.Type)
			}
		}
	}

	// a subtree
	sub := call(t, p, "outline", map[string]any{"path": "App/VStack[0]", "depth": 1}).(*engine.OutlineResult)
	if len(sub.Entries) != 1 || sub.Entries[0].Kind != "VStack" {
		t.Errorf("%+v", sub.Entries)
	}
	deep := call(t, p, "outline", map[string]any{"path": "App/VStack[0]", "depth": 2}).(*engine.OutlineResult)
	if len(deep.Entries) < 5 || deep.Entries[1].Path != "App/VStack[0]/Heading[0]" {
		t.Errorf("%+v", deep.Entries)
	}
	if !strings.Contains(deep.Entries[1].Summary, ":text") {
		t.Errorf("summary %q", deep.Entries[1].Summary)
	}

	// a limit
	lim := call(t, p, "outline", map[string]any{"depth": 9, "limit": 3}).(*engine.OutlineResult)
	if len(lim.Entries) != 3 || !lim.Truncated {
		t.Errorf("limit: %d entries, truncated %v", len(lim.Entries), lim.Truncated)
	}
	if e := callErr(t, p, "outline", map[string]any{"path": "App/Nope[0]"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	} else if d, ok := e.Detail.(map[string]any); !ok || d["resolved"] != "App" || len(d["candidates"].([]string)) == 0 {
		t.Errorf("no candidates in %v", e.Detail)
	}
	if e := callErr(t, p, "outline", map[string]any{"depth": -1}); e.Code != engine.CodeInput {
		t.Errorf("%v", e)
	}
}

func TestInspect(t *testing.T) {
	p, _ := counter(t)
	r := call(t, p, "inspect", map[string]any{"path": "App/VStack[0]/Button[1]"}).(*engine.InspectResult)
	if r.Kind != "Button" || r.Props["label"] != `"Increment"` || r.Props["on-click"] != "(set count (+ count 1))" {
		t.Errorf("%+v", r)
	}
	if r.Source != `(Button :label "Increment" :on-click (set count (+ count 1)))` {
		t.Errorf("source %q", r.Source)
	}
	var keys []string
	for _, m := range r.Missing {
		keys = append(keys, m.Key)
	}
	if !contains(keys, "disabled") || contains(keys, "label") {
		t.Errorf("missing %v", keys)
	}

	text := call(t, p, "inspect", map[string]any{"path": "App/VStack[0]/Text[0]"}).(*engine.InspectResult)
	if text.Props["text"] != `(fmt "Count: {}" count)` || len(text.Deps) != 1 || text.Deps[0] != "count" {
		t.Errorf("%+v", text)
	}
	if text.Span.Line != 6 {
		t.Errorf("span %+v", text.Span)
	}

	st := call(t, p, "inspect", map[string]any{"path": "state:count"}).(*engine.InspectResult)
	if st.Type != "Int" {
		t.Errorf("state type %q", st.Type)
	}
	expr := call(t, p, "inspect", map[string]any{"path": "App/VStack[0]/Button[1]/:on-click"}).(*engine.InspectResult)
	if expr.Kind != "set" || len(expr.Children) == 0 {
		t.Errorf("%+v", expr)
	}
	atom := call(t, p, "inspect", map[string]any{"path": "state:count/:init"}).(*engine.InspectResult)
	if atom.Kind != "Int" || atom.Source != "0" {
		t.Errorf("%+v", atom)
	}
	if e := callErr(t, p, "inspect", map[string]any{"path": "App/Nope"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "inspect", nil); e.Code != engine.CodeInput {
		t.Errorf("%v", e)
	}
	if !strings.Contains(r.Text(), "source:\n(Button") {
		t.Errorf("text:\n%s", r.Text())
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func TestFmt(t *testing.T) {
	p, dir := project(t, map[string]string{"a.keel": `(App   (Text :text "y"))`, "bad.keel": `(App (Text`, "late.keel": `(Text (b) :text "late")`})
	r := call(t, p, "fmt", map[string]any{"file": "a.keel"}).(*engine.FmtResult)
	if !r.OK || !r.Changed || r.Source != "(keel :version 1)\n\n(App (Text :text \"y\"))\n" {
		t.Errorf("%+v", r)
	}
	if readFile(t, dir, "a.keel") != `(App   (Text :text "y"))` {
		t.Error("fmt must not write")
	}
	again := call(t, p, "fmt", map[string]any{"source": r.Source}).(*engine.FmtResult)
	if !again.OK || again.Changed || again.Source != r.Source {
		t.Errorf("not idempotent: %+v", again)
	}
	bad := call(t, p, "fmt", map[string]any{"file": "bad.keel"}).(*engine.FmtResult)
	if bad.OK || bad.Source != "" || bad.Diagnostics[0].Code != "E0004" {
		t.Errorf("%+v", bad)
	}
	late := call(t, p, "fmt", map[string]any{"file": "late.keel"}).(*engine.FmtResult)
	if !late.OK || !strings.Contains(late.Source, `(Text :text "late" (b))`) {
		t.Errorf("E0008 must not block formatting: %+v", late)
	}
	if e := callErr(t, p, "fmt", map[string]any{"file": "a.keel", "source": "(App)"}); e.Code != engine.CodeInput {
		t.Errorf("%v", e)
	}
	// an empty source is a source, not an absent one
	empty := call(t, p, "fmt", map[string]any{"source": ""}).(*engine.FmtResult)
	if !empty.OK || empty.Source != "(keel :version 1)\n" {
		t.Errorf("%+v", empty)
	}
}

func TestSchemaOp(t *testing.T) {
	p, _ := counter(t)
	all := call(t, p, "schema", nil).(*engine.SchemaResult)
	if !strings.Contains(string(all.Schema), `"Button"`) {
		t.Error("the schema lacks Button")
	}
	one := call(t, p, "schema", map[string]any{"kind": "Button"}).(*engine.SchemaResult)
	if len(one.Schema) >= len(all.Schema) || !strings.Contains(string(one.Schema), `"example"`) {
		t.Errorf("one kind: %s", one.Schema)
	}
	cat := call(t, p, "schema", map[string]any{"diagnostics": true}).(*engine.SchemaResult)
	if len(cat.Catalogue) < 20 || cat.Schema != nil {
		t.Errorf("catalogue: %d entries", len(cat.Catalogue))
	}
	e := callErr(t, p, "schema", map[string]any{"kind": "Nope"})
	if d, _ := e.Detail.(map[string][]string); e.Code != engine.CodeInput || !contains(d["kinds"], "Button") {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "schema", map[string]any{"kind": "Button", "diagnostics": true}); e.Code != engine.CodeInput {
		t.Errorf("%v", e)
	}
}

func TestBuild(t *testing.T) {
	p, dir := project(t, map[string]string{"todo.keel": example(t, "todo"), "bad.keel": `(App (Buton))`})
	r := call(t, p, "build", map[string]any{"file": "todo.keel", "outDir": "out"}).(*engine.BuildResult)
	if !r.OK || len(r.Files) != 3 || r.Files[0].Path != "out/index.html" || r.Files[0].Bytes == 0 {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(readFile(t, dir, "out/index.html"), "<title>Todos</title>") {
		t.Error("index.html is wrong")
	}
	def := call(t, p, "build", map[string]any{"file": "todo.keel"}).(*engine.BuildResult)
	if def.Files[2].Path != "dist/app.js" {
		t.Errorf("default dir: %+v", def.Files)
	}
	bad := call(t, p, "build", map[string]any{"file": "bad.keel", "outDir": "never"}).(*engine.BuildResult)
	if bad.OK || len(bad.Files) != 0 || len(bad.Diagnostics) == 0 {
		t.Errorf("%+v", bad)
	}
	if _, err := readFileErr(dir, "never/index.html"); err == nil {
		t.Error("nothing may be written for a file with errors")
	}
	for _, out := range []string{"../escape", "/tmp/keel-escape"} {
		if e := callErr(t, p, "build", map[string]any{"file": "todo.keel", "outDir": out}); e.Code != engine.CodeOutside {
			t.Errorf("outDir %q: %v", out, e)
		}
	}
}

func TestBuildUnconfinedForTheCommandLine(t *testing.T) {
	p, _ := project(t, map[string]string{"c.keel": example(t, "counter")}, engine.Options{UnconfinedOutput: true})
	out := t.TempDir()
	r := call(t, p, "build", map[string]any{"outDir": out}).(*engine.BuildResult)
	if !r.OK || r.Files[0].Path != out+"/index.html" {
		t.Errorf("%+v", r)
	}
}

func TestRender(t *testing.T) {
	p, _ := project(t, map[string]string{"todo.keel": example(t, "todo")})
	btn := call(t, p, "render", map[string]any{"path": "App/VStack[0]/HStack[1]/Button[1]"}).(*engine.RenderResult)
	if btn.HTML != `<button type="button" data-k="App/VStack[0]/HStack[1]/Button[1]" data-h-click="2">Add</button>` {
		t.Errorf("button: %s", btn.HTML)
	}
	row := call(t, p, "render", map[string]any{"path": "App/VStack[0]/HStack[1]"}).(*engine.RenderResult)
	if !strings.HasPrefix(row.HTML, `<div class="h-stack gap-2 wrap"`) || !strings.HasSuffix(row.HTML, "</div>") ||
		strings.Count(row.HTML, "<input") != 1 || strings.Count(row.HTML, "<button") != 1 {
		t.Errorf("nested element: %s", row.HTML)
	}
	icon := call(t, p, "render", map[string]any{"path": "App/VStack[0]/For[3]/HStack[0]"}).(*engine.RenderResult)
	if !strings.Contains(icon.HTML, "<svg") || !strings.HasSuffix(icon.HTML, "</div>") || strings.Contains(icon.HTML, "<template") {
		t.Errorf("a row template element: %s", icon.HTML)
	}
	whole := call(t, p, "render", nil).(*engine.RenderResult)
	if !strings.HasPrefix(whole.HTML, "<!doctype html>") {
		t.Errorf("whole page: %.40s", whole.HTML)
	}
	e := callErr(t, p, "render", map[string]any{"path": "App/VStack[0]/For[3]"})
	d, _ := e.Detail.(map[string][]string)
	if e.Code != engine.CodeInput || len(d["below"]) == 0 || d["below"][0] != "App/VStack[0]/For[3]/HStack[0]" {
		t.Errorf("an anchor has no element: %v %v", e, e.Detail)
	}
	if e := callErr(t, p, "render", map[string]any{"path": "App/Nope"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
}

func TestCheckStagesStructureBeforeTypes(t *testing.T) {
	// a structure error no longer hides the type errors elsewhere in the file
	p, _ := project(t, map[string]string{
		"s.keel": `(App (state :name n :type Int :init "x") (Buton :label "x" :on-click (set n 1)))`,
		"p.keel": `(App (state :name n :type Int :init "x") (Text :text "x")`,
		"t.keel": `(App (state :name n :type Int :init "x") (Text :text n))`,
	})
	for file, want := range map[string]string{"s.keel": "E0201 E0101", "p.keel": "E0004", "t.keel": "E0201 E0201"} {
		r := call(t, p, "check", map[string]any{"file": file}).(*engine.CheckResult)
		if got := strings.Join(codes(r.Diagnostics), " "); got != want {
			t.Errorf("%s: codes %q, want %q", file, got, want)
		}
	}
}

func TestFmtUsesCanonicalPropOrder(t *testing.T) {
	p, _ := counter(t)
	r := call(t, p, "fmt", map[string]any{"source": `(App (Text :note "n" :tone (sym muted) :text "t" :id "x"))`}).(*engine.FmtResult)
	want := "(keel :version 1)\n\n(App (Text :id \"x\" :text \"t\" :tone (sym muted) :note \"n\"))\n"
	if r.Source != want {
		t.Errorf("got %q want %q", r.Source, want)
	}
}

// The examples are committed in canonical form: fmt must not change them.
func TestExamplesAreCanonical(t *testing.T) {
	p, _ := project(t, map[string]string{"counter.keel": example(t, "counter"), "todo.keel": example(t, "todo"), "kanban.keel": example(t, "kanban")})
	for _, f := range []string{"counter", "todo", "kanban"} {
		r := call(t, p, "fmt", map[string]any{"file": f + ".keel"}).(*engine.FmtResult)
		if !r.OK || r.Changed {
			t.Errorf("%s is not canonical; run: go run ./cmd/keel fmt -w examples/%s.keel", f, f)
		}
	}
}

func TestSchemaHasEveryKind(t *testing.T) {
	p, _ := counter(t)
	r := call(t, p, "schema", nil).(*engine.SchemaResult)
	var s struct {
		Version int `json:"version"`
		Kinds   []struct {
			Head string `json:"head"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal(r.Schema, &s); err != nil || s.Version != 1 || len(s.Kinds) != 56 {
		t.Errorf("version %d kinds %d err %v", s.Version, len(s.Kinds), err)
	}
}

// The type pass runs on the parts of a file that have no structure errors, so
// one check shows every error; the result says which checking was skipped
// (all of it after parse errors, the parts with errors after structure errors).
func TestResultsSayWhichCheckingWasSkipped(t *testing.T) {
	p, _ := project(t, map[string]string{
		"s.keel": `(App (state :name n :type Int :init "x") (Buton :label "x" :on-click (set n 1)))`,
		"t.keel": `(App (state :name n :type Int :init "x") (Text :text n))`,
		"p.keel": `(App (state :name n :type Int :init "x") (Text :text "x")`,
	})
	s := call(t, p, "check", map[string]any{"file": "s.keel"}).(*engine.CheckResult)
	if len(s.Skipped) != 1 || s.Skipped[0] != "types-partial" || !strings.Contains(s.Text(), "skipped the parts with errors") || s.Counts.Error != 2 {
		t.Errorf("structure error: skipped %v errors %d\n%s", s.Skipped, s.Counts.Error, s.Text())
	}
	ty := call(t, p, "check", map[string]any{"file": "t.keel"}).(*engine.CheckResult)
	if len(ty.Skipped) != 0 || strings.Contains(ty.Text(), "did not run") || strings.Contains(ty.Text(), "skipped") {
		t.Errorf("type errors only: skipped %v", ty.Skipped)
	}
	pe := call(t, p, "check", map[string]any{"file": "p.keel"}).(*engine.CheckResult)
	if len(pe.Skipped) != 1 || pe.Skipped[0] != "types" || !strings.Contains(pe.Text(), "type checking did not run") {
		t.Errorf("parse error: skipped %v\n%s", pe.Skipped, pe.Text())
	}
	m := mustMutation(t, call(t, p, "patch", map[string]any{"file": "s.keel", "path": "App/Buton[0]", "form": `(Buton :label "y" :on-click (set n 1))`}))
	if len(m.Skipped) != 1 || m.Skipped[0] != "types-partial" || !strings.Contains(m.Text(), "skipped the parts with errors") {
		t.Errorf("a rejected mutation: %v", m.Skipped)
	}
}

// The schema lists the keys of the theme in scope, so an agent need not guess
// the color roles or the spacing steps. They are part of the one JSON
// document, in the text form as well.
func TestSchemaListsTheTokenKeys(t *testing.T) {
	p, _ := counter(t)
	r := call(t, p, "schema", nil).(*engine.SchemaResult)
	var doc struct {
		Version int                 `json:"version"`
		Tokens  map[string][]string `json:"tokens"`
	}
	if err := json.Unmarshal(r.Schema, &doc); err != nil {
		t.Fatalf("the schema is not one JSON document: %v", err)
	}
	if doc.Version != 1 {
		t.Errorf("version %d", doc.Version)
	}
	if got := strings.Join(doc.Tokens["weight"], " "); got != "regular medium bold" {
		t.Errorf("weight keys %q", got)
	}
	if got := strings.Join(doc.Tokens["color"], " "); !strings.Contains(got, "surface-alt") || !strings.Contains(got, "on-primary") || !strings.Contains(got, "danger") {
		t.Errorf("color keys %q", got)
	}
	if got := doc.Tokens["space"]; len(got) != 13 || got[0] != "0" || got[12] != "12" {
		t.Errorf("space keys %v", got)
	}
	if len(doc.Tokens) != 8 {
		t.Errorf("%d categories", len(doc.Tokens))
	}
	// the text form is that same document and nothing else
	var again map[string]any
	if err := json.Unmarshal([]byte(r.Text()), &again); err != nil {
		t.Errorf("the text form is not a single JSON document: %v", err)
	}
	// a single kind carries no tokens
	one := call(t, p, "schema", map[string]any{"kind": "Button"}).(*engine.SchemaResult)
	var kind map[string]any
	if err := json.Unmarshal(one.Schema, &kind); err != nil || kind["tokens"] != nil {
		t.Errorf("one kind: tokens %v err %v", kind["tokens"], err)
	}
}
