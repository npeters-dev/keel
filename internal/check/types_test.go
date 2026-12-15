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
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
	"github.com/npeters-dev/keel/internal/theme"
)

// typeCheck parses text and runs the full check (structure, then types)
// against the default theme.
func typeCheck(t testing.TB, name, text string) (*check.Typed, []diag.Diagnostic) {
	t.Helper()
	tree, ds := syntax.Parse(ir.NewSource(name, []byte(text)))
	if len(ds) != 0 {
		t.Fatalf("%s does not parse: %v", name, ds)
	}
	typed, ds := check.Check(tree, theme.Default())
	return typed, ds
}

func TestTypeGoldens(t *testing.T) {
	for _, f := range testutil.Glob(t, "../../testdata/types/*.keel") {
		name := strings.TrimSuffix(filepath.Base(f), ".keel")
		t.Run(name, func(t *testing.T) {
			text, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			_, ds := typeCheck(t, f, string(text))
			if len(ds) == 0 {
				t.Fatal("expected diagnostics")
			}
			b, err := json.MarshalIndent(ds, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			testutil.Golden(t, "../../testdata/types/"+name+".golden.json", append(b, '\n'))
		})
	}
}

func TestExamplesTypeCheckClean(t *testing.T) {
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel"} {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		typed, ds := typeCheck(t, f, string(text))
		if len(ds) != 0 || typed == nil {
			t.Errorf("%s: %s\n%v", f, codes(ds), ds)
		}
	}
}

// wrap puts declarations into a minimal valid App.
func wrap(decls string) string {
	return "(App " + decls + ` (Text :text "x"))`
}

func TestTypeRules(t *testing.T) {
	const todo = `(type :name Todo (Record :id Int :text Str :done Bool)) `
	cases := []struct{ name, src, want string }{
		// clean programs
		{"state and derived", wrap(`(state :name n :type Int :init 0) (derived :name d (+ n 1))`), ""},
		{"fmt", wrap(`(state :name n :type Int :init 0) (derived :name d (fmt "{} of {}" n "x"))`), ""},
		{"list literal", wrap(`(state :name xs :type (List Int) :init (list 1 2 3))`), ""},
		{"empty list with type", wrap(`(state :name xs :type (List Int) :init (list))`), ""},
		{"record state", todo + wrap(`(state :name t :type Todo :init (record :id 1 :text "x" :done false))`), ""},
		{"nested list of lists", wrap(`(state :name xs :type (List (List Int)) :init (list (list 1) (list)))`), ""},
		{"enum match", wrap(`(state :name f :type (Enum a b) :init (sym a)) (derived :name d (match f (case (sym a) 1) (case (sym b) 2)))`), ""},
		{"if value", wrap(`(state :name n :type Int :init 0) (derived :name d (if (= n 0) "zero" "more"))`), ""},
		{"derived forward reference", wrap(`(derived :name a (+ b 1)) (derived :name b 2)`), ""},
		{"action with params", todo + wrap(`(state :name ts :type (List Todo) :init (list)) (action :name del (param :name t :type Todo) (remove ts t))`), ""},
		{"action calls action", wrap(`(state :name n :type Int :init 0) (action :name a (set n 1)) (action :name b (do (a) (a)))`), ""},
		{"where binder", todo + wrap(`(state :name ts :type (List Todo) :init (list)) (derived :name open (count (where :in ts :as t (not (field t done)))))`), ""},
		{"equality of records", todo + wrap(`(state :name a :type Todo :init (record :id 1 :text "" :done false)) (derived :name d (= a a))`), ""},
		{"type alias", wrap(`(state :name xs :type (List Int) :init (list))`), ""},
		{"next-id and push", todo + wrap(`(state :name ts :type (List Todo) :init (list)) (action :name add (push ts (record :id (next-id ts) :text "x" :done false)))`), ""},

		// errors
		{"int init is a string", wrap(`(state :name n :type Int :init "x")`), "E0201"},
		{"add int and str", wrap(`(state :name n :type Int :init 0) (derived :name d (+ n "a"))`), "E0201"},
		{"if branches differ", wrap(`(derived :name d (if true 1 "a"))`), "E0201"},
		{"if test not bool", wrap(`(derived :name d (if 1 1 2))`), "E0201"},
		{"derived is an action", wrap(`(state :name n :type Int :init 0) (derived :name d (set n 1))`), "E0201"},
		{"action body is a value", wrap(`(state :name n :type Int :init 0) (action :name a (+ n 1))`), "E0201"},
		{"compare different types", wrap(`(derived :name d (= 1 "a"))`), "E0201"},
		{"compare actions", wrap(`(state :name n :type Int :init 0) (action :name a (set n 1)) (derived :name d (= (a) (a)))`), "E0201"},
		{"count of non list", wrap(`(derived :name d (count 5))`), "E0201"},
		{"action used as a value", wrap(`(state :name n :type Int :init 0) (action :name a (set n 1)) (derived :name d a)`), "E0201"},
		{"list item type", wrap(`(state :name xs :type (List Int) :init (list 1 "two"))`), "E0201"},
		{"unknown name", wrap(`(derived :name d (+ nope 1))`), "E0202"},
		{"unknown type", wrap(`(state :name n :type Strr :init "")`), "E0202"},
		{"field of int", wrap(`(state :name n :type Int :init 0) (derived :name d (field n id))`), "E0203"},
		{"unknown field", todo + wrap(`(state :name t :type Todo :init (record :id 1 :text "" :done false)) (derived :name d (field t nope))`), "E0204"},
		{"record extra field", todo + wrap(`(state :name t :type Todo :init (record :id 1 :text "" :done false :x 1))`), "E0204"},
		{"match missing variant", wrap(`(state :name f :type (Enum a b) :init (sym a)) (derived :name d (match f (case (sym a) 1)))`), "E0205"},
		{"match unknown variant", wrap(`(state :name f :type (Enum a b) :init (sym a)) (derived :name d (match f (case (sym a) 1) (case (sym c) 2) (case (sym b) 3)))`), "E0206"},
		{"sym not in enum", wrap(`(state :name f :type (Enum a b) :init (sym z))`), "E0206"},
		{"match duplicate case", wrap(`(state :name f :type (Enum a b) :init (sym a)) (derived :name d (match f (case (sym a) 1) (case (sym a) 2) (case (sym b) 3)))`), "E0215"},
		{"match on int", wrap(`(state :name n :type Int :init 0) (derived :name d (match n (case (sym a) 1)))`), "E0201"},
		{"init not constant", wrap(`(state :name n :type Int :init (+ 1 2))`), "E0207"},
		{"init refers to state", wrap(`(state :name a :type Int :init 0) (state :name b :type Int :init a)`), "E0207"},
		{"empty list without type", wrap(`(derived :name d (list))`), "E0208"},
		{"sym without type", wrap(`(derived :name d (sym x))`), "E0208"},
		{"record without type", wrap(`(derived :name d (record :a 1))`), "E0208"},
		{"fmt too few args", wrap(`(state :name n :type Int :init 0) (derived :name d (fmt "{} {}" n))`), "E0210"},
		{"fmt too many args", wrap(`(state :name n :type Int :init 0) (derived :name d (fmt "x" n))`), "E0210"},
		{"fmt list arg", wrap(`(state :name xs :type (List Int) :init (list)) (derived :name d (fmt "{}" xs))`), "E0211"},
		{"call with too few args", todo + wrap(`(action :name a (param :name t :type Todo) (set t t)) (action :name b (a))`), "E0401 E0212"},
		{"record missing field", todo + wrap(`(state :name t :type Todo :init (record :id 1))`), "E0213"},
		{"set a derived", wrap(`(state :name n :type Int :init 0) (derived :name d (+ n 1)) (action :name a (set d 1))`), "E0401"},
		{"set a parameter", wrap(`(action :name a (param :name p :type Int) (set p 1))`), "E0401"},
		{"set a where binder", wrap(`(state :name xs :type (List Int) :init (list)) (derived :name d (count (where :in xs :as x (= x 1)))) (action :name a (set (count xs) 1))`), "E0401"},
		{"set a non path", wrap(`(state :name n :type Int :init 0) (action :name a (set (+ n 1) 2))`), "E0401"},
		{"derived cycle", wrap(`(derived :name a (+ b 1)) (derived :name b (+ a 1))`), "E0404"},
		{"derived self cycle", wrap(`(derived :name a (+ a 1))`), "E0404"},
		{"action cycle", wrap(`(action :name a (b)) (action :name b (a))`), "E0405"},
		{"action self cycle", wrap(`(action :name a (a))`), "E0405"},
		{"next-id on ints", wrap(`(state :name xs :type (List Int) :init (list)) (derived :name d (next-id xs))`), "E0406"},
		{"remove without id", `(type :name Tag (Record :name Str)) ` + wrap(`(state :name ts :type (List Tag) :init (list)) (action :name a (param :name t :type Tag) (remove ts t))`), "E0406"},
	}
	for _, c := range cases {
		_, ds := typeCheck(t, c.name, c.src)
		if got := codes(ds); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q\n  %v", c.name, got, c.want, ds)
		}
	}
}

func TestStagedChecking(t *testing.T) {
	// a structure error hides type errors: no cascade of both kinds
	tree, _ := syntax.Parse(ir.NewSource("t", []byte(`(App (state :name n :type Int :init "x") (Buton))`)))
	typed, ds := check.Check(tree, theme.Default())
	if typed != nil || codes(ds) != "E0101" {
		t.Errorf("typed=%v codes=%q", typed != nil, codes(ds))
	}
}

func TestTypedSideTables(t *testing.T) {
	src := `(type :name Todo (Record :id Int :done Bool))
(App
  (state :name todos :type (List Todo) :init (list))
  (state :name n :type Int :init 0)
  (derived :name a (+ b n))
  (derived :name b (count todos))
  (action :name go (set n 1))
  (Text :text "x"))`
	typed, ds := typeCheck(t, "t", src)
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	// dependencies come first in the derived order
	if got := strings.Join(typed.DerivedOrder, " "); got != "b a" {
		t.Errorf("DerivedOrder = %q", got)
	}
	// every expression node has a type; refs are resolved
	var sawRef bool
	typed.Tree.WalkAll(func(n *ir.Node) {
		if n.Kind == ir.Ident {
			if r, ok := typed.Refs[n.ID]; ok && r.Name == "todos" && r.Kind == check.RefState {
				sawRef = true
			}
		}
	})
	if !sawRef {
		t.Error("the reference to todos was not recorded")
	}
	// deps of derived a: direct reads only
	for id, deps := range typed.Deps {
		if n := typed.Tree.Node(id); n.Kind == ir.List && n.Head == "+" {
			if strings.Join(deps, " ") != "b n" {
				t.Errorf("deps of a = %v", deps)
			}
		}
	}
}

func TestEverySchemaRuleHasAnImplementation(t *testing.T) {
	if missing := check.MissingRules(); len(missing) != 0 {
		t.Errorf("schema hooks without an implementation: %v", missing)
	}
}

func FuzzCheck(f *testing.F) {
	for _, p := range []string{"../../examples/counter.keel", "../../examples/todo.keel"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	for _, p := range testutil.Glob(f, "../../testdata/types/*.keel") {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Add(`(App (derived :name a (+ a 1)) (Text :text "x"))`)
	f.Fuzz(func(t *testing.T, s string) {
		tree, _ := syntax.Parse(ir.NewSource("f", []byte(s)))
		_, ds := check.Check(tree, theme.Default())
		if len(ds) > diag.Limit {
			t.Fatalf("%d diagnostics exceed the cap", len(ds))
		}
	})
}
