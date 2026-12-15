package engine

import (
	"testing"

	"github.com/npeters-dev/keel/internal/diag"
)

func fixOf(code string, edits ...diag.Edit) diag.Diagnostic {
	return diag.Diagnostic{Code: code, Severity: diag.Error, Fix: &diag.Fix{Kind: "rename", Message: "fix " + code, Edits: edits}}
}

func TestApplyFixesSkipsOverlappingFixesUntilTheNextRound(t *testing.T) {
	text := []byte("0123456789")
	ds := []diag.Diagnostic{
		fixOf("A", diag.Edit{Start: 2, End: 5, Text: "xx"}),
		fixOf("B", diag.Edit{Start: 4, End: 6, Text: "y"}), // overlaps A: waits
		fixOf("C", diag.Edit{Start: 7, End: 8, Text: "zzz"}),
		fixOf("D", diag.Edit{Start: 7, End: 7, Text: "!"}), // same place as C: waits
		fixOf("E", diag.Edit{Start: 0, End: 0, Text: ">"}),
	}
	got, applied := applyFixes(text, ds, nil, "", 1)
	if string(got) != ">01xx56zzz89" {
		t.Errorf("text %q", got)
	}
	var codes string
	for _, a := range applied {
		codes += a.Code
	}
	if codes != "EAC" {
		t.Errorf("applied %q", codes)
	}
}

func TestApplyFixesFiltersAndIgnoresBadEdits(t *testing.T) {
	text := []byte("abcdef")
	withPath := func(code, path string, e diag.Edit) diag.Diagnostic {
		d := fixOf(code, e)
		d.Path = path
		return d
	}
	ds := []diag.Diagnostic{
		withPath("A", "App/VStack[0]", diag.Edit{Start: 0, End: 1, Text: "X"}),
		withPath("B", "App/VStack[0]/Text[0]", diag.Edit{Start: 2, End: 3, Text: "Y"}),
		withPath("C", "App/VStack[1]", diag.Edit{Start: 4, End: 5, Text: "Z"}),
		withPath("D", "App/VStack[0]", diag.Edit{Start: 4, End: 99, Text: "!"}), // beyond the text
		withPath("E", "App/VStack[0]", diag.Edit{Start: 3, End: 2, Text: "!"}),  // reversed
		{Code: "F", Severity: diag.Error},                                       // no fix at all
		{Code: "G", Severity: diag.Error, Fix: &diag.Fix{Kind: "note"}},         // no edits
	}
	got, applied := applyFixes(text, ds, nil, "App/VStack[0]", 3)
	if string(got) != "XbYdef" || len(applied) != 2 || applied[0].Round != 3 {
		t.Errorf("by path: %q %+v", got, applied)
	}
	got, applied = applyFixes(text, ds, map[string]bool{"C": true}, "", 1)
	if string(got) != "abcdZf" || len(applied) != 1 || applied[0].Code != "C" {
		t.Errorf("by code: %q %+v", got, applied)
	}
	// a path filter matches whole segments: #form2 is not below #form
	ds = append(ds,
		withPath("H", "#form2", diag.Edit{Start: 5, End: 6, Text: "W"}),
		withPath("I", "#form", diag.Edit{Start: 4, End: 5, Text: "V"}),
		withPath("J", "#form/Button[0]", diag.Edit{Start: 1, End: 2, Text: "U"}))
	got, applied = applyFixes(text, ds, nil, "#form", 1)
	if string(got) != "aUcdVf" || len(applied) != 2 {
		t.Errorf("segment match: %q %+v", got, applied)
	}
}

func TestAFixWithSeveralEditsIsAppliedWhole(t *testing.T) {
	text := []byte("a(b)c")
	d := fixOf("M", diag.Edit{Start: 1, End: 2, Text: "["}, diag.Edit{Start: 3, End: 4, Text: "]"})
	got, applied := applyFixes(text, []diag.Diagnostic{d}, nil, "", 1)
	if string(got) != "a[b]c" || len(applied) != 1 {
		t.Errorf("%q %+v", got, applied)
	}
}
