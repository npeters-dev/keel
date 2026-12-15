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
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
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
		{"fmt enum arg is fine", wrap(`(state :name m :type (Enum a b) :init (sym a)) (derived :name d (fmt "{}" m))`), ""},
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
	// a structure error does not hide the type errors elsewhere in the file:
	// one run shows both, and the result says it is partial
	tree, _ := syntax.Parse(ir.NewSource("t", []byte(`(App (state :name n :type Int :init "x") (Buton))`)))
	typed, ds := check.Check(tree, theme.Default())
	if typed == nil || !typed.Partial || codes(ds) != "E0201 E0101" {
		t.Errorf("typed=%v codes=%q", typed != nil, codes(ds))
	}
	// a clean file is not partial
	tree, _ = syntax.Parse(ir.NewSource("t", []byte(`(App (Text :text "x"))`)))
	if typed, ds := check.Check(tree, theme.Default()); typed == nil || typed.Partial || len(ds) != 0 {
		t.Errorf("clean file: partial=%v diagnostics=%v", typed != nil && typed.Partial, ds)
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
	for _, p := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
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
	// structure errors in some parts: the type pass must skip them, not trip
	for _, s := range []string{
		"(App (Buton))", "(For :each a :as t :key (field t id) (Text :text \"x\"))",
		"(App (state :name n :type Int :init \"x\") (derived :name d) (action :name a (a)) (Text :text d))",
		"(type :name T) (App (state :name t :type T :init (record)) (Text :text \"x\"))",
		"(App (VStack (For :each xs :as 5 (Text :text t))))", "(App (If :test true (then) (else)))",
		"(App (action :name a (param :name p) (set p 1)) (Button :label \"x\" :on-click (a)))",
	} {
		f.Add(s)
	}
	if b, err := os.ReadFile("../../eval/tasks/fix-errors/start.keel"); err == nil {
		f.Add(string(b))
	}
	// the tree may have parse errors too: Check must cope with whatever it gets
	f.Fuzz(func(t *testing.T, s string) {
		tree, _ := syntax.Parse(ir.NewSource("f", []byte(s)))
		_, ds := check.Check(tree, theme.Default())
		if len(ds) > diag.Limit {
			t.Fatalf("%d diagnostics exceed the cap", len(ds))
		}
	})
}

const ui = `(type :name Todo (Record :id Int :text Str :done Bool))
(App (state :name todos :type (List Todo) :init (list))
     (state :name n :type Int :init 0)
     (state :name s :type Str :init "")
     (state :name mode :type (Enum a b) :init (sym a))
     (derived :name open (where :in todos :as t (not (field t done))))
     (derived :name pick (match mode (case (sym a) todos) (case (sym b) open)))
     (derived :name size (count todos))
`

func uiApp(root string) string { return ui + root + ")" }

func TestUIRules(t *testing.T) {
	cases := []struct{ name, src, want string }{
		// clean
		{"text with tokens", uiApp(`(VStack :gap 4 :padding 6 (Text :text "x" :size 5 :weight (sym bold) :tone (sym muted)))`), ""},
		{"w with a step and with a keyword", uiApp(`(VStack :w 4 (Text :text "x" :w (sym full)))`), ""},
		{"handler is an action", uiApp(`(Button :label "go" :on-click (set n 1))`), ""},
		{"bind to state", uiApp(`(Input :label "i" :bind s)`), ""},
		{"for over state", uiApp(`(For :each todos :as t :key (field t id) (Checkbox :label (field t text) :bind (field t done)))`), ""},
		{"for over where of state", uiApp(`(For :each open :as t :key (field t id) (Checkbox :label "x" :bind (field t done)))`), ""},
		{"for over match of states and where", uiApp(`(For :each pick :as t :key (field t id) (Checkbox :label "x" :bind (field t done)))`), ""},
		{"for over derived by name, delete a row", uiApp(`(For :each open :as t :key (field t id) (IconButton :label "d" :icon (sym trash) :on-click (remove todos t)))`), ""},
		{"for directly in a branch", uiApp(`(VStack (If :test (= size 0) (then (Text :text "none")) (else (For :each todos :as t :key (field t id) (Text :text (field t text))))))`), ""},
		{"if as a for body", uiApp(`(For :each todos :as t :key (field t id) (If :test true (then (Text :text "x"))))`), "E0104"},
		{"for in a stack in an if", uiApp(`(If :test (= size 0) (then (Text :text "none")) (else (VStack (For :each todos :as t :key (field t id) (Text :text (field t text))))))`), ""},

		// tokens
		{"token key not in scale", uiApp(`(Text :text "x" :size 20)`), "E0301"},
		{"symbol token not in scale", uiApp(`(Text :text "x" :tone (sym mutd))`), "E0301"},
		{"symbol where int expected", uiApp(`(VStack :gap (sym wide) (Text :text "x"))`), "E0302"},
		{"int where symbol expected", uiApp(`(Text :text "x" :weight 700)`), "E0302"},
		{"bare name for a symbol", uiApp(`(Text :text "x" :tone muted)`), "E0302"},
		{"bare name that is not a key", uiApp(`(Text :text "x" :tone n)`), "E0207"},
		{"computed token", uiApp(`(VStack :gap (+ 1 2) (Text :text "x"))`), "E0207"},
		{"closed symbol set", uiApp(`(VStack :align (sym middle) (Text :text "x"))`), "E0206"},
		{"closed symbol set bare", uiApp(`(IconButton :label "d" :icon trash :on-click (set n 1))`), "E0302"},
		{"int range", uiApp(`(Heading :level 7 :text "x")`), "E0201"},
		{"int range dynamic", uiApp(`(Heading :level n :text "x")`), "E0207"},

		// values and handlers
		{"text must be Str", uiApp(`(Text :text n)`), "E0201"},
		{"handler must be an action", uiApp(`(Button :label "x" :on-click (+ n 1))`), "E0201"},
		{"handler literal", uiApp(`(Button :label "x" :on-click 5)`), "E0201"},
		{"if test must be Bool", uiApp(`(If :test n (then (Text :text "x")))`), "E0201"},
		{"const prop not literal", uiApp(`(HStack :wrap n (Text :text "x"))`), "E0207"},
		{"unknown name in prop", uiApp(`(Text :text nope)`), "E0202"},

		// bind
		{"bind type", uiApp(`(Input :label "i" :bind n)`), "E0201"},
		{"bind to derived", uiApp(`(Input :label "i" :bind size)`), "E0201 E0401"},
		{"bind outside for", uiApp(`(Checkbox :label "x" :bind (field t done))`), "E0202"},
		{"bind to the key field", uiApp(`(For :each todos :as t :key (field t id) (Checkbox :label "x" :bind (field t id)))`), "E0201 E0402"},
		{"bind through a nested list", uiApp(`(state :name cfg :type (Record :items (List Todo)) :init (record :items (list))) (VStack (For :each (field cfg items) :as t :key (field t id) (Checkbox :label "x" :bind (field t done))))`), "E0401"},
		{"untyped empty list as source", uiApp(`(For :each (list) :as t :key (field t id) (Text :text "x"))`), "E0208"},
		{"bind through count", uiApp(`(For :each size :as t :key (field t id) (Text :text "x"))`), "E0201"},
		{"set whole row", uiApp(`(For :each todos :as t :key (field t id) (Button :label "x" :on-click (set t t)))`), "E0401"},

		// for key
		{"key is not a field path", uiApp(`(For :each todos :as t :key t (Text :text "x"))`), "E0403"},
		{"key is an expression", uiApp(`(For :each todos :as t :key (+ 1 2) (Text :text "x"))`), "E0403"},
		{"key of another variable", uiApp(`(For :each todos :as t :key (field n id) (Text :text "x"))`), "E0403 E0203"},
		{"key field missing", uiApp(`(For :each todos :as t :key (field t nope) (Text :text "x"))`), "E0204"},
		{"key field has the wrong type", uiApp(`(For :each todos :as t :key (field t done) (Text :text "x"))`), "E0406"},
		{"for over a non list", uiApp(`(For :each n :as t :key (field t id) (Text :text "x"))`), "E0201"},
	}
	for _, c := range cases {
		_, ds := typeCheck(t, c.name, c.src)
		if got := codes(ds); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q\n  %v", c.name, got, c.want, ds)
		}
	}
}

func TestForSourcesAndDeps(t *testing.T) {
	typed, ds := typeCheck(t, "t", uiApp(`(VStack
	  (For :each pick :as t :key (field t id) (Text :text (field t text)))
	  (For :each (where :in todos :as x (not (field x done))) :as t :key (field t text) (Text :text "a"))
	  (For :each size :as t :key (field t id) (Text :text "b")))`))
	_ = ds // the last For is an error on purpose
	var got []check.ForSource
	var ids []int
	for id := range typed.ForSources {
		ids = append(ids, int(id))
	}
	sortInts(ids)
	for _, id := range ids {
		got = append(got, typed.ForSources[ir.NodeID(id)])
	}
	if len(got) != 3 {
		t.Fatalf("for sources = %+v", got)
	}
	if got[0].State != "todos" || got[0].Key != "id" {
		t.Errorf("pick: %+v", got[0])
	}
	if got[1].State != "todos" || got[1].Key != "text" {
		t.Errorf("inline where: %+v", got[1])
	}
	if got[2].State != "" || got[2].Reason == "" {
		t.Errorf("count: %+v", got[2])
	}
}

func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

func TestPropDepsAreRecordedPerRoot(t *testing.T) {
	typed, ds := typeCheck(t, "t", uiApp(`(VStack (Text :text (fmt "{} {}" s n)) (Button :label "x" :on-click (set n size)))`))
	if len(ds) != 0 {
		t.Fatal(ds)
	}
	var fmtDeps []string
	var handlerHasDeps bool
	typed.Tree.WalkAll(func(n *ir.Node) {
		if n.Kind == ir.List && n.Head == "fmt" {
			fmtDeps = typed.Deps[n.ID]
		}
		if n.Kind == ir.List && n.Head == "set" {
			_, handlerHasDeps = typed.Deps[n.ID]
		}
	})
	if strings.Join(fmtDeps, " ") != "n s" {
		t.Errorf("fmt deps = %v", fmtDeps)
	}
	if handlerHasDeps {
		t.Error("handlers read state at event time and have no reactive deps")
	}
}

// A declaration or node with a structure error is skipped by the type pass,
// and uses of a skipped declaration must not cascade into more errors.
func TestSkippedDeclarationsDoNotCascade(t *testing.T) {
	wrap := func(body string) string { return `(App ` + body + `)` }
	cases := []struct{ name, src, want string }{
		{"a state with an unknown prop is still a name",
			wrap(`(state :name n :type Int :init 0 :bogus 1) (derived :name d (+ n 1)) (Text :text (fmt "{}" d))`), "E0102"},
		{"a derived without an expression is still a name",
			wrap(`(derived :name d) (Text :text (fmt "{}" d))`), "E0105"},
		{"an action with an unknown prop can be called with any arguments",
			wrap(`(state :name n :type Int :init 0) (action :name a :bogus 1 (param :name p :type Int) (set n p)) (VStack (Button :label "x" :on-click (a)) (Button :label "y" :on-click (a 1 2)))`), "E0102"},
		{"a type with a structure error is still a name",
			`(type :name T :bogus 1 (Record :a Int)) ` + wrap(`(state :name t :type T :init (record :a 1)) (Text :text "x")`), "E0102"},
		{"a For without a key still binds its row",
			wrap(`(state :name xs :type (List (Record :id Int :name Str)) :init (list)) (VStack (For :each xs :as t (Text :text (field t name))))`), "E0103"},
		{"a For whose :as has a bad value does not break its body",
			wrap(`(state :name xs :type (List (Record :id Int :name Str)) :init (list)) (VStack (For :each xs :as 5 :key (field t id) (Text :text (field t name))))`), "E0104"},
		{"a valid sibling of a broken node is still checked",
			wrap(`(state :name n :type Int :init 0) (VStack (Buton :label "x") (Text :text n))`), "E0101 E0201"},
		{"an expression with an arity error is not also type checked",
			wrap(`(Text :text (+ 1))`), "E0105"},
		{"a state whose initial value has a structure error is not also checked",
			wrap(`(state :name n :type (Enum a b) :init (sym)) (Text :text "x")`), "E0105"},
		{"a skipped state does not hide an error in a good one",
			wrap(`(state :name n :type (Enum a b) :init (sym)) (state :name m :type Int :init "x") (Text :text "x")`), "E0105 E0201"},
		{"a node with an unknown prop still has its other props checked",
			wrap(`(state :name n :type Int :init 0) (VStack (Text :text n) (Text :text n :bogus 1))`), "E0201 E0201 E0102"},
		{"an error inside a prop value skips only that prop",
			wrap(`(state :name n :type Int :init 0) (VStack (Button :label (fmt) :on-click (set n "x")) (Text :text n))`), "E0105 E0201 E0201"},
	}
	for _, c := range cases {
		typed, ds := typeCheck(t, c.name, c.src)
		if typed == nil {
			t.Errorf("%s: no Typed", c.name)
		}
		if got := codes(ds); got != c.want {
			t.Errorf("%s:\n  got  %q\n  want %q\n  %v", c.name, got, c.want, ds)
		}
	}
}
