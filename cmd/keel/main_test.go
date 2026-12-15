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
