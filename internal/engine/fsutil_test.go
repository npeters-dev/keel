package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAtomicWriteLeavesTheOriginalWhenTheRenameFails(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "app.keel")
	if err := os.WriteFile(target, []byte("original"), 0o640); err != nil {
		t.Fatal(err)
	}
	defer func(old func(string, string) error) { renameFile = old }(renameFile)
	renameFile = func(string, string) error { return errors.New("simulated crash") }

	if err := writeFileAtomic(target, []byte("new content")); err == nil {
		t.Fatal("expected the simulated failure")
	}
	if got, _ := os.ReadFile(target); string(got) != "original" {
		t.Errorf("the original was damaged: %q", got)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestAtomicWriteKeepsModeAndCreatesDirectories(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "app.keel")
	if err := os.WriteFile(target, []byte("a"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := writeFileAtomic(target, []byte("b")); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(target); st.Mode().Perm() != 0o640 {
		t.Errorf("mode %v", st.Mode().Perm())
	}
	deep := filepath.Join(dir, "a", "b", "c.txt")
	if err := writeFileAtomic(deep, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(deep); string(got) != "x" {
		t.Errorf("%q", got)
	}
}

func TestWithin(t *testing.T) {
	for p, want := range map[string]bool{"/r": true, "/r/a": true, "/r/a/../b": true, "/rr": false, "/": false, "/r/..": false} {
		if got := within("/r", filepath.Clean(p)); got != want {
			t.Errorf("within(/r, %s) = %v", p, got)
		}
	}
}
