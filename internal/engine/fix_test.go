package engine_test

import (
	"os"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

func fixTask(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile("../../eval/tasks/fix-errors/start.keel")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustFix(t testing.TB, r engine.Result) *engine.FixResult {
	t.Helper()
	f, ok := r.(*engine.FixResult)
	if !ok {
		t.Fatalf("not a fix result: %T", r)
	}
	return f
}

// The fix-errors task of the mini eval: a todo app with four errors of two
// stages. fix repairs all of them and the file becomes the original example.
func TestFixRepairsAFileWithSeveralErrors(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": fixTask(t)})
	before := call(t, p, "check", nil).(*engine.CheckResult)
	if before.Counts.Error != 4 {
		t.Fatalf("the fixture should have four errors, has %d", before.Counts.Error)
	}
	r := mustFix(t, call(t, p, "fix", map[string]any{"ifHash": before.SourceHash}))
	if !r.OK || !r.Applied || r.NewHash == "" {
		t.Fatalf("%+v", r.MutationResult)
	}
	if got := readFile(t, dir, "app.keel"); got != example(t, "todo") {
		t.Errorf("the repaired file is not the original todo:\n%s", got)
	}
	var codes []string
	for _, f := range r.Fixes {
		codes = append(codes, f.Code)
		if f.Message == "" || f.Round < 1 {
			t.Errorf("incomplete fix %+v", f)
		}
	}
	if strings.Join(codes, " ") != "E0204 E0101 E0202 E0102" {
		t.Errorf("fixes %v", codes)
	}
	if !strings.Contains(r.Text(), "fixed E0101 App/VStack[0]/HStack[2]/Buton[0]  did you mean Button?") || !strings.Contains(r.Text(), "applied") {
		t.Errorf("text:\n%s", r.Text())
	}
	if after := call(t, p, "check", nil).(*engine.CheckResult); !after.OK {
		t.Errorf("the file still has errors: %v", after.Diagnostics)
	}
}

func TestFixInRoundsWhenOneFixRevealsAnother(t *testing.T) {
	// the unclosed paren (round 1) hides a type error: the type pass does not
	// run until the file parses, so the enum variant is fixed in round 2
	src := `(App (state :name f :type (Enum a b) :init (sym a)) (Button :label "x" :on-click (set f a))`
	p, dir := project(t, map[string]string{"app.keel": src})
	r := mustFix(t, call(t, p, "fix", nil))
	if !r.OK || !r.Applied || len(r.Fixes) != 2 || r.Fixes[0].Round != 1 || r.Fixes[0].Code != "E0004" || r.Fixes[1].Round != 2 || r.Fixes[1].Code != "E0202" {
		t.Fatalf("fixes %+v ok %v applied %v", r.Fixes, r.OK, r.Applied)
	}
	if got := readFile(t, dir, "app.keel"); !strings.Contains(got, ":on-click (set f (sym a))") {
		t.Errorf("file:\n%s", got)
	}

	// a parse error and a structure error are both visible in the first round,
	// and what has no fix (a Button without a handler) keeps the file unwritten
	p2, dir2 := project(t, map[string]string{"app.keel": `(App (Text :text "x") (Buton`})
	r2 := mustFix(t, call(t, p2, "fix", nil))
	if len(r2.Fixes) != 2 || r2.Fixes[0].Round != 1 || r2.Fixes[1].Round != 1 {
		t.Errorf("fixes %+v", r2.Fixes)
	}
	if r2.OK || r2.Applied || !strings.Contains(r2.Source, "(Button)") {
		t.Errorf("errors remain, nothing is written, the source to continue from is returned: %+v", r2.MutationResult)
	}
	if readFile(t, dir2, "app.keel") != `(App (Text :text "x") (Buton` {
		t.Error("the file changed")
	}
}

func TestFixOnlyWhatWasAskedFor(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": fixTask(t)})
	orig := readFile(t, dir, "app.keel")
	r := mustFix(t, call(t, p, "fix", map[string]any{"codes": []string{"E0101"}}))
	if len(r.Fixes) != 1 || r.Fixes[0].Code != "E0101" {
		t.Errorf("fixes %+v", r.Fixes)
	}
	if r.OK || r.Applied {
		t.Errorf("errors remain: nothing may be written: %+v", r.MutationResult)
	}
	if readFile(t, dir, "app.keel") != orig {
		t.Error("the file changed although errors remain")
	}
	if !strings.Contains(r.Source, `(Button :label "All"`) || !strings.Contains(r.Source, ":on-clik") {
		t.Errorf("the returned source has only the requested fix:\n%s", r.Source)
	}

	byPath := mustFix(t, call(t, p, "fix", map[string]any{"path": "App/VStack[0]/For[3]", "dryRun": true}))
	if len(byPath.Fixes) != 1 || byPath.Fixes[0].Code != "E0102" {
		t.Errorf("by path: %+v", byPath.Fixes)
	}
}

func TestFixNeverWritesAFileWithErrors(t *testing.T) {
	// a type error has no fix: nothing to apply, nothing written
	p, dir := project(t, map[string]string{"app.keel": `(App (state :name n :type Int :init "x") (Text :text "x"))`})
	orig := readFile(t, dir, "app.keel")
	r := mustFix(t, call(t, p, "fix", nil))
	if len(r.Fixes) != 0 || r.OK || r.Applied || !strings.Contains(r.Text(), "no fix to apply") {
		t.Errorf("%+v\n%s", r, r.Text())
	}
	if readFile(t, dir, "app.keel") != orig {
		t.Error("the file changed")
	}
	assertNoTempFiles(t, dir)
}

func TestFixOfACleanFileDoesNothing(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": example(t, "todo")})
	r := mustFix(t, call(t, p, "fix", nil))
	if !r.OK || r.Applied || len(r.Fixes) != 0 {
		t.Errorf("%+v", r)
	}
	if readFile(t, dir, "app.keel") != example(t, "todo") {
		t.Error("the file changed")
	}
}

func TestFixDryRunAndStale(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": fixTask(t)})
	orig := readFile(t, dir, "app.keel")
	r := mustFix(t, call(t, p, "fix", map[string]any{"dryRun": true}))
	if !r.OK || r.Applied || r.NewHash == "" || r.Source != example(t, "todo") {
		t.Errorf("dry run: ok %v applied %v source equal %v", r.OK, r.Applied, r.Source == example(t, "todo"))
	}
	if readFile(t, dir, "app.keel") != orig {
		t.Error("dry run wrote")
	}
	if e := callErr(t, p, "fix", map[string]any{"ifHash": "0000"}); e.Code != engine.CodeStale {
		t.Errorf("%v", e)
	}
	if e := callErr(t, p, "fix", map[string]any{"file": "../x.keel"}); e.Code != engine.CodeOutside {
		t.Errorf("%v", e)
	}
}

func TestFixRepairsAnUnclosedParen(t *testing.T) {
	p, dir := project(t, map[string]string{"app.keel": `(App (Text :text "x")`})
	r := mustFix(t, call(t, p, "fix", nil))
	if !r.OK || !r.Applied || len(r.Fixes) != 1 || r.Fixes[0].Code != "E0004" {
		t.Fatalf("%+v", r)
	}
	if got := readFile(t, dir, "app.keel"); got != "(keel :version 1)\n\n(App (Text :text \"x\"))\n" {
		t.Errorf("file:\n%s", got)
	}
}

func TestFixIsTraced(t *testing.T) {
	p, _ := project(t, map[string]string{"app.keel": fixTask(t)}, engine.Options{TracePath: t.TempDir() + "/t.jsonl"})
	r := mustFix(t, call(t, p, "fix", nil))
	if !r.Applied {
		t.Fatal("not applied")
	}
}
