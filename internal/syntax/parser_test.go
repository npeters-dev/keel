package syntax_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
)

func parse(t *testing.T, text string) (*ir.Tree, []diag.Diagnostic) {
	t.Helper()
	return syntax.Parse(ir.NewSource("t.keel", []byte(text)))
}

func codes(ds []diag.Diagnostic) string {
	var c []string
	for _, d := range ds {
		c = append(c, d.Code)
	}
	return strings.Join(c, ",")
}

func TestParseGoldens(t *testing.T) {
	files := testutil.Glob(t, "../../testdata/parse/*.keel")
	files = append(files, "../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel")
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".keel")
		t.Run(name, func(t *testing.T) {
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			tree, ds := syntax.Parse(ir.NewSource(f, text))
			if len(ds) != 0 {
				t.Fatalf("unexpected diagnostics: %v", ds)
			}
			testutil.Golden(t, "../../testdata/parse/"+name+".golden", []byte(ir.Dump(tree)))
		})
	}
}

func TestDiagnosticGoldens(t *testing.T) {
	for _, f := range testutil.Glob(t, "../../testdata/diag/*.keel") {
		name := strings.TrimSuffix(filepath.Base(f), ".keel")
		t.Run(name, func(t *testing.T) {
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			_, ds := syntax.Parse(ir.NewSource(f, text))
			if len(ds) == 0 {
				t.Fatal("expected diagnostics")
			}
			b, err := json.MarshalIndent(ds, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			testutil.Golden(t, "../../testdata/diag/"+name+".golden.json", append(b, '\n'))
		})
	}
}

func TestEveryParseCodeHasAGolden(t *testing.T) {
	want := []string{"E0001", "E0002", "E0003", "E0004", "E0005", "E0006", "E0007", "E0008", "E0009"}
	have := map[string]bool{}
	for _, f := range testutil.Glob(t, "../../testdata/diag/*.keel") {
		text, _ := os.ReadFile(f)
		_, ds := syntax.Parse(ir.NewSource(f, text))
		for _, d := range ds {
			have[d.Code] = true
		}
	}
	for _, c := range want {
		if !have[c] {
			t.Errorf("no diagnostic golden produces %s", c)
		}
	}
}

func TestStructure(t *testing.T) {
	tree, ds := parse(t, `(Button :label "Go" :on-click (set n (+ n 1)) (Text) (Text))`)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	if len(tree.Roots) != 1 {
		t.Fatalf("roots = %d", len(tree.Roots))
	}
	n := tree.Node(tree.Roots[0])
	if n.Head != "Button" || len(n.Props) != 2 || len(n.Children) != 2 {
		t.Fatalf("node = %+v", n)
	}
	if n.Props[0].Key != "label" || n.Props[1].Key != "on-click" {
		t.Errorf("props = %+v", n.Props)
	}
	call := tree.Node(n.Props[1].Value)
	if call.Head != "set" || len(call.Children) != 2 || call.Parent != n.ID {
		t.Errorf("handler = %+v", call)
	}
	if got := tree.Node(tree.Roots[0]).Span; got.Start != 0 || got.End != len(`(Button :label "Go" :on-click (set n (+ n 1)) (Text) (Text))`) {
		t.Errorf("span = %+v", got)
	}
	// every non-root node's Parent points at its owner
	tree.WalkAll(func(n *ir.Node) {
		for _, c := range n.Children {
			if tree.Node(c).Parent != n.ID {
				t.Errorf("child %d has parent %d, want %d", c, tree.Node(c).Parent, n.ID)
			}
		}
		for _, p := range n.Props {
			if tree.Node(p.Value).Parent != n.ID {
				t.Errorf("prop value %d has wrong parent", p.Value)
			}
		}
	})
}

func TestAtoms(t *testing.T) {
	tree, ds := parse(t, `7 "x" true false foo :kw`)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	kinds := []ir.NodeKind{ir.Int, ir.Str, ir.Bool, ir.Bool, ir.Ident, ir.Keyword}
	for i, k := range kinds {
		if tree.Node(tree.Roots[i]).Kind != k {
			t.Errorf("root %d kind = %s, want %s", i, tree.Node(tree.Roots[i]).Kind, k)
		}
	}
	if tree.Node(tree.Roots[3]).Bool {
		t.Error("false parsed as true")
	}
}

func TestKeywordValueIsAKeywordAtom(t *testing.T) {
	tree, ds := parse(t, `(a :x :y :z 1)`)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	n := tree.Node(tree.Roots[0])
	if len(n.Props) != 2 || tree.Node(n.Props[0].Value).Kind != ir.Keyword || n.Props[1].Key != "z" {
		t.Errorf("props = %+v", n.Props)
	}
}

func TestPropAfterChildStillRecorded(t *testing.T) {
	tree, ds := parse(t, `(a (b) :x 1)`)
	if codes(ds) != "E0008" {
		t.Fatalf("codes = %s", codes(ds))
	}
	n := tree.Node(tree.Roots[0])
	if len(n.Props) != 1 || len(n.Children) != 1 {
		t.Errorf("node = %+v", n)
	}
}

func TestDuplicatePropKeepsBoth(t *testing.T) {
	tree, ds := parse(t, `(a :x 1 :x 2)`)
	if codes(ds) != "E0009" {
		t.Fatalf("codes = %s", codes(ds))
	}
	n := tree.Node(tree.Roots[0])
	if len(n.Props) != 2 {
		t.Fatalf("props = %+v", n.Props)
	}
	if v, _ := n.Prop("x"); tree.Node(v).Int != 1 {
		t.Error("first prop should win in lookups")
	}
}

func TestMissingValueRecordsNoProp(t *testing.T) {
	tree, ds := parse(t, `(a :x)`)
	if codes(ds) != "E0007" {
		t.Fatalf("codes = %s", codes(ds))
	}
	if n := tree.Node(tree.Roots[0]); len(n.Props) != 0 || n.Span.End != 6 {
		t.Errorf("node = %+v", n)
	}
}

func TestHeadlessRecovery(t *testing.T) {
	tree, ds := parse(t, "(1 (a b) c)\n(ok)")
	if codes(ds) != "E0006" {
		t.Fatalf("codes = %s", codes(ds))
	}
	if len(tree.Roots) != 2 {
		t.Fatalf("roots = %d, want 2 (recovery must resume after the bad list)", len(tree.Roots))
	}
	if h := tree.Node(tree.Roots[0]).Head; h != "" {
		t.Errorf("headless node has head %q", h)
	}
	if h := tree.Node(tree.Roots[1]).Head; h != "ok" {
		t.Errorf("second root head = %q", h)
	}
}

func TestStrayCloseResumes(t *testing.T) {
	tree, ds := parse(t, "(a) ) (b)")
	if codes(ds) != "E0005" || len(tree.Roots) != 2 {
		t.Errorf("codes=%s roots=%d", codes(ds), len(tree.Roots))
	}
}

func TestUnclosedReportsOutermost(t *testing.T) {
	src := "(App\n  (VStack\n    (Text :text \"a\")\n"
	tree, ds := parse(t, src)
	if codes(ds) != "E0004" {
		t.Fatalf("codes = %s", codes(ds))
	}
	d := ds[0]
	if d.Span.Line != 1 || d.Span.Col != 1 {
		t.Errorf("reported at %d:%d, want the outermost ( at 1:1", d.Span.Line, d.Span.Col)
	}
	if d.Expected != "))" || len(d.Legal) != 2 || d.Legal[0] != "App at 1:1" || d.Legal[1] != "VStack at 2:3" {
		t.Errorf("expected=%q legal=%v", d.Expected, d.Legal)
	}
	if e := d.Fix.Edits[0]; e.Start != len(src) || e.Text != "))" {
		t.Errorf("fix = %+v", d.Fix)
	}
	// the tree is still usable
	if app := tree.Node(tree.Roots[0]); app.Head != "App" || len(app.Children) != 1 {
		t.Errorf("recovered tree = %+v", app)
	}
}

func TestAppliedFixesParseClean(t *testing.T) {
	cases := []string{"(a (b (c", "(x t.done)", "(a) )", "(a b.c.d)"}
	for _, in := range cases {
		_, ds := parse(t, in)
		if len(ds) == 0 {
			t.Fatalf("%q: expected diagnostics", in)
		}
		fixed := applyEdits(in, ds)
		if _, again := parse(t, fixed); len(again) != 0 {
			t.Errorf("%q -> %q still has %s", in, fixed, codes(again))
		}
	}
}

// applyEdits applies every diagnostic's fix edits, back to front.
func applyEdits(s string, ds []diag.Diagnostic) string {
	var edits []diag.Edit
	for _, d := range ds {
		if d.Fix != nil {
			edits = append(edits, d.Fix.Edits...)
		}
	}
	for i := len(edits) - 1; i >= 0; i-- {
		e := edits[i]
		s = s[:e.Start] + e.Text + s[e.End:]
	}
	return s
}

func TestDepthLimit(t *testing.T) {
	deep := strings.Repeat("(a ", syntax.MaxDepth+50) + strings.Repeat(")", syntax.MaxDepth+50)
	_, ds := parse(t, deep)
	if codes(ds) != "E0001" {
		t.Errorf("codes = %s", codes(ds))
	}
	ok := strings.Repeat("(a ", syntax.MaxDepth) + strings.Repeat(")", syntax.MaxDepth)
	if _, ds := parse(t, ok); len(ds) != 0 {
		t.Errorf("depth %d should parse, got %v", syntax.MaxDepth, ds)
	}
}

func TestDiagnosticsAreSortedAndCapped(t *testing.T) {
	_, ds := parse(t, strings.Repeat("@ ", 300))
	if len(ds) != diag.Limit {
		t.Errorf("got %d diagnostics, want %d", len(ds), diag.Limit)
	}
}

func TestExamplesParseClean(t *testing.T) {
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, ds := syntax.Parse(ir.NewSource(f, text)); len(ds) != 0 {
			t.Errorf("%s: %v", f, ds)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{"", "(", ")", "(a", "(a :b", "((a))", "(a :b :c)", "t.done", "\"", "(1 2)", "(a (b) :c 1)"} {
		f.Add(s)
	}
	for _, p := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Fuzz(func(t *testing.T, s string) {
		tree, ds := syntax.Parse(ir.NewSource("f", []byte(s)))
		if len(ds) > diag.Limit {
			t.Fatalf("%d diagnostics exceed the cap", len(ds))
		}
		tree.WalkAll(func(n *ir.Node) {
			if n.Span.Start < 0 || n.Span.End < n.Span.Start || n.Span.End > len(s) {
				t.Fatalf("bad span %+v", n.Span)
			}
		})
	})
}
