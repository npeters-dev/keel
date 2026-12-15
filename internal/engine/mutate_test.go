package engine_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

const (
	button = "App/VStack[0]/Button[1]"
	text   = "App/VStack[0]/Text[0]"
	vstack = "App/VStack[0]"
)

func TestPatchReplacesAValueAndReprintsTheFile(t *testing.T) {
	p, dir := counter(t)
	before := call(t, p, "check", nil).(*engine.CheckResult).SourceHash
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"Add one"`, "ifHash": before}))
	if !m.OK || !m.Applied || m.NewHash == "" || m.NewHash == before || m.SourceHash != before {
		t.Fatalf("%+v", m)
	}
	if got := readFile(t, dir, "counter.keel"); !strings.Contains(got, `:label "Add one"`) || strings.Contains(got, "Increment") {
		t.Errorf("file:\n%s", got)
	}
	if len(m.Outline) == 0 || m.Outline[0].Path != button {
		t.Errorf("outline %+v", m.Outline)
	}
	after := call(t, p, "check", nil).(*engine.CheckResult)
	if after.SourceHash != m.NewHash {
		t.Errorf("newHash %s is not the hash of the file on disk %s", m.NewHash, after.SourceHash)
	}
}

func TestPatchFormattingIsCanonical(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": `(App   :title "x"
   (state :name n :type Int :init 0)   (Text :text "a"))`})
	call(t, p, "patch", map[string]any{"path": "App/Text[0]", "form": `(Text   :text   "b"   :size 5)`})
	want := "(keel :version 1)\n\n(App :title \"x\" (state :name n :type Int :init 0) (Text :text \"b\" :size 5))\n"
	if got := readFile(t, dir, "app.keel"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestPatchAddsAndReplacesProps(t *testing.T) {
	p, dir := counter(t)
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:disabled", "form": `(> count 9)`}))
	if !m.Applied || !strings.Contains(readFile(t, dir, "counter.keel"), `:disabled (> count 9)`) {
		t.Fatalf("%+v\n%s", m, readFile(t, dir, "counter.keel"))
	}
	// the node is now addressable
	if r := call(t, p, "inspect", map[string]any{"path": button + "/:disabled"}).(*engine.InspectResult); r.Source != "(> count 9)" {
		t.Errorf("%+v", r)
	}
	// replacing it again is a plain patch
	call(t, p, "patch", map[string]any{"path": button + "/:disabled", "form": `(> count 99)`})
	if got := readFile(t, dir, "counter.keel"); !strings.Contains(got, "(> count 99)") || strings.Count(got, ":disabled") != 1 {
		t.Errorf("file:\n%s", got)
	}
	// a prop that makes the file invalid is rejected, even when it is new
	rej := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:bogus", "form": `1`}))
	if rej.OK || rej.Applied || codes(rej.Diagnostics)[0] != "E0102" || rej.DiagnosticsOf != "result" {
		t.Errorf("%+v", rej)
	}
}

func TestRejectedMutationWritesNothing(t *testing.T) {
	p, dir := counter(t)
	orig := readFile(t, dir, "counter.keel")
	// a type error: the label must be a Str
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `42`}))
	if m.OK || m.Applied || m.NewHash != "" || len(m.Diagnostics) == 0 || m.Diagnostics[0].Path == "" {
		t.Errorf("%+v", m)
	}
	if readFile(t, dir, "counter.keel") != orig {
		t.Error("the file changed although the mutation was rejected")
	}
	assertNoTempFiles(t, dir)
}

func TestMutationsFixExistingErrors(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": `(App (state :name n :type Int :init 0) (VStack (Buton :label "x" :on-click (set n 1))))`})
	if r := call(t, p, "check", nil).(*engine.CheckResult); r.OK {
		t.Fatal("the fixture should have an error")
	}
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": "App/VStack[0]/Buton[0]", "form": `(Button :label "x" :on-click (set n 1))`}))
	if !m.OK || !m.Applied {
		t.Fatalf("a patch that fixes the file must apply: %+v", m)
	}
	if !strings.Contains(readFile(t, dir, "app.keel"), "(Button :label") {
		t.Error("not written")
	}
	// ... while a patch that leaves another error is rejected
	p, _ = project(t, map[string]string{"app.keel": `(App (VStack (Buton :label "x" :on-click (set n 1)) (Text :text "t")))`})
	m = mustMutation(t, call(t, p, "patch", map[string]any{"path": "App/VStack[0]/Text[0]", "form": `(Text :text "u")`}))
	if m.OK || m.Applied {
		t.Errorf("another error remains: %+v", m)
	}
}

func TestFileWithParseErrorsIsNotEdited(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": `(App (Text :text "x")`})
	m := mustMutation(t, call(t, p, "insert", map[string]any{"parent": "App", "form": `(Text :text "y")`}))
	if m.OK || m.Applied || m.DiagnosticsOf != "disk" || m.Diagnostics[0].Code != "E0004" {
		t.Errorf("%+v", m)
	}
	if readFile(t, dir, "app.keel") != `(App (Text :text "x")` {
		t.Error("file changed")
	}
}

func TestStaleIfHash(t *testing.T) {
	p, dir := counter(t)
	h := call(t, p, "check", nil).(*engine.CheckResult).SourceHash
	call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"A"`})
	for _, op := range []struct {
		name string
		in   map[string]any
	}{
		{"patch", map[string]any{"path": button + "/:label", "form": `"B"`}},
		{"insert", map[string]any{"parent": vstack, "form": `(Text :text "B")`}},
		{"remove", map[string]any{"path": text}},
		{"move", map[string]any{"path": text, "to": vstack}},
		{"write", map[string]any{"file": "counter.keel", "source": "(App)"}},
	} {
		op.in["ifHash"] = h
		e := callErr(t, p, op.name, op.in)
		d, _ := e.Detail.(map[string]string)
		if e.Code != engine.CodeStale || d["currentHash"] == "" || d["currentHash"] == h {
			t.Errorf("%s: %v %v", op.name, e, e.Detail)
		}
	}
	if !strings.Contains(readFile(t, dir, "counter.keel"), `:label "A"`) {
		t.Error("a stale mutation changed the file")
	}
}

func TestPatchErrors(t *testing.T) {
	p, _ := counter(t)
	if e := callErr(t, p, "patch", map[string]any{"path": "App/Nope[0]", "form": `(Text :text "x")`}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "patch", map[string]any{"path": "", "form": `(Text :text "x")`}); e.Code != engine.CodeInput {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "patch", map[string]any{"path": text, "form": `(Text :text "x") (Text :text "y")`}); e.Code != engine.CodeInput ||
		!strings.Contains(e.Message, "exactly one node") {
		t.Errorf("two nodes: %v", e)
	}
	if e := callErr(t, p, "patch", map[string]any{"path": text, "form": ``}); e.Code != engine.CodeInput {
		t.Errorf("empty form: %v", e)
	}
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": text, "form": `(Text :text "x"`}))
	if m.OK || m.DiagnosticsOf != "input" || m.Diagnostics[0].Code != "E0004" {
		t.Errorf("form that does not parse: %+v", m)
	}
	// a prop path under a missing parent is a missing node, not a new prop
	if e := callErr(t, p, "patch", map[string]any{"path": "App/Nope[0]/:size", "form": `1`}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
}

func TestNoChangeIsNotApplied(t *testing.T) {
	p, _ := counter(t)
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"Increment"`}))
	if !m.OK || m.Applied || m.NewHash != m.SourceHash {
		t.Errorf("%+v", m)
	}
}

func TestDryRun(t *testing.T) {
	p, dir := counter(t)
	orig := readFile(t, dir, "counter.keel")
	m := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"Z"`, "dryRun": true}))
	if !m.OK || m.Applied || m.NewHash == "" || !strings.Contains(m.Source, `:label "Z"`) || len(m.Outline) == 0 {
		t.Errorf("%+v", m)
	}
	if readFile(t, dir, "counter.keel") != orig {
		t.Error("dry run wrote")
	}
	// the would-be hash is the hash a real run produces
	real := mustMutation(t, call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"Z"`}))
	if real.NewHash != m.NewHash {
		t.Errorf("dry run hash %s, real %s", m.NewHash, real.NewHash)
	}
}

func TestInsert(t *testing.T) {
	order := func(dir string) []string {
		var kinds []string
		for _, l := range strings.Split(readFile(t, dir, "counter.keel"), "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "(Text") || strings.HasPrefix(l, "(Button") || strings.HasPrefix(l, "(Heading") {
				kinds = append(kinds, l[1:strings.IndexAny(l, " )")]+":"+between(l))
			}
		}
		return kinds
	}
	cases := []struct {
		pos  string
		want string
	}{
		{"first", "Heading:new Text:Count: {} Button:Increment"},
		{"last", "Text:Count: {} Button:Increment Heading:new"},
		{"", "Text:Count: {} Button:Increment Heading:new"},
		{"before:" + button, "Text:Count: {} Heading:new Button:Increment"},
		{"after:" + text, "Text:Count: {} Heading:new Button:Increment"},
		{"after:" + button, "Text:Count: {} Button:Increment Heading:new"},
		{"before:" + text, "Heading:new Text:Count: {} Button:Increment"},
	}
	for _, c := range cases {
		t.Run(c.pos, func(t *testing.T) {
			p, dir := counter(t)
			in := map[string]any{"parent": vstack, "form": `(Heading :text "new" :level 2)`}
			if c.pos != "" {
				in["position"] = c.pos
			}
			m := mustMutation(t, call(t, p, "insert", in))
			if !m.Applied {
				t.Fatalf("%+v", m)
			}
			if got := strings.Join(order(dir), " "); got != c.want {
				t.Errorf("got %s want %s", got, c.want)
			}
		})
	}
}

func between(l string) string {
	i := strings.Index(l, `"`)
	j := strings.Index(l[i+1:], `"`)
	return l[i+1 : i+1+j]
}

func TestInsertErrors(t *testing.T) {
	p, _ := counter(t)
	for name, in := range map[string]map[string]any{
		"bad position":       {"parent": vstack, "form": `(Text :text "x")`, "position": "middle"},
		"anchor not a child": {"parent": vstack, "form": `(Text :text "x")`, "position": "before:App/VStack[0]/Text[0]/:text"},
		"parent is an atom":  {"parent": "state:count/:init", "form": `(Text :text "x")`},
	} {
		if e := callErr(t, p, "insert", in); e.Code != engine.CodeInput {
			t.Errorf("%s: %v", name, e)
		}
	}
	if e := callErr(t, p, "insert", map[string]any{"parent": "App/Nope[0]", "form": `(Text :text "x")`}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
	e := callErr(t, p, "insert", map[string]any{"parent": vstack, "position": "after:Button[1]", "form": `(Text :text "x")`})
	cands, _ := e.Detail.(map[string]any)["candidates"].([]string)
	if e.Code != engine.CodeNoNode || !strings.Contains(e.Message, "absolute") || len(cands) != 2 || cands[1] != button {
		t.Errorf("a relative position path must explain itself and list the parent's children: %v %v", e, e.Detail)
	}
	m := mustMutation(t, call(t, p, "insert", map[string]any{"parent": vstack, "form": `(Bogus)`}))
	if m.OK || m.Applied || m.Diagnostics[0].Code != "E0101" {
		t.Errorf("%+v", m)
	}
}

func TestInsertAtFileLevel(t *testing.T) {
	p, dir := counter(t)
	m := mustMutation(t, call(t, p, "insert", map[string]any{"parent": "", "position": "after:keel", "form": `(type :name Item (Record :id Int))`}))
	if !m.Applied {
		t.Fatalf("%+v", m)
	}
	got := readFile(t, dir, "counter.keel")
	if strings.Index(got, "(App") < strings.Index(got, "(type") || strings.Index(got, "(keel") > strings.Index(got, "(type") {
		t.Errorf("file:\n%s", got)
	}
}

func TestRemove(t *testing.T) {
	p, dir := counter(t)
	m := mustMutation(t, call(t, p, "remove", map[string]any{"path": text}))
	if !m.Applied || strings.Contains(readFile(t, dir, "counter.keel"), "(Text") {
		t.Fatalf("%+v\n%s", m, readFile(t, dir, "counter.keel"))
	}
	if len(m.Outline) == 0 || m.Outline[0].Path != vstack {
		t.Errorf("the outline of a removal shows the parent: %+v", m.Outline)
	}
	// a prop
	m = mustMutation(t, call(t, p, "remove", map[string]any{"path": vstack + "/:gap"}))
	if !m.Applied || strings.Contains(readFile(t, dir, "counter.keel"), ":gap") {
		t.Errorf("%+v", m)
	}
	// removing a state that is still used is rejected
	m = mustMutation(t, call(t, p, "remove", map[string]any{"path": "state:count"}))
	if m.OK || m.Applied {
		t.Errorf("%+v", m)
	}
	if !strings.Contains(readFile(t, dir, "counter.keel"), "state :name count") {
		t.Error("state was removed")
	}
	if e := callErr(t, p, "remove", map[string]any{"path": "App/Nope"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
}

func TestMove(t *testing.T) {
	p, dir := counter(t)
	m := mustMutation(t, call(t, p, "move", map[string]any{"path": button, "to": vstack, "position": "first"}))
	if !m.Applied {
		t.Fatalf("%+v", m)
	}
	got := readFile(t, dir, "counter.keel")
	if strings.Index(got, "(Button") > strings.Index(got, "(Text") {
		t.Errorf("not moved:\n%s", got)
	}
	// anchors are resolved before the node leaves its place
	m = mustMutation(t, call(t, p, "move", map[string]any{"path": "App/VStack[0]/Button[0]", "to": vstack, "position": "after:App/VStack[0]/Text[1]"}))
	if !m.Applied || strings.Index(readFile(t, dir, "counter.keel"), "(Button") < strings.Index(readFile(t, dir, "counter.keel"), "(Text") {
		t.Errorf("%+v", m)
	}
	// into another parent
	p, dir = project(t, map[string]string{"a.keel": `(App (VStack (Text :text "a") (HStack (Text :text "b"))))`})
	m = mustMutation(t, call(t, p, "move", map[string]any{"path": "App/VStack[0]/Text[0]", "to": "App/VStack[0]/HStack[1]"}))
	if !m.Applied || !strings.Contains(readFile(t, dir, "a.keel"), `(HStack (Text :text "b") (Text :text "a"))`) {
		t.Errorf("%+v\n%s", m, readFile(t, dir, "a.keel"))
	}
}

func TestMoveErrors(t *testing.T) {
	p, _ := project(t, map[string]string{"a.keel": `(App (VStack (Text :text "a") (HStack (Text :text "b"))))`})
	for name, in := range map[string]map[string]any{
		"into itself":          {"path": "App/VStack[0]", "to": "App/VStack[0]"},
		"into a descendant":    {"path": "App/VStack[0]", "to": "App/VStack[0]/HStack[1]"},
		"a prop":               {"path": "App/VStack[0]/Text[0]/:text", "to": "App/VStack[0]"},
		"anchor is the moved":  {"path": "App/VStack[0]/Text[0]", "to": "App/VStack[0]", "position": "before:App/VStack[0]/Text[0]"},
		"anchor not a sibling": {"path": "App/VStack[0]/Text[0]", "to": "App/VStack[0]", "position": "after:App"},
	} {
		if e := callErr(t, p, "move", in); e.Code != engine.CodeInput {
			t.Errorf("%s: %v", name, e)
		}
	}
	if e := callErr(t, p, "move", map[string]any{"path": "App/Nope", "to": "App"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "move", map[string]any{"path": "App/VStack[0]/Text[0]", "to": "App/Nope"}); e.Code != engine.CodeNoNode {
		t.Errorf("%v", e)
	}
}

func TestWrite(t *testing.T) {
	p, dir := project(t, nil)
	src := `(App   (Text :text "hi"))`
	m := mustMutation(t, call(t, p, "write", map[string]any{"file": "new.keel", "source": src}))
	if !m.OK || !m.Applied || m.SourceHash != "" || m.NewHash == "" {
		t.Fatalf("%+v", m)
	}
	if got := readFile(t, dir, "new.keel"); got != "(keel :version 1)\n\n(App (Text :text \"hi\"))\n" {
		t.Errorf("file:\n%s", got)
	}
	// replacing needs ifHash or overwrite
	e := callErr(t, p, "write", map[string]any{"file": "new.keel", "source": `(App (Text :text "yo"))`})
	if d, _ := e.Detail.(map[string]string); e.Code != engine.CodeInput || d["currentHash"] != m.NewHash {
		t.Errorf("%v %v", e, e.Detail)
	}
	m2 := mustMutation(t, call(t, p, "write", map[string]any{"file": "new.keel", "source": `(App (Text :text "yo"))`, "ifHash": m.NewHash}))
	if !m2.Applied || m2.SourceHash != m.NewHash {
		t.Errorf("%+v", m2)
	}
	m3 := mustMutation(t, call(t, p, "write", map[string]any{"file": "new.keel", "source": `(App (Text :text "yo2"))`, "overwrite": true}))
	if !m3.Applied {
		t.Errorf("%+v", m3)
	}
	// nested directories are created
	if m := mustMutation(t, call(t, p, "write", map[string]any{"file": "sub/dir/x.keel", "source": `(App (Text :text "x"))`})); !m.Applied {
		t.Errorf("%+v", m)
	}
	if e := callErr(t, p, "write", map[string]any{"file": "new.keel", "source": `(App (Text :text "x"))`, "ifHash": "0000"}); e.Code != engine.CodeStale {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "write", map[string]any{"file": "never.keel", "source": `(App (Text :text "x"))`, "ifHash": "abcd"}); e.Code != engine.CodeStale {
		t.Errorf("an ifHash for a file that does not exist: %v", e)
	}
	if e := callErr(t, p, "write", map[string]any{"source": `(App)`}); e.Code != engine.CodeInput {
		t.Errorf("no file: %v", e)
	}
}

func TestWriteRejectsErrors(t *testing.T) {
	p, dir := project(t, nil)
	m := mustMutation(t, call(t, p, "write", map[string]any{"file": "a.keel", "source": `(App (Text :text 1))`}))
	if m.OK || m.Applied || m.DiagnosticsOf != "result" || len(m.Diagnostics) == 0 {
		t.Errorf("%+v", m)
	}
	m = mustMutation(t, call(t, p, "write", map[string]any{"file": "a.keel", "source": `(App (Text`}))
	if m.OK || m.DiagnosticsOf != "input" || m.Diagnostics[0].Code != "E0004" {
		t.Errorf("%+v", m)
	}
	if _, err := readFileErr(dir, "a.keel"); err == nil {
		t.Error("a rejected write created the file")
	}
	assertNoTempFiles(t, dir)
}

func TestConcurrentMutationsAreSerialized(t *testing.T) {
	p, dir := counter(t)
	h := call(t, p, "check", nil).(*engine.CheckResult).SourceHash
	var wg sync.WaitGroup
	var mu sync.Mutex
	applied, stale := 0, 0
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			raw := []byte(`{"path":"` + button + `/:label","form":"\"v` + itoa(i) + `\"","ifHash":"` + h + `"}`)
			res, err := p.Call("patch", raw)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err != nil && err.Code == engine.CodeStale:
				stale++
			case err == nil && res.(*engine.MutationResult).Applied:
				applied++
			default:
				t.Errorf("unexpected: %v %v", res, err)
			}
		}(i)
	}
	wg.Wait()
	if applied != 1 || stale != 11 {
		t.Errorf("%d applied, %d stale; exactly one writer may win", applied, stale)
	}
	assertNoTempFiles(t, dir)
}

func itoa(i int) string {
	return string(rune('a' + i))
}
