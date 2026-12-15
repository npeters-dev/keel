package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/npeters-dev/keel/internal/engine"
)

func example(t testing.TB, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../examples/" + name + ".keel")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// project writes files into a temporary directory and opens it.
func project(t testing.TB, files map[string]string, opts ...engine.Options) (*engine.Project, string) {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var o engine.Options
	if len(opts) > 0 {
		o = opts[0]
	}
	p, err := engine.Open(dir, o)
	if err != nil {
		t.Fatal(err)
	}
	return p, dir
}

func counter(t testing.TB) (*engine.Project, string) {
	return project(t, map[string]string{"counter.keel": example(t, "counter")})
}

func call(t testing.TB, p *engine.Project, op string, in map[string]any) engine.Result {
	t.Helper()
	raw, _ := json.Marshal(in)
	res, err := p.Call(op, raw)
	if err != nil {
		t.Fatalf("%s: unexpected error %v (%v)", op, err, err.Detail)
	}
	return res
}

func callErr(t testing.TB, p *engine.Project, op string, in map[string]any) *engine.Error {
	t.Helper()
	raw, _ := json.Marshal(in)
	res, err := p.Call(op, raw)
	if err == nil {
		t.Fatalf("%s: expected an error, got %#v", op, res)
	}
	return err
}

func readFile(t testing.TB, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustMutation(t testing.TB, r engine.Result) *engine.MutationResult {
	t.Helper()
	m, ok := r.(*engine.MutationResult)
	if !ok {
		t.Fatalf("not a mutation result: %T", r)
	}
	return m
}

func codes(ds []engine.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return out
}

func readFileErr(dir, name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }

// assertNoTempFiles fails if an atomic write left a temporary file.
func assertNoTempFiles(t testing.TB, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(d.Name(), ".tmp") {
			t.Errorf("temporary file left behind: %s", p)
		}
		return nil
	})
}

func parseTime(s string) (time.Time, error) { return time.Parse(time.RFC3339Nano, s) }
