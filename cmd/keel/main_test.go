package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/diag"
)

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func tempFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "app.keel")
	if err := os.WriteFile(p, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFmtPrintsCanonicalForm(t *testing.T) {
	p := tempFile(t, "(App   :title \"x\"   (Text :text \"y\"))")
	code, out, _ := runCLI("fmt", p)
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	want := "(keel :version 1)\n\n(App :title \"x\" (Text :text \"y\"))\n"
	if out != want {
		t.Errorf("got %q want %q", out, want)
	}
}

func TestFmtWriteInPlaceIsIdempotent(t *testing.T) {
	p := tempFile(t, "(App (Text :text \"y\"))")
	if code, _, errs := runCLI("fmt", "-w", p); code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	first, _ := os.ReadFile(p)
	if code, _, _ := runCLI("fmt", "-w", p); code != 0 {
		t.Fatal("second run failed")
	}
	second, _ := os.ReadFile(p)
	if !bytes.Equal(first, second) {
		t.Errorf("not idempotent:\n%s\n%s", first, second)
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o640 {
		t.Errorf("mode changed to %v", st.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}
}

func TestFmtStopsOnErrors(t *testing.T) {
	p := tempFile(t, "(App (Text :text \"y\")")
	code, out, _ := runCLI("fmt", "-w", p)
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	var ds []diag.Diagnostic
	if err := json.Unmarshal([]byte(out), &ds); err != nil || len(ds) != 1 || ds[0].Code != "E0004" {
		t.Fatalf("stdout = %q (%v)", out, err)
	}
	if got, _ := os.ReadFile(p); string(got) != "(App (Text :text \"y\")" {
		t.Errorf("file was modified despite errors: %q", got)
	}
}

func TestFmtFixesPropAfterChild(t *testing.T) {
	p := tempFile(t, `(Text (b) :text "late")`)
	code, out, _ := runCLI("fmt", p)
	if code != 0 || !strings.Contains(out, `(Text :text "late" (b))`) {
		t.Errorf("exit %d out %q", code, out)
	}
}

func TestFmtExamples(t *testing.T) {
	for _, f := range []string{"counter", "todo"} {
		code, out, errs := runCLI("fmt", "../../examples/"+f+".keel")
		if code != 0 || !strings.HasPrefix(out, "(keel :version 1)\n") {
			t.Errorf("%s: exit %d %s", f, code, errs)
		}
	}
}

func TestParseDump(t *testing.T) {
	p := tempFile(t, `(a :x 1)`)
	code, out, _ := runCLI("parse", p)
	if code != 0 || out != "#1 List a @0-8\n  :x #2 Int 1 @6-7\n" {
		t.Errorf("exit %d out %q", code, out)
	}
	bad := tempFile(t, `(a`)
	if code, out, _ := runCLI("parse", bad); code != 1 || !strings.Contains(out, "E0004") {
		t.Errorf("exit %d out %q", code, out)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := [][]string{{}, {"nope"}, {"fmt"}, {"fmt", "a", "b"}, {"parse"}, {"fmt", "/does/not/exist.keel"}, {"fmt", "-bogus"}}
	for _, c := range cases {
		if code, _, _ := runCLI(c...); code != 2 {
			t.Errorf("%v: exit %d, want 2", c, code)
		}
	}
	if code, out, _ := runCLI("help"); code != 0 || !strings.Contains(out, "usage: keel") {
		t.Errorf("help: exit %d", code)
	}
}

func TestCheckCleanFile(t *testing.T) {
	for _, f := range []string{"counter", "todo"} {
		code, out, errs := runCLI("check", "../../examples/"+f+".keel")
		if code != 0 || strings.TrimSpace(out) != "[]" {
			t.Errorf("%s: exit %d out %q err %q", f, code, out, errs)
		}
	}
}

func TestCheckReportsParseAndStructureErrors(t *testing.T) {
	p := tempFile(t, "(App (Buton :label \"x\" :on-click (set n 1))\n")
	code, out, _ := runCLI("check", p)
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	var ds []diag.Diagnostic
	if err := json.Unmarshal([]byte(out), &ds); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range ds {
		got = append(got, d.Code)
	}
	if strings.Join(got, " ") != "E0004 E0101" {
		t.Errorf("codes = %v", got)
	}
}

func TestCheckUsage(t *testing.T) {
	if code, _, _ := runCLI("check"); code != 2 {
		t.Errorf("exit %d", code)
	}
	if code, _, _ := runCLI("check", "/no/such/file.keel"); code != 2 {
		t.Errorf("exit %d", code)
	}
}

func TestSchemaCommand(t *testing.T) {
	code, out, _ := runCLI("schema")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	var s struct {
		Version int `json:"version"`
		Kinds   []struct {
			Head string `json:"head"`
		} `json:"kinds"`
	}
	if err := json.Unmarshal([]byte(out), &s); err != nil || s.Version != 1 || len(s.Kinds) != 56 {
		t.Errorf("version %d kinds %d err %v", s.Version, len(s.Kinds), err)
	}

	code, out, _ = runCLI("schema", "--kind", "Button")
	if code != 0 || !strings.Contains(out, `"head": "Button"`) || strings.Contains(out, `"head": "Text"`) {
		t.Errorf("--kind Button: exit %d", code)
	}
	if code, _, errs := runCLI("schema", "--kind", "Nope"); code != 2 || !strings.Contains(errs, "unknown kind") {
		t.Errorf("unknown kind: exit %d %q", code, errs)
	}

	code, out, _ = runCLI("schema", "--diagnostics")
	if code != 0 || !strings.Contains(out, `"code": "E0101"`) || !strings.Contains(out, `"code": "A0101"`) {
		t.Errorf("--diagnostics: exit %d", code)
	}
	if code, _, _ := runCLI("schema", "extra"); code != 2 {
		t.Errorf("extra arg: exit %d", code)
	}
}

func TestFmtUsesCanonicalPropOrder(t *testing.T) {
	p := tempFile(t, `(App (Text :note "n" :tone (sym muted) :text "t" :id "x"))`)
	code, out, _ := runCLI("fmt", p)
	want := "(keel :version 1)\n\n(App (Text :id \"x\" :text \"t\" :tone (sym muted) :note \"n\"))\n"
	if code != 0 || out != want {
		t.Errorf("exit %d\n got %q\nwant %q", code, out, want)
	}
}

// The examples are committed in canonical form: fmt must not change them.
func TestExamplesAreCanonical(t *testing.T) {
	for _, f := range []string{"counter", "todo"} {
		path := "../../examples/" + f + ".keel"
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code, out, errs := runCLI("fmt", path)
		if code != 0 {
			t.Fatalf("%s: exit %d %s", f, code, errs)
		}
		if out != string(want) {
			t.Errorf("%s is not canonical; run: go run ./cmd/keel fmt -w examples/%s.keel", f, f)
		}
	}
}

func TestCheckReportsTypeErrors(t *testing.T) {
	p := tempFile(t, `(App (state :name n :type Int :init "x") (Text :text n))`)
	code, out, _ := runCLI("check", p)
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	var ds []diag.Diagnostic
	if err := json.Unmarshal([]byte(out), &ds); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, d := range ds {
		got = append(got, d.Code)
	}
	if strings.Join(got, " ") != "E0201 E0201" { // the init, and :text n being an Int
		t.Errorf("codes = %v", got)
	}
}

func TestCheckStagesStructureBeforeTypes(t *testing.T) {
	// a structure error: the type error in the same file is not reported yet
	p := tempFile(t, `(App (state :name n :type Int :init "x") (Buton :label "x" :on-click (set n 1)))`)
	_, out, _ := runCLI("check", p)
	if strings.Contains(out, "E0201") || !strings.Contains(out, "E0101") {
		t.Errorf("expected only the structure error first:\n%s", out)
	}
	// a parse error stops before the type pass as well
	p = tempFile(t, `(App (state :name n :type Int :init "x") (Text :text "x")`)
	_, out, _ = runCLI("check", p)
	if strings.Contains(out, "E0201") || !strings.Contains(out, "E0004") {
		t.Errorf("expected only the parse error:\n%s", out)
	}
}

func TestBuildWritesThePage(t *testing.T) {
	dir := t.TempDir()
	code, out, errs := runCLI("build", "-o", dir, "../../examples/counter.keel")
	if code != 0 || out != "" {
		t.Fatalf("exit %d out %q err %q", code, out, errs)
	}
	for _, name := range []string{"index.html", "app.css", "app.js"} {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || len(b) == 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	html, _ := os.ReadFile(filepath.Join(dir, "index.html"))
	if !strings.Contains(string(html), "<title>Counter</title>") {
		t.Error("index.html lacks the title")
	}
}

func TestBuildReportsDiagnosticsAndWritesNothing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	p := tempFile(t, `(App (state :name n :type Int :init "x") (Text :text "x"))`)
	code, out, _ := runCLI("build", "-o", dir, p)
	if code != 1 || !strings.Contains(out, "E0201") {
		t.Fatalf("exit %d out %q", code, out)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("nothing may be written when the program has errors")
	}
	// a parse error is reported too
	bad := tempFile(t, `(App (Text :text "x")`)
	if code, out, _ := runCLI("build", "-o", dir, bad); code != 1 || !strings.Contains(out, "E0004") {
		t.Errorf("exit %d out %q", code, out)
	}
}

func TestBuildSaysWhenCodeGenerationCannotYetDoIt(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "out")
	code, _, errs := runCLI("build", "-o", dir, "../../examples/todo.keel")
	if code != 2 || !strings.Contains(errs, "does not support yet") || !strings.Contains(errs, "For") {
		t.Errorf("exit %d err %q", code, errs)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("nothing may be written when generation fails")
	}
	if code, _, _ := runCLI("build"); code != 2 {
		t.Errorf("usage: exit %d", code)
	}
}
