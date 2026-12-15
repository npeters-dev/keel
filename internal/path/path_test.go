package path_test

import (
	"errors"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/syntax"
)

func load(t *testing.T, file string) *ir.Tree {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	tree, ds := syntax.Parse(ir.NewSource(file, text))
	if len(ds) != 0 {
		t.Fatalf("%s: %v", file, ds)
	}
	return tree
}

func parse(t *testing.T, text string) *ir.Tree {
	t.Helper()
	tree, ds := syntax.Parse(ir.NewSource("t", []byte(text)))
	if len(ds) != 0 {
		t.Fatalf("%v", ds)
	}
	return tree
}

// allPaths maps every path to its node and fails on duplicates.
func allPaths(t *testing.T, tree *ir.Tree) map[string]ir.NodeID {
	t.Helper()
	out := map[string]ir.NodeID{}
	tree.WalkAll(func(n *ir.Node) {
		p := path.Of(tree, n.ID)
		if prev, dup := out[p]; dup {
			t.Errorf("path %q is shared by #%d and #%d", p, prev, n.ID)
		}
		out[p] = n.ID
	})
	return out
}

func TestRoundTripExamples(t *testing.T) {
	for _, f := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		tree := load(t, f)
		for p, id := range allPaths(t, tree) {
			got, err := path.Resolve(tree, p)
			if err != nil || got != id {
				t.Errorf("%s: Resolve(%q) = %d, %v; want %d", f, p, got, err, id)
			}
		}
	}
}

func TestTodoAddresses(t *testing.T) {
	tree := load(t, "../../examples/todo.keel")
	paths := allPaths(t, tree)
	want := []string{
		"type:Todo",
		"type:Todo/Record[0]",
		"type:Todo/Record[0]/:id",
		"App",
		"state:todos",
		"state:todos/:type/$0",
		"derived:visible/match[0]",
		"derived:visible/match[0]/$0",
		"derived:visible/match[0]/case[1]",
		"derived:visible/match[0]/case[1]/sym[0]",
		"derived:visible/match[0]/case[1]/where[0]/:in",
		"action:add-todo/when[0]",
		"App/VStack[0]",
		"App/VStack[0]/Heading[0]",
		"App/VStack[0]/HStack[1]/Button[1]",
		"App/VStack[0]/HStack[1]/Button[1]/:on-click",
		"App/VStack[0]/For[3]/HStack[0]/Checkbox[0]/:bind",
		"App/VStack[0]/For[3]/HStack[0]/IconButton[1]/:icon",
		"App/VStack[0]/If[4]/then[0]/Text[0]",
		"App/VStack[0]/If[4]/else[0]/Text[0]/:text/$1",
	}
	for _, p := range want {
		if _, ok := paths[p]; !ok {
			t.Errorf("no node has address %q", p)
		}
	}
	if t.Failed() {
		var all []string
		for p := range paths {
			all = append(all, p)
		}
		sort.Strings(all)
		t.Logf("addresses:\n%s", strings.Join(all, "\n"))
	}
}

func TestIDAnchors(t *testing.T) {
	tree := parse(t, `(App (VStack :id "form" (Text :text "a") (Button :id "go" :label "Go" :on-click (set n 1))))`)
	paths := allPaths(t, tree)
	for _, p := range []string{"App", "App/#form", "App/#form/Text[0]", "App/#form/#go", "App/#form/#go/:on-click"} {
		if _, ok := paths[p]; !ok {
			t.Errorf("missing %q", p)
		}
	}
	// a leading #id is a global shorthand
	want, _ := path.Resolve(tree, "App/#form/#go")
	if got, err := path.Resolve(tree, "#go"); err != nil || got != want {
		t.Errorf("#go = %d, %v; want %d", got, err, want)
	}
	if got, err := path.Resolve(tree, "#form/#go/:label"); err != nil || tree.Node(got).Text != "Go" {
		t.Errorf("#form/#go/:label = %d, %v", got, err)
	}
}

func TestUnnamedDeclarationFallsBackToIndex(t *testing.T) {
	tree := parse(t, `(App (state :type Int) (state :type Int) (Text :text "x"))`)
	for p, id := range allPaths(t, tree) {
		if got, err := path.Resolve(tree, p); err != nil || got != id {
			t.Errorf("Resolve(%q) = %d, %v; want %d", p, got, err, id)
		}
	}
	if _, err := path.Resolve(tree, "App/state[1]"); err != nil {
		t.Errorf("App/state[1]: %v", err)
	}
}

func TestNotFound(t *testing.T) {
	tree := load(t, "../../examples/counter.keel")
	_, err := path.Resolve(tree, "App/VStack[0]/Text[7]")
	var nf *path.NotFoundError
	if !errors.As(err, &nf) {
		t.Fatalf("err = %v", err)
	}
	if nf.Resolved != "App/VStack[0]" {
		t.Errorf("resolved = %q", nf.Resolved)
	}
	want := []string{"App/VStack[0]/:padding", "App/VStack[0]/:gap", "App/VStack[0]/Text[0]", "App/VStack[0]/Button[1]"}
	if strings.Join(nf.Candidates, " ") != strings.Join(want, " ") {
		t.Errorf("candidates = %v", nf.Candidates)
	}
	for _, bad := range []string{"", "Nope", "App/Text[0]", "App/VStack", "App/VStack[x]", "state:nope", "App/VStack[0]/$0", "#missing", "App/VStack[0]/Text[-1]"} {
		if _, err := path.Resolve(tree, bad); err == nil {
			t.Errorf("Resolve(%q) should fail", bad)
		}
	}
	_, err = path.Resolve(tree, "Nope")
	if !errors.As(err, &nf) || len(nf.Candidates) == 0 {
		t.Errorf("a miss at the top level should list the file's nodes: %+v", nf)
	}
}

func TestUIIndexCountsAllUISiblings(t *testing.T) {
	tree := parse(t, `(App (VStack (Text :text "a") (Button :label "b" :on-click (set n 1)) (Text :text "c")))`)
	third, err := path.Resolve(tree, "App/VStack[0]/Text[2]")
	if err != nil || tree.Node(third).Head != "Text" {
		t.Fatalf("Text[2] = %d, %v", third, err)
	}
	if _, err := path.Resolve(tree, "App/VStack[0]/Text[1]"); err == nil {
		t.Error("Text[1] is the Button; resolving it as Text must fail")
	}
}
