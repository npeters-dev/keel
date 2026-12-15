package gen_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/gen"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/runtime"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/testutil"
	"github.com/npeters-dev/keel/internal/theme"
)

// build parses, checks and generates a program.
func build(t testing.TB, name, text string) (*gen.Output, error) {
	t.Helper()
	tree, ds := syntax.Parse(ir.NewSource(name, []byte(text)))
	if len(ds) != 0 {
		t.Fatalf("%s does not parse: %v", name, ds)
	}
	typed, ds := check.Check(tree, theme.Default())
	if len(ds) != 0 {
		t.Fatalf("%s does not check: %v", name, ds)
	}
	return gen.Generate(typed, theme.Default())
}

func buildFile(t testing.TB, file string) *gen.Output {
	t.Helper()
	text, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	out, err := build(t, file, string(text))
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return out
}

// programs are built, checked against goldens and run under Node with the
// scenario of the same name in testdata/gen/dom.
var programs = []struct{ name, file string }{
	{"counter", "../../examples/counter.keel"},
	{"exprs", "../../testdata/gen/programs/exprs.keel"},
	{"todo", "../../examples/todo.keel"},
	{"kanban", "../../examples/kanban.keel"},
	{"nested", "../../testdata/gen/programs/nested.keel"},
	{"dynamic", "../../testdata/gen/programs/dynamic.keel"},
	{"dupkey", "../../testdata/gen/programs/dupkey.keel"},
}

func TestGoldens(t *testing.T) {
	for _, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			out := buildFile(t, p.file)
			dir := "../../testdata/gen/golden/" + p.name + "/"
			testutil.Golden(t, dir+"index.html", out.HTML)
			testutil.Golden(t, dir+"app.css", out.CSS)
			testutil.Golden(t, dir+"app.js", out.JS)
		})
	}
}

func TestOutputIsDeterministic(t *testing.T) {
	for _, p := range programs {
		a, b := buildFile(t, p.file), buildFile(t, p.file)
		if string(a.HTML) != string(b.HTML) || string(a.CSS) != string(b.CSS) || string(a.JS) != string(b.JS) {
			t.Errorf("%s: two builds differ", p.name)
		}
	}
}

// writePage writes a program's output into a fresh directory.
func writePage(t testing.TB, out *gen.Output) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range map[string][]byte{"index.html": out.HTML, "app.css": out.CSS, "app.js": out.JS} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func needNode(t testing.TB) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	return node
}

// runScenario runs testdata/gen/dom/<name>.test.js against a page.
func runScenario(t testing.TB, node, name, dir string) error {
	script, _ := filepath.Abs("../../testdata/gen/dom/" + name + ".test.js")
	b, err := exec.Command(node, script, dir).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v\n%s", err, b)
	}
	return nil
}

// The generated page is run for real: scenarios click through it in a tiny
// fake DOM under Node and assert the page after each step.
func TestRunInNode(t *testing.T) {
	node := needNode(t)
	for _, p := range programs {
		t.Run(p.name, func(t *testing.T) {
			dir := writePage(t, buildFile(t, p.file))
			if err := runScenario(t, node, p.name, dir); err != nil {
				t.Fatalf("scenario failed: %v", err)
			}
		})
	}
}

// mutants break the generated runtime or code in one specific way. Every
// mutant must make its scenario fail: this proves the scenarios can detect
// the bug they are there for.
var mutants = []struct{ name, program, from, to string }{
	{"subscriptions are not removed on dispose", "dynamic", `own(() => { ds.forEach(d => d.subs.delete(fn)); pend.delete(fn); });`, ``},
	{"the reconciler never moves existing rows", "dynamic", `if (el.nextSibling !== ref) anchor.parentNode.insertBefore(el, ref);`, `if (!el.parentNode || el.parentNode.nodeType == 11) anchor.parentNode.insertBefore(el, ref);`},
	{"rows are rebuilt on every update", "dynamic", `if (row) put(row.item, item); else row = mk(item);`, `row = mk(item);`},
	{"a removed branch stays in the DOM", "dynamic", `live.nodes.forEach(drop);`, ``},
	{"unchanged values still notify", "todo", `if (!Object.is(s.v, v)) { s.v = v; mark(s); }`, `if (true) { s.v = v; mark(s); }`},
	{"a write flushes immediately", "exprs", `if (!Object.is(s.v, v)) { s.v = v; mark(s); }`, `if (!Object.is(s.v, v)) { s.v = v; mark(s); flush(); }`},
	{"the batch is never flushed", "todo", `const batch = fn => { try { fn(); } finally { flush(); } };`, `const batch = fn => { fn(); };`},
	{"derived values are never marked dirty", "exprs", `for (const d of s.deps) { d.dirty = true; mark(d); }`, `for (const d of s.deps) { mark(d); }`},
	{"input during composition is not ignored", "todo", `if (!e.isComposing) run(e);`, `run(e);`},
	{"Enter during composition submits", "todo", `if (e.key == "Enter" && !e.isComposing) run(e);`, `if (e.key == "Enter") run(e);`},
	{"the input value is always rewritten", "todo", `if (n0_0.value !== v) n0_0.value = v;`, `n0_0.value = v;`},
	{"a checkbox always writes true", "todo", `setIn(r, ["done"], el.checked)`, `setIn(r, ["done"], true)`},
	{"a write goes to every row, not the keyed one", "todo", `r.id === row124.item.v.id ? setIn(`, `true ? setIn(`},
	{"delete removes the wrong rows", "todo", `x => x.id !== it.id`, `x => x.id === it.id`},
	{"an inner handler cannot find its row", "nested", `rowOf(el, `, `rowOf(document, `},
	{"duplicate keys are tolerated", "dupkey", `if (next.has(k)) throw new Error("duplicate key " + k);`, ``},
}

func TestScenariosCatchBrokenCode(t *testing.T) {
	node := needNode(t)
	files := map[string]string{}
	for _, p := range programs {
		files[p.name] = p.file
	}
	for _, m := range mutants {
		t.Run(m.name, func(t *testing.T) {
			out := buildFile(t, files[m.program])
			js := string(out.JS)
			if !strings.Contains(js, m.from) {
				t.Fatalf("the mutation target is not in the generated %s code (update the mutant):\n%s", m.program, m.from)
			}
			out.JS = []byte(strings.Replace(js, m.from, m.to, 1))
			if err := runScenario(t, node, m.program, writePage(t, out)); err == nil {
				t.Errorf("the %s scenario did not notice: %s", m.program, m.name)
			}
		})
	}
}

func TestHTMLStructure(t *testing.T) {
	out := buildFile(t, "../../examples/counter.keel")
	html := string(out.HTML)
	for _, want := range []string{
		"<!doctype html>", `<html lang="en" data-theme="default">`, "<title>Counter</title>",
		`<link rel="stylesheet" href="app.css">`, `<div id="app"></div>`, `<template id="t0">`,
		`<script src="app.js"></script>`, `data-k="App/VStack[0]/Button[1]"`, `data-h-click="0"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
	}
	// no whitespace between elements inside a template: the script finds
	// nodes by child index
	tpl := regexp.MustCompile(`(?s)<template id="t0">(.*?)</template>`).FindStringSubmatch(html)[1]
	if strings.ContainsAny(tpl, "\n\t") || strings.Contains(tpl, "> <") {
		t.Errorf("template has whitespace between nodes: %q", tpl)
	}
}

func TestCSS(t *testing.T) {
	out, err := build(t, "css", `(App
  (VStack :gap 4 :padding 6 :bg (sym surface-alt) :w (sym full) :h 8 :grow true :radius 2 :elevation 1 :align (sym end) :justify (sym between)
    (Text :text "a" :size 5 :weight (sym bold) :tone (sym on-primary))
    (HStack :wrap true :grow false (Text :text "b"))))`)
	if err != nil {
		t.Fatal(err)
	}
	css := string(out.CSS)
	for _, want := range []string{
		`:root[data-theme="default"]{`, "--space-4:1rem;", "--color-primary:#2563eb;", "--extent-full:100%;",
		".gap-4{gap:var(--space-4)}", ".p-6{padding:var(--space-6)}", ".bg-surface-alt{background-color:var(--color-surface-alt)}",
		".w-full{width:var(--extent-full)}", ".h-8{height:var(--space-8)}", ".grow{flex-grow:1}", ".r-2{border-radius:var(--radius-2)}",
		".e-1{box-shadow:var(--elevation-1)}", ".al-end{align-items:flex-end}", ".ju-between{justify-content:space-between}",
		".fs-5{font-size:var(--text-5)}", ".fw-bold{font-weight:var(--weight-bold)}", ".tone-on-primary{color:var(--color-on-primary)}",
		".wrap{flex-wrap:wrap}",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("app.css lacks %s", want)
		}
	}
	if strings.Contains(css, ".gap-2") {
		t.Error("only used classes are emitted")
	}
	if strings.Count(css, ".grow{") != 1 {
		t.Error("a class is emitted once, however often it is used")
	}
	// `:grow false` adds no class; `:grow true` adds one
	if got := strings.Count(string(out.HTML), " grow"); got != 1 {
		t.Errorf("grow appears %d times in the markup, want 1", got)
	}
}

func TestAtomicClassesAreSorted(t *testing.T) {
	out := buildFile(t, "../../testdata/gen/programs/exprs.keel")
	css := string(out.CSS)
	i := strings.LastIndex(css, "label{")
	var classes []string
	for _, line := range strings.Split(css[i:], "\n")[1:] {
		if m := regexp.MustCompile(`^\.([a-z0-9-]+)\{`).FindStringSubmatch(line); m != nil {
			classes = append(classes, m[1])
		}
	}
	if len(classes) < 4 {
		t.Fatalf("expected several atomic classes, found %v", classes)
	}
	for j := 1; j < len(classes); j++ {
		if classes[j-1] >= classes[j] {
			t.Errorf("atomic classes out of order: %v", classes)
			break
		}
	}
}

func TestLiteralsAreBakedAndDynamicValuesAreBound(t *testing.T) {
	out, err := build(t, "lit", `(App
  (state :name n :type Int :init 0)
  (VStack
    (Text :text "static <b> & \"quoted\"")
    (Text :text (fmt "{}" n))
    (Button :label "off" :disabled true :on-click (set n 1))
    (Button :label "on" :disabled false :on-click (set n 2))
    (Button :label "dyn" :disabled (= n 3) :on-click (set n 3))))`)
	if err != nil {
		t.Fatal(err)
	}
	html, js := string(out.HTML), string(out.JS)
	if !strings.Contains(html, `data-k="App/VStack[0]/Text[0]">static &lt;b&gt; &amp; &#34;quoted&#34;</p>`) {
		t.Errorf("literal text is not baked and escaped:\n%s", html)
	}
	if !strings.Contains(html, `data-h-click="0" disabled>off</button>`) {
		t.Errorf("a literal :disabled true is not a boolean attribute:\n%s", html)
	}
	if !strings.Contains(html, `data-h-click="1">on</button>`) {
		t.Errorf("a literal :disabled false must add nothing:\n%s", html)
	}
	if got := strings.Count(js, "bind(["); got != 2 { // the fmt text and the dynamic :disabled
		t.Errorf("expected two bindings, got %d:\n%s", got, js)
	}
	if !strings.Contains(js, ".disabled = !!(") {
		t.Error("the dynamic :disabled is not bound as a property")
	}
}

func TestUnsupportedErrorListsEveryItem(t *testing.T) {
	err := &gen.UnsupportedError{Items: []string{"X at App/A[0]", "Y at App/B[1]"}}
	if got := err.Error(); got != "code generation does not support yet: X at App/A[0]; Y at App/B[1]" {
		t.Errorf("Error() = %q", got)
	}
}

func TestTodoGeneratesEverything(t *testing.T) {
	out := buildFile(t, "../../examples/todo.keel")
	js, html := string(out.JS), string(out.HTML)
	for _, want := range []string{"each(", "cond(", "rowOf(el,", "rowNow(", "reg(", `on(app, "submit", H)`, `on(app, "input", H)`, `on(app, "change", H)`} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js lacks %s", want)
		}
	}
	for _, want := range []string{`<!--for-->`, `<!--if-->`, `type="checkbox"`, `aria-label="Delete"`, `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M3 6h18`} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html lacks %s", want)
		}
	}
	// every template exists once, and rows and branches are templates too
	if got := strings.Count(html, "<template id="); got != 4 {
		t.Errorf("%d templates, want 4 (page, row, then, else)", got)
	}
}

func TestEverySchemaEmitterExists(t *testing.T) {
	if m := gen.MissingEmitters(); len(m) != 0 {
		t.Errorf("schema emit hooks without an emitter: %v", m)
	}
}

// The runtime is part of every page; keep it small. The budget is the
// size with comments and indentation removed, a stand-in for minifying.
func TestRuntimeSizeBudget(t *testing.T) {
	var b strings.Builder
	for _, line := range strings.Split(runtime.Source, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		b.WriteString(line)
	}
	// about 1.4 times the minified size: 3800 bytes here is about 2.7 KB
	// minified, inside the 3 KB budget of docs/compiler/runtime.md
	if got := b.Len(); got > 3800 {
		t.Errorf("runtime is %d bytes without comments and indentation, budget 3800", got)
	}
}

// Any program that checks clean must either generate or report that it is
// not supported; it must never panic.
func FuzzGenerate(f *testing.F) {
	for _, p := range programs {
		if b, err := os.ReadFile(p.file); err == nil {
			f.Add(string(b))
		}
	}
	for _, p := range testutil.Glob(f, "../../testdata/types/*.keel") {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Add(`(App (Heading :level 3 :text "x"))`)
	f.Fuzz(func(t *testing.T, s string) {
		tree, ds := syntax.Parse(ir.NewSource("f", []byte(s)))
		if len(ds) != 0 {
			return
		}
		typed, ds := check.Check(tree, theme.Default())
		if len(ds) != 0 || typed == nil {
			return
		}
		_, _ = gen.Generate(typed, theme.Default())
	})
}
