package theme_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/format"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
	"github.com/npeters-dev/keel/internal/theme"
)

func ik(n int64) schema.TokenKey  { return schema.IntKey(n) }
func sk(s string) schema.TokenKey { return schema.SymKey(s) }

// want is a tripwire for the default theme: the scales documented in
// docs/language/styles-and-themes.md. Changing the default theme must
// change this table on purpose.
var want = []struct {
	category string
	keys     []schema.TokenKey
	values   []string
}{
	{"space", []schema.TokenKey{ik(0), ik(1), ik(2), ik(3), ik(4), ik(5), ik(6), ik(7), ik(8), ik(9), ik(10), ik(11), ik(12)},
		[]string{"0", "0.25rem", "0.5rem", "0.75rem", "1rem", "1.25rem", "1.5rem", "2rem", "2.5rem", "3rem", "4rem", "5rem", "6rem"}},
	{"text", []schema.TokenKey{ik(1), ik(2), ik(3), ik(4), ik(5), ik(6), ik(7), ik(8), ik(9)},
		[]string{"0.75rem", "0.875rem", "1rem", "1.125rem", "1.25rem", "1.5rem", "1.875rem", "2.25rem", "3rem"}},
	{"radius", []schema.TokenKey{ik(0), ik(1), ik(2), ik(3), ik(4)},
		[]string{"0", "0.25rem", "0.5rem", "0.75rem", "9999px"}},
	{"elevation", []schema.TokenKey{ik(0), ik(1), ik(2), ik(3)},
		[]string{"none", "0 1px 2px rgb(0 0 0 / 0.08)", "0 4px 8px -2px rgb(0 0 0 / 0.12)", "0 12px 24px -6px rgb(0 0 0 / 0.18)"}},
	{"weight", []schema.TokenKey{sk("regular"), sk("medium"), sk("bold")}, []string{"400", "500", "700"}},
	{"extent", []schema.TokenKey{sk("full"), sk("fit")}, []string{"100%", "fit-content"}},
	{"color", []schema.TokenKey{sk("surface"), sk("surface-alt"), sk("text"), sk("muted"), sk("primary"), sk("on-primary"), sk("danger"), sk("on-danger"), sk("border"), sk("focus")},
		[]string{"#ffffff", "#f4f4f5", "#18181b", "#52525b", "#2563eb", "#ffffff", "#b91c1c", "#ffffff", "#85858e", "#2563eb"}},
	{"font", []schema.TokenKey{sk("body"), sk("mono")},
		[]string{`system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`, "ui-monospace, SFMono-Regular, Menlo, monospace"}},
}

func TestDefaultScales(t *testing.T) {
	d := theme.Default()
	if d.Name() != "default" || d.Extends() != "" || d.Contract() != nil {
		t.Errorf("name=%q extends=%q contract=%v", d.Name(), d.Extends(), d.Contract())
	}
	total := 0
	for _, w := range want {
		keys := d.Keys(w.category)
		if len(keys) != len(w.keys) {
			t.Errorf("%s: %d keys, want %d", w.category, len(keys), len(w.keys))
			continue
		}
		for i, k := range w.keys {
			if keys[i] != k {
				t.Errorf("%s: key %d = %v, want %v", w.category, i, keys[i], k)
			}
			if v, ok := d.Resolve(w.category, k); !ok || v != w.values[i] {
				t.Errorf("%s %s = %q (%v), want %q", w.category, k.Source(), v, ok, w.values[i])
			}
		}
		total += len(w.keys)
	}
	if got := len(d.Tokens()); got != total {
		t.Errorf("theme has %d tokens, the table lists %d", got, total)
	}
	if _, ok := d.Resolve("space", ik(99)); ok {
		t.Error("space 99 must not resolve")
	}
	if _, ok := d.Resolve("space", sk("primary")); ok {
		t.Error("a symbol key must not resolve in an Int category")
	}
}

func TestDefaultCoversEveryCategoryWithTheRightKeyForm(t *testing.T) {
	d := theme.Default()
	if m := d.MissingCategories(); len(m) != 0 {
		t.Fatalf("missing categories %v", m)
	}
	cats := d.Categories()
	for i, c := range schema.Categories() {
		if cats[i] != c.Name {
			t.Errorf("Categories()[%d] = %s, want schema order %s", i, cats[i], c.Name)
		}
		for _, k := range d.Keys(c.Name) {
			if k.Form() != c.Keys {
				t.Errorf("%s: key %s has form %s, want %s", c.Name, k.Source(), k.Form(), c.Keys)
			}
		}
	}
}

func TestDefaultFileIsCanonical(t *testing.T) {
	src := theme.DefaultSource()
	tree, ds := syntax.Parse(ir.NewSource("default.keel", src))
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	got := format.Format(tree, format.Options{Order: schema.CanonicalPropOrder, EnsureVersion: true})
	if string(got) != string(src) {
		t.Errorf("default.keel is not canonical; run: go run ./cmd/keel fmt -w internal/theme/default.keel")
	}
}

func TestCSSVars(t *testing.T) {
	vars := theme.Default().CSSVars()
	if len(vars) != len(theme.Default().Tokens()) {
		t.Fatalf("%d vars for %d tokens", len(vars), len(theme.Default().Tokens()))
	}
	if vars[0] != (theme.CSSVar{Name: "--space-0", Value: "0"}) {
		t.Errorf("first var = %+v", vars[0])
	}
	if last := vars[len(vars)-1]; last.Name != "--font-mono" {
		t.Errorf("last var = %+v", last)
	}
	seen := map[string]bool{}
	for _, v := range vars {
		if seen[v.Name] {
			t.Errorf("duplicate var %s", v.Name)
		}
		seen[v.Name] = true
		if !strings.HasPrefix(v.Name, "--") {
			t.Errorf("bad var name %s", v.Name)
		}
	}
	for _, name := range []string{"--space-4", "--text-5", "--color-primary", "--color-surface-alt", "--extent-full", "--weight-bold", "--elevation-1", "--radius-2", "--font-body"} {
		if !seen[name] {
			t.Errorf("missing %s", name)
		}
	}
	if theme.CSSVarName("color", sk("on-primary")) != "--color-on-primary" || theme.CSSVarName("space", ik(4)) != "--space-4" {
		t.Error("CSSVarName")
	}
}

// Every token the examples use must exist in the default theme. The type
// checker reports this as E0301 in step 4; this is the early tripwire.
func TestExampleTokensExistInTheDefaultTheme(t *testing.T) {
	d := theme.Default()
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		tree, ds := syntax.Parse(ir.NewSource(f, text))
		if len(ds) != 0 {
			t.Fatal(ds)
		}
		tree.WalkAll(func(n *ir.Node) {
			k, ok := schema.Lookup(n.Head)
			if !ok || n.Kind != ir.List {
				return
			}
			for _, p := range n.Props {
				pd, ok := k.Prop(p.Key)
				tok, isTok := pd.Type.(schema.Token)
				if !ok || !isTok {
					continue
				}
				v := tree.Node(p.Value)
				var key schema.TokenKey
				switch {
				case v.Kind == ir.Int:
					key = ik(v.Int)
				case v.Kind == ir.List && v.Head == "sym":
					key = sk(tree.Node(v.Children[0]).Text)
				default:
					continue
				}
				found := false
				for _, c := range tok.Categories {
					if _, ok := d.Resolve(c, key); ok {
						found = true
					}
				}
				if !found {
					t.Errorf("%s: :%s %s is in none of %v", f, p.Key, key.Source(), tok.Categories)
				}
			}
		})
	}
}

func parseTheme(text string) (*theme.Theme, []diag.Diagnostic) {
	return theme.Parse(ir.NewSource("t.keel", []byte(text)))
}

func codes(ds []diag.Diagnostic) string {
	var c []string
	for _, d := range ds {
		c = append(c, d.Code)
	}
	return strings.Join(c, " ")
}

func TestParseErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"parse error", `(theme :name x`, "E0004"},
		{"no theme", `(keel :version 1)`, "E0108"},
		{"empty file", ``, "E0108"},
		{"two themes", `(theme :name a) (theme :name b)`, "E0108"},
		{"app in theme file", `(theme :name a) (App (Text :text "x"))`, "E0108"},
		{"keel not first", `(theme :name a) (keel :version 1)`, "E0108"},
		{"missing name", `(theme (token :category space :key 1 :value "1"))`, "E0103"},
		{"unknown category", `(theme :name a (token :category colour :key (sym p) :value "red"))`, "E0104"},
		{"unknown prop", `(theme :name a (token :category space :key 1 :value "1" :extra 2))`, "E0102"},
		{"sym key in int category", `(theme :name a (token :category space :key (sym wide) :value "1"))`, "E0302"},
		{"int key in sym category", `(theme :name a (token :category color :key 4 :value "#000"))`, "E0302"},
		{"computed key", `(theme :name a (token :category space :key (+ 1 2) :value "1"))`, "E0207"},
		{"ident key", `(theme :name a (token :category space :key four :value "1"))`, "E0207"},
		{"non string value", `(theme :name a (token :category space :key 1 :value 5))`, "E0207"},
		{"computed value", `(theme :name a (token :category space :key 1 :value (fmt "x")))`, "E0207"},
		{"declaration injection", `(theme :name a (token :category space :key 1 :value "1rem; color: red"))`, "E0311"},
		{"brace injection", `(theme :name a (token :category space :key 1 :value "1rem}"))`, "E0311"},
		{"empty value", `(theme :name a (token :category space :key 1 :value "  "))`, "E0311"},
		{"duplicate key", `(theme :name a (token :category space :key 1 :value "1") (token :category space :key 1 :value "2"))`, "E0110"},
	}
	for _, c := range cases {
		th, ds := parseTheme(c.src)
		if th != nil {
			t.Errorf("%s: theme should be nil", c.name)
		}
		if codes(ds) != c.want {
			t.Errorf("%s: codes = %q, want %q (%v)", c.name, codes(ds), c.want, ds)
		}
	}
}

func TestParseAcceptsAnEmptyOrExtendingTheme(t *testing.T) {
	th, ds := parseTheme(`(keel :version 1) (theme :name brand :extends default (token :category color :key (sym primary) :value "#7c3aed"))`)
	if len(ds) != 0 || th == nil {
		t.Fatal(ds)
	}
	if th.Name() != "brand" || th.Extends() != "default" {
		t.Errorf("name=%q extends=%q", th.Name(), th.Extends())
	}
	if v, ok := th.Resolve("color", sk("primary")); !ok || v != "#7c3aed" {
		t.Errorf("primary = %q", v)
	}
	if got := th.MissingCategories(); len(got) != 7 {
		t.Errorf("an extending theme is partial: missing %v", got)
	}
	if _, ds := parseTheme(`(theme :name empty)`); len(ds) != 0 {
		t.Errorf("an empty theme is valid: %v", ds)
	}
}

func TestBadTokensGolden(t *testing.T) {
	text, err := os.ReadFile("../../testdata/theme/bad-tokens.keel")
	if err != nil {
		t.Fatal(err)
	}
	th, ds := theme.Parse(ir.NewSource("bad-tokens.keel", text))
	if th != nil {
		t.Error("theme should be nil")
	}
	b, err := json.MarshalIndent(ds, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	testutil.Golden(t, "../../testdata/theme/bad-tokens.golden.json", append(b, '\n'))
}

func TestEveryErrorCarriesAPath(t *testing.T) {
	_, ds := parseTheme(`(theme :name a (token :category space :key (sym wide) :value "1"))`)
	if len(ds) != 1 || ds[0].Path == "" {
		t.Errorf("%+v", ds)
	}
}
