package format_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/format"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
)

func parse(t testing.TB, text string) *ir.Tree {
	t.Helper()
	tree, ds := syntax.Parse(ir.NewSource("t.keel", []byte(text)))
	if len(ds) != 0 {
		t.Fatalf("parse %q: %v", text, ds)
	}
	return tree
}

func fmtText(t testing.TB, text string, o format.Options) string {
	t.Helper()
	return string(format.Format(parse(t, text), o))
}

func TestFormatGoldens(t *testing.T) {
	for _, f := range testutil.Glob(t, "../../testdata/fmt/*.in") {
		name := strings.TrimSuffix(filepath.Base(f), ".in")
		t.Run(name, func(t *testing.T) {
			in, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			got := fmtText(t, string(in), format.Options{})
			testutil.Golden(t, "../../testdata/fmt/"+name+".out", []byte(got))
			// idempotent, and the output means the same thing
			if again := fmtText(t, got, format.Options{}); again != got {
				t.Errorf("not idempotent:\n%s\n---\n%s", got, again)
			}
			if !ir.Equal(parse(t, string(in)), parse(t, got)) {
				t.Errorf("formatting changed the tree")
			}
		})
	}
}

func TestFlatWhenItFits(t *testing.T) {
	got := fmtText(t, "(a   :x  1\n  (b)   (c))", format.Options{})
	if got != "(a :x 1 (b) (c))\n" {
		t.Errorf("got %q", got)
	}
}

func TestBreaksAtWidth(t *testing.T) {
	got := fmtText(t, `(a :x 1 :y 2 (b :z 3) (c))`, format.Options{Width: 12})
	want := "(a :x 1 :y 2\n  (b :z 3)\n  (c))\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestLeadingAtomChildrenStayOnTheHeadLine(t *testing.T) {
	got := fmtText(t, `(match filter (case (sym all) todos) (case (sym done) todos))`, format.Options{Width: 30})
	want := "(match filter\n  (case (sym all) todos)\n  (case (sym done) todos))\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// a list child first: everything goes on its own line
	got = fmtText(t, `(when (!= (trim draft) "") (do (set a 1) (set b 2)))`, format.Options{Width: 30})
	want = "(when\n  (!= (trim draft) \"\")\n  (do (set a 1) (set b 2)))\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPropsMoveToTheirOwnLineWhenTheyDoNotFit(t *testing.T) {
	got := fmtText(t, `(Button :label "Add" :on-click (do (push todos x) (set draft "")))`, format.Options{Width: 40})
	want := "(Button :label \"Add\"\n  :on-click (do\n    (push todos x)\n    (set draft \"\")))\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPropsAlwaysPrecedeChildren(t *testing.T) {
	in := `(Text (b) :text "late")`
	if _, ds := syntax.Parse(ir.NewSource("t", []byte(in))); len(ds) == 0 {
		t.Fatal("expected E0008")
	}
	tree, _ := syntax.Parse(ir.NewSource("t", []byte(in)))
	if got := string(format.Format(tree, format.Options{})); got != "(Text :text \"late\" (b))\n" {
		t.Errorf("got %q", got)
	}
}

func TestPropOrder(t *testing.T) {
	order := func(head string) []string {
		if head == "Text" {
			return []string{"id", "text", "size", "note"}
		}
		return nil
	}
	got := fmtText(t, `(Text :note "n" :other 1 :size 5 :id "i" :text "t") (Other :b 1 :a 2)`, format.Options{Order: order})
	want := "(Text :id \"i\" :text \"t\" :size 5 :note \"n\" :other 1)\n\n(Other :b 1 :a 2)\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestEnsureVersion(t *testing.T) {
	o := format.Options{EnsureVersion: true}
	got := fmtText(t, `(App (Text :text "x"))`, o)
	if got != "(keel :version 1)\n\n(App (Text :text \"x\"))\n" {
		t.Errorf("got %q", got)
	}
	if again := fmtText(t, got, o); again != got {
		t.Errorf("not idempotent: %q", again)
	}
	existing := fmtText(t, `(keel :version 1) (App)`, o)
	if strings.Count(existing, "keel") != 1 {
		t.Errorf("version duplicated: %q", existing)
	}
	if empty := fmtText(t, ``, o); empty != "(keel :version 1)\n" {
		t.Errorf("empty file = %q", empty)
	}
	if empty := fmtText(t, ``, format.Options{}); empty != "" {
		t.Errorf("empty file without version = %q", empty)
	}
}

func TestTopLevelBlankLines(t *testing.T) {
	got := fmtText(t, "(state :name a)(state :name b)(derived :name c)(state :name d)", format.Options{})
	want := "(state :name a)\n(state :name b)\n\n(derived :name c)\n\n(state :name d)\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestNoTrailingWhitespace(t *testing.T) {
	text, err := os.ReadFile("../../examples/todo.keel")
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{20, 40, 80, 120} {
		out := fmtText(t, string(text), format.Options{Width: w})
		for i, line := range strings.Split(out, "\n") {
			if line != strings.TrimRight(line, " ") {
				t.Errorf("width %d line %d has trailing space: %q", w, i+1, line)
			}
		}
		if !strings.HasSuffix(out, ")\n") || strings.HasSuffix(out, "\n\n") {
			t.Errorf("width %d: bad file ending %q", w, out[len(out)-5:])
		}
	}
}

func roundTripFiles(t testing.TB) []string {
	var files []string
	for _, pat := range []string{"../../examples/*.keel", "../../testdata/parse/*.keel", "../../testdata/fmt/*.in"} {
		fs, err := filepath.Glob(pat)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, fs...)
	}
	return files
}

func TestRoundTrip(t *testing.T) {
	for _, f := range roundTripFiles(t) {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := string(text)
		if tree, ds := syntax.Parse(ir.NewSource(f, text)); len(ds) != 0 {
			_ = tree
			continue // error inputs are not formattable
		}
		for _, w := range []int{16, 40, 80, 200} {
			for _, ensure := range []bool{false, true} {
				o := format.Options{Width: w, EnsureVersion: ensure}
				once := fmtText(t, src, o)
				if twice := fmtText(t, once, o); twice != once {
					t.Errorf("%s width %d: not idempotent", f, w)
				}
				a, b := parse(t, src), parse(t, once)
				if !ensure && !ir.Equal(a, b) {
					t.Errorf("%s width %d: tree changed", f, w)
				}
				if ensure && len(b.Roots) != len(a.Roots) && len(b.Roots) != len(a.Roots)+1 {
					t.Errorf("%s width %d: unexpected root count", f, w)
				}
			}
		}
	}
}

func FuzzFormat(f *testing.F) {
	for _, s := range []string{"", "(a)", "(a :b 1 (c))", "1 \"x\" true", "(a :b \"q\\\"\\n\")"} {
		f.Add(s, 20)
	}
	for _, p := range roundTripFiles(f) {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b), 40)
		}
	}
	f.Fuzz(func(t *testing.T, s string, width int) {
		tree, ds := syntax.Parse(ir.NewSource("f", []byte(s)))
		if len(ds) != 0 {
			return
		}
		if width < 1 || width > 300 {
			width = 80
		}
		o := format.Options{Width: width}
		once := format.Format(tree, o)
		tree2, ds2 := syntax.Parse(ir.NewSource("f", once))
		if len(ds2) != 0 {
			t.Fatalf("formatted output does not parse: %v\n%s", ds2, once)
		}
		if !ir.Equal(tree, tree2) {
			t.Fatalf("tree changed by formatting:\n%s", once)
		}
		if twice := format.Format(tree2, o); string(twice) != string(once) {
			t.Fatalf("not idempotent:\n%s\n---\n%s", once, twice)
		}
	})
}
