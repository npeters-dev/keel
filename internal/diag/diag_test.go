package diag

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/ir"
)

func TestCatalogCodes(t *testing.T) {
	re := regexp.MustCompile(`^[EWAK][0-9]{4}$`)
	seen := map[string]bool{}
	for _, c := range Codes() {
		if !re.MatchString(c) {
			t.Errorf("malformed code %q", c)
		}
		if seen[c] {
			t.Errorf("duplicate code %q", c)
		}
		seen[c] = true
		e, _ := Lookup(c)
		if e.Title == "" || e.Severity == "" {
			t.Errorf("%s: incomplete catalog entry", c)
		}
	}
	for i := 1; i <= 9; i++ {
		code := "E000" + string(rune('0'+i))
		if !seen[code] {
			t.Errorf("step 1 requires %s in the catalog", code)
		}
	}
}

func TestNewPanicsOnUnknownCode(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	New(ir.NewSource("t", nil), "E9999", ir.Span{}, "x")
}

func TestSinkLimitAndSort(t *testing.T) {
	src := ir.NewSource("t", []byte(strings.Repeat("x", 500)))
	s := NewSink()
	for i := 200; i > 0; i-- {
		s.Add(New(src, "E0001", ir.Span{Start: i, End: i + 1}, "m"))
	}
	all := s.All()
	if len(all) != Limit {
		t.Fatalf("got %d diagnostics, want limit %d", len(all), Limit)
	}
	for i := 1; i < len(all); i++ {
		if all[i-1].Span.Start > all[i].Span.Start {
			t.Fatal("not sorted by offset")
		}
	}
}

func TestSpanAndJSON(t *testing.T) {
	src := ir.NewSource("t", []byte("(a\n  b)"))
	d := E0001Char(src, ir.Span{Start: 5, End: 6}, "'b'")
	if d.Span.Line != 2 || d.Span.Col != 3 || d.Span.EndLine != 2 || d.Span.EndCol != 4 {
		t.Errorf("span = %+v", d.Span)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"code":"E0001"`, `"severity":"error"`, `"line":2`} {
		if !strings.Contains(string(b), key) {
			t.Errorf("json %s lacks %s", b, key)
		}
	}
	if HasErrors(nil) || !HasErrors([]Diagnostic{d}) {
		t.Error("HasErrors wrong")
	}
}

func TestE0003Fix(t *testing.T) {
	src := ir.NewSource("t", []byte("(x a.b.c)"))
	d := E0003DotInIdent(src, ir.Span{Start: 3, End: 8}, "a.b.c")
	if d.Fix == nil || d.Fix.Suggestion != "(field (field a b) c)" {
		t.Fatalf("fix = %+v", d.Fix)
	}
	e := d.Fix.Edits[0]
	if e.Start != 3 || e.End != 8 || e.Text != "(field (field a b) c)" {
		t.Errorf("edit = %+v", e)
	}
}

func TestE0004Fix(t *testing.T) {
	src := ir.NewSource("t", []byte("(a (b"))
	d := E0004Unclosed(src, ir.Span{Start: 0, End: 1}, []string{"a at 1:1", "b at 1:4"}, 5)
	if d.Expected != "))" || d.Fix.Edits[0].Text != "))" || d.Fix.Edits[0].Start != 5 {
		t.Errorf("diag = %+v", d)
	}
}
