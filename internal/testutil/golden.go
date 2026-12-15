// Package testutil holds helpers shared by tests.
package testutil

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// UpdateEnv, when set to "1", makes Golden rewrite files instead of
// comparing. Usage: KEEL_UPDATE_GOLDEN=1 go test ./...
const UpdateEnv = "KEEL_UPDATE_GOLDEN"

// Golden compares got with the file at path, or rewrites the file when
// KEEL_UPDATE_GOLDEN=1.
func Golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if os.Getenv(UpdateEnv) == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing golden %s (run with %s=1 to create): %v", path, UpdateEnv, err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("golden mismatch for %s (run with %s=1 to update)\n--- got ---\n%s\n--- want ---\n%s", path, UpdateEnv, got, want)
	}
}

// Glob returns the files matching pattern, failing the test on error.
func Glob(t testing.TB, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	return files
}
