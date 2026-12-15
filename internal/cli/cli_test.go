package cli_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/cli"
)

// run asks for JSON unless the test names a format: most tests decode the
// result. runRaw is the command line as typed, with the default format.
func run(stdin string, args ...string) (code int, stdout, stderr string) {
	if len(args) > 0 && args[0] != "help" {
		named := false
		for _, a := range args {
			named = named || a == "--format" || a == "--help" || a == "-h"
		}
		if !named {
			args = append(append([]string{}, args...), "--format", "json")
		}
	}
	return runRaw(stdin, args...)
}

func runRaw(stdin string, args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = cli.Run(args, strings.NewReader(stdin), &out, &errb)
	return code, out.String(), errb.String()
}

func example(t testing.TB, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../examples/" + name + ".keel")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// project makes a root directory with the given files.
func project(t testing.TB, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o640); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func counter(t testing.TB) string {
	return project(t, map[string]string{"app.keel": example(t, "counter")})
}

func decode(t testing.TB, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("not a JSON object: %q (%v)", s, err)
	}
	return m
}

func TestCheckIsJSONWhenAsked(t *testing.T) {
	dir := counter(t)
	code, out, _ := run("", "check", "--root", dir, "app.keel")
	m := decode(t, out)
	if code != 0 || m["ok"] != true || m["sourceHash"] == "" || len(m["diagnostics"].([]any)) != 0 {
		t.Errorf("exit %d %v", code, m)
	}
	code, out, _ = run("", "check", "--root", dir, "--format", "text", "app.keel")
	if code != 0 || out != "ok\n" {
		t.Errorf("text: exit %d %q", code, out)
	}
}

func TestExitCodes(t *testing.T) {
	dir := project(t, map[string]string{"bad.keel": `(App (Buton))`, "good.keel": example(t, "counter")})
	cases := []struct {
		args []string
		want int
	}{
		{[]string{"check", "good.keel"}, 0},
		{[]string{"check", "bad.keel"}, 1},
		{[]string{"check", "missing.keel"}, 2},
		{[]string{"check", "../x.keel"}, 2},
		{[]string{"check"}, 2},
		{[]string{"check", "a", "b"}, 2},
		{[]string{"nope"}, 2},
		{[]string{}, 2},
		{[]string{"check", "good.keel", "--format", "yaml"}, 2},
		{[]string{"check", "good.keel", "--bogus"}, 2},
		{[]string{"outline", "good.keel", "--depth", "x"}, 2},
		{[]string{"outline", "good.keel", "--path", "App/Nope"}, 2},
		{[]string{"patch", "good.keel", "App/VStack[0]/Button[1]/:label", `7`}, 1},
		{[]string{"help"}, 0},
	}
	for _, c := range cases {
		args := append(append([]string{}, c.args...), "--root", dir)
		if got, _, _ := run("", args...); got != c.want {
			t.Errorf("%v: exit %d, want %d", c.args, got, c.want)
		}
	}
}

func TestDiagnosticsTextForm(t *testing.T) {
	dir := project(t, map[string]string{"bad.keel": `(App (Buton :label "x"))`})
	code, out, _ := run("", "check", "--root", dir, "--format", "text", "bad.keel")
	if code != 1 || !strings.Contains(out, "E0101 error App/Buton[0] 1:6  unknown kind") ||
		!strings.Contains(out, "  fix: did you mean Button?") || !strings.Contains(out, "1 errors, 0 warnings") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestFlagsMayFollowThePositionalArguments(t *testing.T) {
	dir := counter(t)
	out1 := filepath.Join(dir, "o1")
	out2 := filepath.Join(dir, "o2")
	if code, _, e := run("", "build", "app.keel", "--root", dir, "-o", out1); code != 0 {
		t.Fatalf("flags after: %d %s", code, e)
	}
	if code, _, e := run("", "build", "-o", out2, "--root", dir, "app.keel"); code != 0 {
		t.Fatalf("flags before: %d %s", code, e)
	}
	for _, d := range []string{out1, out2} {
		if _, err := os.Stat(filepath.Join(d, "index.html")); err != nil {
			t.Errorf("%s: %v", d, err)
		}
	}
}

func TestBuildMayWriteOutsideTheRootFromTheCommandLine(t *testing.T) {
	dir := counter(t)
	out := t.TempDir()
	code, stdout, _ := run("", "build", "--root", dir, "-o", out, "app.keel")
	if code != 0 || !strings.Contains(stdout, out) {
		t.Errorf("exit %d %s", code, stdout)
	}
	html, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if !strings.Contains(string(html), "<title>Counter</title>") {
		t.Error("index.html lacks the title")
	}
}

func TestOutsideTheRootSaysHowToFixIt(t *testing.T) {
	dir := counter(t)
	code, _, errs := run("", "check", "--root", dir, "--format", "text", "../elsewhere.keel")
	if code != 2 || !strings.Contains(errs, "K0002") || !strings.Contains(errs, "--root") {
		t.Errorf("exit %d %q", code, errs)
	}
}

func TestOpErrorsAreJSONOnStdoutInJSONMode(t *testing.T) {
	dir := counter(t)
	code, out, errs := run("", "inspect", "--root", dir, "app.keel", "App/Nope[0]")
	m := decode(t, out)
	e, _ := m["error"].(map[string]any)
	if code != 2 || e["code"] != "K0005" || errs != "" {
		t.Errorf("exit %d %q %q", code, out, errs)
	}
}

func TestPatchWithFormFromStdin(t *testing.T) {
	dir := counter(t)
	code, out, _ := run(`"Plus one"`, "patch", "--root", dir, "app.keel", "App/VStack[0]/Button[1]/:label", "-")
	m := decode(t, out)
	if code != 0 || m["applied"] != true {
		t.Fatalf("exit %d %v", code, m)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.keel")); !strings.Contains(string(b), `:label "Plus one"`) {
		t.Errorf("file:\n%s", b)
	}
	// --if-hash and --dry-run
	code, out, _ = run("", "patch", "--root", dir, "--if-hash", "0000", "app.keel", "App/VStack[0]/Button[1]/:label", `"x"`)
	if code != 2 || !strings.Contains(out, "K0001") {
		t.Errorf("stale: exit %d %s", code, out)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "app.keel"))
	code, out, _ = run("", "patch", "--root", dir, "--dry-run", "app.keel", "App/VStack[0]/Button[1]/:label", `"dry"`)
	after, _ := os.ReadFile(filepath.Join(dir, "app.keel"))
	if code != 0 || decode(t, out)["applied"] != false || !bytes.Equal(before, after) || !strings.Contains(out, "dry") {
		t.Errorf("dry run: exit %d %s", code, out)
	}
}

func TestInsertRemoveMove(t *testing.T) {
	dir := counter(t)
	file := filepath.Join(dir, "app.keel")
	if code, out, _ := run("", "insert", "--root", dir, "--position", "first", "app.keel", "App/VStack[0]", `(Heading :level 2 :text "H" :id "h")`); code != 0 {
		t.Fatalf("insert: %d %s", code, out)
	}
	if code, out, _ := run("", "move", "--root", dir, "--position", "last", "app.keel", "#h", "App/VStack[0]"); code != 0 {
		t.Fatalf("move: %d %s", code, out)
	}
	b, _ := os.ReadFile(file)
	if strings.Index(string(b), "Heading") < strings.Index(string(b), "Button") {
		t.Errorf("not moved:\n%s", b)
	}
	if code, out, _ := run("", "remove", "--root", dir, "app.keel", "#h"); code != 0 {
		t.Fatalf("remove: %d %s", code, out)
	}
	if b, _ := os.ReadFile(file); strings.Contains(string(b), "Heading") {
		t.Errorf("not removed:\n%s", b)
	}
}

func TestWriteReadsSourceFromStdin(t *testing.T) {
	dir := project(t, nil)
	code, out, _ := run(`(App (Text :text "hi"))`, "write", "--root", dir, "new.keel")
	if code != 0 || decode(t, out)["applied"] != true {
		t.Fatalf("exit %d %s", code, out)
	}
	code, out, _ = run(`(App (Text :text "yo"))`, "write", "--root", dir, "new.keel")
	if code != 2 || !strings.Contains(out, "K0004") {
		t.Errorf("replace without ifHash: exit %d %s", code, out)
	}
	if code, _, _ = run(`(App (Text :text "yo"))`, "write", "--root", dir, "--overwrite", "new.keel"); code != 0 {
		t.Errorf("overwrite: exit %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "new.keel")); !strings.Contains(string(b), `"yo"`) {
		t.Errorf("file:\n%s", b)
	}
}

func TestFmt(t *testing.T) {
	dir := project(t, map[string]string{"a.keel": `(App   (Text :text "y"))`, "bad.keel": `(App (Text :text "y")`, "typo.keel": `(App (Buton))`})
	code, out, _ := run("", "fmt", "--root", dir, "--format", "text", "a.keel")
	if code != 0 || out != "(keel :version 1)\n\n(App (Text :text \"y\"))\n" {
		t.Errorf("exit %d %q", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.keel")); string(b) != `(App   (Text :text "y"))` {
		t.Error("fmt without -w must not write")
	}
	// stdin
	code, out, _ = run(`(App   (Text :text "z"))`, "fmt", "--root", dir, "--format", "text", "-")
	if code != 0 || !strings.Contains(out, `(App (Text :text "z"))`) {
		t.Errorf("stdin: exit %d %q", code, out)
	}
	// -w, twice
	for i := 0; i < 2; i++ {
		if code, _, e := run("", "fmt", "-w", "--root", dir, "a.keel"); code != 0 {
			t.Fatalf("-w: exit %d %s", code, e)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.keel")); string(b) != "(keel :version 1)\n\n(App (Text :text \"y\"))\n" {
		t.Errorf("file:\n%s", b)
	}
	if st, _ := os.Stat(filepath.Join(dir, "a.keel")); st.Mode().Perm() != 0o640 {
		t.Errorf("mode %v", st.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("temporary file left behind: %s", e.Name())
		}
	}
	// -w stops on parse errors and does not touch the file
	code, out, _ = run("", "fmt", "-w", "--root", dir, "bad.keel")
	if code != 1 || !strings.Contains(out, "E0004") {
		t.Errorf("exit %d %s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "bad.keel")); string(b) != `(App (Text :text "y")` {
		t.Error("a file with parse errors was modified")
	}
	// ... and on other errors, since writing needs a clean file
	if code, _, _ = run("", "fmt", "-w", "--root", dir, "typo.keel"); code != 1 {
		t.Errorf("typo: exit %d", code)
	}
	if code, _, _ = run("", "fmt", "-w", "--root", dir, "-"); code != 2 {
		t.Errorf("-w with stdin: exit %d", code)
	}
}

func TestSchemaAndOutlineAndInspectAndRender(t *testing.T) {
	dir := project(t, map[string]string{"todo.keel": example(t, "todo")})
	_, out, _ := run("", "schema", "--root", dir, "--kind", "Button")
	if s, _ := decode(t, out)["schema"].(map[string]any); s["head"] != "Button" {
		t.Errorf("%s", out)
	}
	if code, out, _ := run("", "schema", "--root", dir, "--diagnostics"); code != 0 || !strings.Contains(out, `"E0101"`) {
		t.Errorf("exit %d", code)
	}
	if code, _, _ := run("", "schema", "--root", dir, "--kind", "Nope"); code != 2 {
		t.Errorf("unknown kind: exit %d", code)
	}
	_, out, _ = run("", "outline", "--root", dir, "--format", "text", "--depth", "2", "todo.keel")
	if !strings.Contains(out, "state:todos  : (List Todo)") {
		t.Errorf("%s", out)
	}
	_, out, _ = run("", "inspect", "--root", dir, "--format", "text", "todo.keel", "state:todos")
	if !strings.HasPrefix(out, "state:todos  state  : (List Todo)") {
		t.Errorf("%s", out)
	}
	_, out, _ = run("", "render", "--root", dir, "--format", "text", "--path", "App/VStack[0]/Heading[0]", "todo.keel")
	if out != "<h1 data-k=\"App/VStack[0]/Heading[0]\">Todos</h1>\n" {
		t.Errorf("%q", out)
	}
}

func TestCall(t *testing.T) {
	dir := counter(t)
	code, out, _ := run("", "call", "--root", dir, "outline", `{"file":"app.keel","depth":1}`)
	if code != 0 || len(decode(t, out)["entries"].([]any)) != 2 {
		t.Errorf("exit %d %s", code, out)
	}
	code, out, _ = run(`{"file":"app.keel"}`, "call", "--root", dir, "check", "-")
	if code != 0 || decode(t, out)["ok"] != true {
		t.Errorf("stdin: exit %d %s", code, out)
	}
	if code, out, _ = run("", "call", "--root", dir, "check", `{"fil":"x"}`); code != 2 || !strings.Contains(out, "K0004") {
		t.Errorf("strict input: exit %d %s", code, out)
	}
	if code, _, _ = run("", "call", "--root", dir, "nope"); code != 2 {
		t.Errorf("unknown op: exit %d", code)
	}
	if code, _, _ = run("", "call", "--root", dir); code != 2 {
		t.Errorf("no op: exit %d", code)
	}
}

func TestTraceFlag(t *testing.T) {
	dir := counter(t)
	trace := filepath.Join(t.TempDir(), "t.jsonl")
	run("", "check", "--root", dir, "--trace", trace, "app.keel")
	run("", "outline", "--root", dir, "--trace", trace, "app.keel")
	b, _ := os.ReadFile(trace)
	if n := strings.Count(string(b), "\n"); n != 2 || !strings.Contains(string(b), `"op":"outline"`) {
		t.Errorf("trace:\n%s", b)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	code, out, _ := run("", "help")
	if code != 0 {
		t.Fatal(code)
	}
	for _, w := range []string{"check", "outline", "inspect", "patch", "insert", "remove", "move", "write", "fix", "fmt", "render", "build", "schema", "call", "--root", "--format", "--trace"} {
		if !strings.Contains(out, w) {
			t.Errorf("help lacks %s", w)
		}
	}
}

// Every op of the registry is reachable from the command line.
func TestEveryOpHasACommand(t *testing.T) {
	code, out, _ := run("", "help")
	if code != 0 {
		t.Fatal(code)
	}
	for _, op := range []string{"check", "schema", "outline", "inspect", "patch", "insert", "remove", "move", "write", "fix", "fmt", "render", "build"} {
		if !strings.Contains(out, "  "+op) {
			t.Errorf("op %s has no command", op)
		}
	}
}

// The docs say the file is optional when the project has one app; the
// command line must agree (found by the mini eval).
func TestTheFileMayBeLeftOut(t *testing.T) {
	dir := counter(t)
	if code, out, _ := run("", "check", "--root", dir); code != 0 || decode(t, out)["ok"] != true {
		t.Errorf("check: exit %d %s", code, out)
	}
	if code, out, _ := run("", "outline", "--root", dir, "--depth", "1"); code != 0 || !strings.Contains(out, `"App"`) {
		t.Errorf("outline: exit %d %s", code, out)
	}
	if code, out, _ := run("", "inspect", "--root", dir, "state:count", "--format", "text"); code != 0 || !strings.HasPrefix(out, "state:count") {
		t.Errorf("inspect <path>: exit %d %s", code, out)
	}
	if code, _, _ := run("", "patch", "--root", dir, "App/VStack[0]/Button[1]/:label", `"Plus"`); code != 0 {
		t.Errorf("patch <path> <form>: exit %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.keel")); !strings.Contains(string(b), `"Plus"`) {
		t.Errorf("file:\n%s", b)
	}
	if code, out, _ := run("", "fmt", "--root", dir, "--format", "text"); code != 0 || !strings.HasPrefix(out, "(keel :version 1)") {
		t.Errorf("fmt: exit %d %s", code, out)
	}
	// write has no default: it would create a file
	if code, _, _ := run(`(App (Text :text "x"))`, "write", "--root", dir); code != 2 {
		t.Errorf("write without a file: exit %d", code)
	}
	// with two apps there is nothing to default to
	two := project(t, map[string]string{"a.keel": example(t, "counter"), "b.keel": example(t, "counter")})
	if code, out, _ := run("", "check", "--root", two); code != 2 || !strings.Contains(out, "several") {
		t.Errorf("two apps: exit %d %s", code, out)
	}
}

func TestCommandHelp(t *testing.T) {
	t.Setenv("KEEL_TRACE", filepath.Join(t.TempDir(), "secret-trace.jsonl"))
	for _, args := range [][]string{{"help", "insert"}, {"insert", "--help"}, {"insert", "-h"}} {
		code, out, _ := run("", args...)
		if code != 0 {
			t.Fatalf("%v: exit %d", args, code)
		}
		for _, want := range []string{"usage: keel insert", "--position", "--dry-run", "--if-hash", "--root", "--format", "Insert a new child"} {
			if !strings.Contains(out, want) {
				t.Errorf("%v: help lacks %q:\n%s", args, want, out)
			}
		}
		if strings.Contains(out, "secret-trace") {
			t.Errorf("%v: help must not print defaults taken from the environment:\n%s", args, out)
		}
	}
	if code, out, _ := run("", "help", "fmt"); code != 0 || !strings.Contains(out, "-w ") {
		t.Errorf("fmt help: %d %s", code, out)
	}
	code, _, errs := run("", "insert", "--bogus")
	if code != 2 || !strings.Contains(errs, "usage: keel insert") {
		t.Errorf("bad flag: exit %d %q", code, errs)
	}
	// the main help points at the per-command help
	if _, out, _ := run("", "help"); !strings.Contains(out, "keel help <command>") {
		t.Errorf("help:\n%s", out)
	}
}

// Text is the default, also off a terminal (four of six eval agents were
// surprised by JSON); call, which takes JSON, gives JSON.
func TestTextIsTheDefaultFormat(t *testing.T) {
	dir := project(t, map[string]string{"app.keel": `(App   (Text :text "y"))`, "bad.keel": `(App (Buton))`})
	if code, out, _ := runRaw("", "check", "--root", dir, "app.keel"); code != 0 || out != "ok\n" {
		t.Errorf("check: exit %d %q", code, out)
	}
	if code, out, _ := runRaw("", "fmt", "--root", dir, "app.keel"); code != 0 || out != "(keel :version 1)\n\n(App (Text :text \"y\"))\n" {
		t.Errorf("fmt prints source by default: exit %d %q", code, out)
	}
	if code, out, _ := runRaw("", "check", "--root", dir, "bad.keel"); code != 1 || !strings.Contains(out, "E0101 error") {
		t.Errorf("diagnostics as text: exit %d %q", code, out)
	}
	if code, out, errs := runRaw("", "inspect", "--root", dir, "app.keel", "App/Nope"); code != 2 || out != "" || !strings.Contains(errs, "K0005") {
		t.Errorf("op errors go to stderr as text: exit %d %q %q", code, out, errs)
	}
	if _, out, _ := runRaw("", "call", "--root", dir, "check", `{"file":"app.keel"}`); decode(t, out)["ok"] != true {
		t.Errorf("call gives JSON: %q", out)
	}
	if _, out, _ := runRaw("", "call", "--root", dir, "--format", "text", "check", `{"file":"app.keel"}`); out != "ok\n" {
		t.Errorf("call --format text: %q", out)
	}
	if _, out, _ := runRaw("", "check", "--root", dir, "--format", "json", "app.keel"); decode(t, out)["ok"] != true {
		t.Errorf("--format json: %q", out)
	}
}

func TestFmtCheck(t *testing.T) {
	dir := project(t, map[string]string{
		"loose.keel": `(App   (Text :text "y"))`,
		"canon.keel": "(keel :version 1)\n\n(App (Text :text \"y\"))\n",
		"bad.keel":   `(App (Text`,
	})
	if code, out, _ := runRaw("", "fmt", "--check", "--root", dir, "canon.keel"); code != 0 || out != "" {
		t.Errorf("canonical: exit %d %q", code, out)
	}
	if code, out, _ := runRaw("", "fmt", "--check", "--root", dir, "loose.keel"); code != 1 || !strings.Contains(out, "not canonical") || strings.Contains(out, "keel :version") {
		t.Errorf("not canonical: exit %d %q", code, out)
	}
	if code, out, _ := runRaw("", "fmt", "--check", "--format", "json", "--root", dir, "loose.keel"); code != 1 || decode(t, out)["changed"] != true || decode(t, out)["ok"] != false || decode(t, out)["source"] != nil {
		t.Errorf("json: exit %d %q", code, out)
	}
	if code, out, _ := runRaw("", "fmt", "--check", "--root", dir, "bad.keel"); code != 1 || !strings.Contains(out, "E0004") {
		t.Errorf("parse error: exit %d %q", code, out)
	}
	if code, _, _ := runRaw("", "fmt", "--check", "-w", "--root", dir, "loose.keel"); code != 2 {
		t.Errorf("--check with -w: exit %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "loose.keel")); string(b) != `(App   (Text :text "y"))` {
		t.Error("--check must not write")
	}
}

func TestFix(t *testing.T) {
	task, err := os.ReadFile("../../eval/tasks/fix-errors/start.keel")
	if err != nil {
		t.Fatal(err)
	}
	dir := project(t, map[string]string{"app.keel": string(task)})
	// only one code: errors remain, nothing is written, the source is returned
	code, out, _ := runRaw("", "fix", "--root", dir, "--code", "E0101")
	if code != 1 || !strings.Contains(out, "fixed E0101") || !strings.Contains(out, "rejected, nothing written") || !strings.Contains(out, "source:") {
		t.Errorf("one code: exit %d\n%s", code, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.keel")); string(b) != string(task) {
		t.Error("the file changed although errors remain")
	}
	// repeated --code, dry run
	code, out, _ = run("", "fix", "--root", dir, "--code", "E0101", "--code", "E0102", "--code", "E0202", "--code", "E0204", "--dry-run")
	if m := decode(t, out); code != 0 || m["ok"] != true || m["applied"] != false || len(m["fixes"].([]any)) != 4 {
		t.Errorf("dry run: exit %d %v", code, m)
	}
	// all of them: the file is repaired
	code, out, _ = runRaw("", "fix", "--root", dir)
	if code != 0 || !strings.Contains(out, "applied") {
		t.Errorf("fix: exit %d\n%s", code, out)
	}
	if code, _, _ := runRaw("", "check", "--root", dir); code != 0 {
		t.Errorf("the repaired file does not check: exit %d", code)
	}
	if code, out, _ := runRaw("", "fix", "--root", dir); code != 0 || !strings.HasPrefix(out, "no fix to apply") {
		t.Errorf("a clean file: exit %d %q", code, out)
	}
	if code, _, _ := runRaw("", "help", "fix"); code != 0 {
		t.Errorf("help fix: exit %d", code)
	}
	if _, out, _ := runRaw("", "help", "fix"); !strings.Contains(out, "--code") || !strings.Contains(out, "--path") || !strings.Contains(out, "--dry-run") {
		t.Errorf("help:\n%s", out)
	}
}

// fmt -w composes fmt and write; write has no default file, so fmt -w must
// pass on the file fmt resolved (found by a mini eval agent: K0004).
func TestFmtWriteUsesTheDefaultFile(t *testing.T) {
	dir := project(t, map[string]string{"app.keel": `(App   (Text :text "y"))`})
	if code, out, errs := runRaw("", "fmt", "-w", "--root", dir); code != 0 {
		t.Fatalf("exit %d %q %q", code, out, errs)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "app.keel")); string(b) != "(keel :version 1)\n\n(App (Text :text \"y\"))\n" {
		t.Errorf("file:\n%s", b)
	}
	if code, _, _ := runRaw("", "fmt", "--check", "--root", dir); code != 0 {
		t.Errorf("--check on the default file: exit %d", code)
	}
}
