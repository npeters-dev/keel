package engine_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

func TestPathsAreConfinedToTheRoot(t *testing.T) {
	p, dir := counter(t)
	outside := filepath.Join(filepath.Dir(dir), "outside.keel")
	if err := os.WriteFile(outside, []byte("(App)"), 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(outside)
	if err := os.Symlink(outside, filepath.Join(dir, "link.keel")); err != nil {
		t.Skip("symlinks are not available")
	}

	for _, file := range []string{"../outside.keel", outside, "link.keel", "sub/../../outside.keel"} {
		if e := callErr(t, p, "check", map[string]any{"file": file}); e.Code != engine.CodeOutside {
			t.Errorf("check %q: %s, want K0002", file, e.Code)
		}
	}
	if e := callErr(t, p, "write", map[string]any{"file": "../x.keel", "source": "(App)"}); e.Code != engine.CodeOutside {
		t.Errorf("write outside: %s", e.Code)
	}
	if e := callErr(t, p, "check", map[string]any{"file": "notes.txt"}); e.Code != engine.CodeInput {
		t.Errorf("a file that is not .keel: %s", e.Code)
	}
	if e := callErr(t, p, "check", map[string]any{"file": "missing.keel"}); e.Code != engine.CodeNoFile {
		t.Errorf("missing file: %s", e.Code)
	}
}

func TestWriteThroughSymlinkedDirectoryIsRefused(t *testing.T) {
	p, dir := counter(t)
	other := t.TempDir()
	if err := os.Symlink(other, filepath.Join(dir, "escape")); err != nil {
		t.Skip("symlinks are not available")
	}
	if e := callErr(t, p, "write", map[string]any{"file": "escape/new.keel", "source": "(App)"}); e.Code != engine.CodeOutside {
		t.Errorf("code %s", e.Code)
	}
	if _, err := os.Stat(filepath.Join(other, "new.keel")); err == nil {
		t.Error("a file was written outside the root")
	}
}

func TestDefaultFile(t *testing.T) {
	p, _ := counter(t)
	r := call(t, p, "check", nil).(*engine.CheckResult)
	if !r.OK || r.SourceHash == "" {
		t.Errorf("%+v", r)
	}

	p, _ = project(t, map[string]string{"a.keel": example(t, "counter"), "b.keel": example(t, "todo")})
	e := callErr(t, p, "check", nil)
	if e.Code != engine.CodeInput || !strings.Contains(e.Message, "several") {
		t.Errorf("two apps: %v", e)
	}

	p, _ = project(t, map[string]string{"types.keel": "(type :name T (Record :a Int))", "app.keel": example(t, "counter")})
	if r := call(t, p, "check", nil).(*engine.CheckResult); !r.OK {
		t.Errorf("a library file next to the app is not a second app: %+v", r)
	}

	p, _ = project(t, map[string]string{"types.keel": "(type :name T (Record :a Int))"})
	if e := callErr(t, p, "check", nil); e.Code != engine.CodeInput {
		t.Errorf("no app: %v", e)
	}
}

func TestUnknownOpAndStrictInput(t *testing.T) {
	p, _ := counter(t)
	e := callErr(t, p, "frobnicate", nil)
	if e.Code != engine.CodeUnknownOp {
		t.Errorf("%v", e)
	}
	if d, _ := e.Detail.(map[string][]string); len(d["ops"]) != len(engine.Ops()) {
		t.Errorf("the error should list the ops: %v", e.Detail)
	}
	e = callErr(t, p, "check", map[string]any{"fil": "counter.keel"})
	if e.Code != engine.CodeInput || !strings.Contains(e.Message, "fil") {
		t.Errorf("%v", e)
	}
	if d, _ := e.Detail.(map[string][]string); len(d["legal"]) != 1 || d["legal"][0] != "file" {
		t.Errorf("legal fields not listed: %v", e.Detail)
	}
	if _, err := p.Call("check", []byte(`{"file":"counter.keel"} {}`)); err == nil || err.Code != engine.CodeInput {
		t.Errorf("trailing data: %v", err)
	}
	if _, err := p.Call("check", []byte(`{"file":3}`)); err == nil || err.Code != engine.CodeInput {
		t.Errorf("wrong type: %v", err)
	}
}

func TestLoadIsCachedByContentHash(t *testing.T) {
	p, dir := counter(t)
	a, _ := p.Load("counter.keel")
	b, _ := p.Load("counter.keel")
	if a != b {
		t.Error("an unchanged file should come from the cache")
	}
	if err := os.WriteFile(filepath.Join(dir, "counter.keel"), []byte("(App)"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, _ := p.Load("counter.keel")
	if c == a || c.Hash == a.Hash {
		t.Error("a changed file must be analyzed again")
	}
}
