package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/engine"
)

func TestTrace(t *testing.T) {
	tracePath := filepath.Join(t.TempDir(), "trace.jsonl")
	p, _ := project(t, map[string]string{"counter.keel": example(t, "counter")}, engine.Options{TracePath: tracePath})

	h := call(t, p, "check", nil).(*engine.CheckResult).SourceHash
	call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `42`, "ifHash": h})             // rejected
	call(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"SECRET LABEL"`, "ifHash": h}) // applied
	callErr(t, p, "patch", map[string]any{"path": button + "/:label", "form": `"x"`, "ifHash": h})         // stale
	callErr(t, p, "nope", nil)

	raw, err := os.ReadFile(tracePath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "SECRET LABEL") || strings.Contains(string(raw), "Increment") {
		t.Error("the trace must never contain source text")
	}
	var lines []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %q", l)
		}
		lines = append(lines, m)
	}
	if len(lines) != 5 {
		t.Fatalf("%d lines, want 5:\n%s", len(lines), raw)
	}
	check, rejected, applied, stale, unknown := lines[0], lines[1], lines[2], lines[3], lines[4]
	if check["op"] != "check" || check["ok"] != true || check["file"] != "counter.keel" || check["hashBefore"] != h {
		t.Errorf("check: %v", check)
	}
	if rejected["ok"] != false || rejected["applied"] != false || rejected["hashAfter"] != "" {
		t.Errorf("rejected: %v", rejected)
	}
	if cs, _ := rejected["codes"].([]any); len(cs) == 0 {
		t.Errorf("rejected should carry its diagnostic codes: %v", rejected)
	}
	if applied["ok"] != true || applied["applied"] != true || applied["hashBefore"] != h || applied["hashAfter"] == "" || applied["hashAfter"] == h {
		t.Errorf("applied: %v", applied)
	}
	if stale["errorCode"] != "K0001" || stale["ok"] != false {
		t.Errorf("stale: %v", stale)
	}
	if unknown["errorCode"] != "K0006" || unknown["op"] != "nope" {
		t.Errorf("unknown: %v", unknown)
	}
	for _, l := range lines {
		if _, err := parseTime(l["ts"].(string)); err != nil {
			t.Errorf("ts %v: %v", l["ts"], err)
		}
		if _, ok := l["ms"].(float64); !ok {
			t.Errorf("ms missing: %v", l)
		}
	}
}

func TestNoTraceByDefault(t *testing.T) {
	p, dir := counter(t)
	call(t, p, "check", nil)
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("unexpected files: %v", entries)
	}
}
