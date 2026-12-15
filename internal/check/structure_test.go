package check_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
)

// checkText parses and structure-checks text, returning parse and
// structure diagnostics together, as the CLI does.
func checkText(t testing.TB, name, text string) []diag.Diagnostic {
	t.Helper()
	tree, ds := syntax.Parse(ir.NewSource(name, []byte(text)))
	ds = append(ds, check.Structure(tree)...)
	diag.Sort(ds)
	return ds
}

func codes(ds []diag.Diagnostic) string {
	var c []string
	for _, d := range ds {
		c = append(c, d.Code)
	}
	return strings.Join(c, " ")
}

func TestStructureGoldens(t *testing.T) {
	for _, f := range testutil.Glob(t, "../../testdata/check/*.keel") {
		name := strings.TrimSuffix(filepath.Base(f), ".keel")
		t.Run(name, func(t *testing.T) {
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			ds := checkText(t, f, string(text))
			if len(ds) == 0 {
				t.Fatal("expected diagnostics")
			}
			b, err := json.MarshalIndent(ds, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			testutil.Golden(t, "../../testdata/check/"+name+".golden.json", append(b, '\n'))
		})
	}
}

func TestEveryStructureCodeHasAGolden(t *testing.T) {
	have := map[string]bool{}
	for _, f := range testutil.Glob(t, "../../testdata/check/*.keel") {
		text, _ := os.ReadFile(f)
		for _, d := range checkText(t, f, string(text)) {
			have[d.Code] = true
		}
	}
	for _, c := range []string{"E0101", "E0102", "E0103", "E0104", "E0105", "E0106", "E0107", "E0108", "E0109", "E0110", "A0101"} {
		if !have[c] {
			t.Errorf("no check golden produces %s", c)
		}
	}
}

func TestExamplesAreStructurallyClean(t *testing.T) {
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if ds := checkText(t, f, string(text)); len(ds) != 0 {
			t.Errorf("%s: %s\n%v", f, codes(ds), ds)
		}
	}
}

// Every example in the schema table must parse and be structurally clean.
func TestSchemaExamples(t *testing.T) {
	for _, k := range schema.All() {
		tree, ds := syntax.Parse(ir.NewSource(k.Head, []byte(k.Example)))
		if len(ds) != 0 {
			t.Errorf("%s: example does not parse: %v", k.Head, ds)
			continue
		}
		if len(tree.Roots) != 1 {
			t.Errorf("%s: example must be exactly one node, has %d", k.Head, len(tree.Roots))
			continue
		}
		root := tree.Node(tree.Roots[0])
		if root.Head != k.Head {
			t.Errorf("%s: example is a %q node", k.Head, root.Head)
		}
		// examples may call actions that are not declared in the example
		for _, d := range check.StructureNode(tree, tree.Roots[0]) {
			if d.Code == "E0101" && d.Found != "" && strings.Contains(d.Message, "reset") {
				continue
			}
			t.Errorf("%s: example %s: %s", k.Head, k.Example, d.Message)
		}
	}
	f := schema.File()
	tree, ds := syntax.Parse(ir.NewSource("file", []byte(f.Example)))
	if len(ds) != 0 {
		t.Fatalf("file example does not parse: %v", ds)
	}
	if ds := check.Structure(tree); len(ds) != 0 {
		t.Errorf("file example: %v", ds)
	}
}

func TestSuggestions(t *testing.T) {
	cases := []struct{ src, code, suggestion string }{
		{`(App (Buton :label "x" :on-click (set n 1)))`, "E0101", "Button"},
		{`(App (Button :label "x" :onclick (set n 1)))`, "E0102", ":on-click"},
		{`(App (Text :text "x" :gapp 2))`, "E0102", ""}, // Text has no gap; nothing close
	}
	for _, c := range cases {
		ds := checkText(t, "t", c.src)
		var got *diag.Diagnostic
		for i := range ds {
			if ds[i].Code == c.code {
				got = &ds[i]
				break
			}
		}
		if got == nil {
			t.Errorf("%s: no %s in %s", c.src, c.code, codes(ds))
			continue
		}
		have := ""
		if got.Fix != nil {
			have = got.Fix.Suggestion
		}
		if have != c.suggestion {
			t.Errorf("%s: suggestion %q, want %q", c.src, have, c.suggestion)
		}
	}
}

func TestSuggestionFixesApply(t *testing.T) {
	src := `(App (Buton :label "x" :on-click (set n 1)))`
	ds := checkText(t, "t", src)
	if len(ds) != 1 || ds[0].Fix == nil {
		t.Fatalf("%v", ds)
	}
	e := ds[0].Fix.Edits[0]
	fixed := src[:e.Start] + e.Text + src[e.End:]
	if fixed != `(App (Button :label "x" :on-click (set n 1)))` {
		t.Errorf("fixed = %s", fixed)
	}
	if again := checkText(t, "t", fixed); len(again) != 0 {
		t.Errorf("fixed source still has %s", codes(again))
	}
}

func TestPathsAreSet(t *testing.T) {
	ds := checkText(t, "t", `(App (VStack (Heading :text "x")))`)
	if len(ds) != 1 || ds[0].Code != "E0103" || ds[0].Path != "App/VStack[0]/Heading[0]" {
		t.Errorf("%+v", ds)
	}
}

func TestDiagnosticSpansPointAtOpeningOfForms(t *testing.T) {
	src := "(App\n  (VStack\n    (Heading :text \"x\")))"
	ds := checkText(t, "t", src)
	if len(ds) != 1 {
		t.Fatalf("%v", ds)
	}
	sp := ds[0].Span
	if src[sp.Start:sp.End] != "(Heading" || sp.Line != 3 || sp.Col != 5 {
		t.Errorf("span = %+v (%q)", sp, src[sp.Start:sp.End])
	}
}

func TestStructureNeverPanicsOnBrokenInput(t *testing.T) {
	inputs := []string{"", "(", ")", "()", "(App", "((a))", "(App (", "(a :b)", "(For :each)", "(App (VStack (", "5", ":kw", `"s"`, "(App :title)", "(If :test)"}
	for _, in := range inputs {
		checkText(t, "t", in)
	}
}

func FuzzStructure(f *testing.F) {
	for _, s := range []string{"", "(App (Text :text \"a\"))", "(If :test true (then (Text :text \"x\")))", "(For :each a :as t :key (field t id) (Text :text \"x\"))", "(action :name a (do (a)))"} {
		f.Add(s)
	}
	for _, p := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Fuzz(func(t *testing.T, s string) {
		tree, _ := syntax.Parse(ir.NewSource("f", []byte(s)))
		ds := check.Structure(tree)
		if len(ds) > diag.Limit {
			t.Fatalf("%d diagnostics exceed the cap", len(ds))
		}
	})
}

// A misspelled required prop is one mistake: E0102 names the right prop and
// carries the rename, so E0103 for the same prop is not reported on top
// (found by the mini eval: `:on-clik` gave both).
func TestMisspelledRequiredPropIsOneDiagnostic(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"near miss", `(App (state :name n :type Int :init 0) (Button :label "x" :on-clik (set n 1)))`, "E0102"},
		{"near miss of a label", `(App (Text :txt "x"))`, "E0102"},
		{"far from any prop", `(App (state :name n :type Int :init 0) (Button :label "x" :zzzzzzzz (set n 1)))`, "E0103 E0102"},
		{"missing and unrelated unknown", `(App (state :name n :type Int :init 0) (Button :label "x" :on-clik (set n 1) :bogus 1))`, "E0102 E0102"},
		{"really missing", `(App (state :name n :type Int :init 0) (Button :label "x"))`, "E0103"},
		{"an accessible name that is misspelled", `(App (state :name n :type Int :init 0) (Button :lable "x" :on-click (set n 1)))`, "E0102"},
	}
	for _, c := range cases {
		if got := codes(checkText(t, c.name, c.src)); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}
