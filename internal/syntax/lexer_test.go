package syntax

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
)

func render(toks []Token) string {
	var parts []string
	for _, t := range toks {
		var s string
		switch t.Kind {
		case EOF:
			s = "EOF"
		case LParen:
			s = "("
		case RParen:
			s = ")"
		case Int:
			s = fmt.Sprintf("INT:%d", t.Int)
		case Str:
			s = fmt.Sprintf("STR:%q", t.Text)
		case Keyword:
			s = "KW:" + t.Text
		case Ident:
			s = "ID:" + t.Text
		}
		if t.Bad {
			s += "!"
		}
		parts = append(parts, s)
	}
	return strings.Join(parts, " ")
}

func lex(text string) (string, []diag.Diagnostic) {
	src := ir.NewSource("t.keel", []byte(text))
	sink := diag.NewSink()
	toks := Lex(src, sink)
	return render(toks), sink.All()
}

func codes(ds []diag.Diagnostic) string {
	var c []string
	for _, d := range ds {
		c = append(c, d.Code)
	}
	return strings.Join(c, ",")
}

func TestLexTokens(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "EOF"},
		{"  \t\r\n ", "EOF"},
		{"()", "( ) EOF"},
		{"(Text :text \"hi\")", `( ID:Text KW:text STR:"hi" ) EOF`},
		{"42 -3 0", "INT:42 INT:-3 INT:0 EOF"},
		{"9007199254740991 -9007199254740991", "INT:9007199254740991 INT:-9007199254740991 EOF"},
		{"add-todo empty? _x x2", "ID:add-todo ID:empty? ID:_x ID:x2 EOF"},
		{"true false", "ID:true ID:false EOF"},
		{"+ - * / = != < <= > >=", "ID:+ ID:- ID:* ID:/ ID:= ID:!= ID:< ID:<= ID:> ID:>= EOF"},
		{"(- 5 1)", "( ID:- INT:5 INT:1 ) EOF"},
		{"(-5)", "( INT:-5 ) EOF"},
		{`"a\nb" "q\"q" "b\\s"`, `STR:"a\nb" STR:"q\"q" STR:"b\\s" EOF`},
		{"\"two\nlines\"", `STR:"two\nlines" EOF`},
		{":on-click :a", "KW:on-click KW:a EOF"},
		{"é", "EOF"}, // reported; see TestLexErrors
	}
	for _, c := range cases {
		got, _ := lex(c.in)
		if got != c.want {
			t.Errorf("lex(%q)\n got  %s\n want %s", c.in, got, c.want)
		}
	}
}

func TestLexErrors(t *testing.T) {
	cases := []struct {
		name, in, toks, codes string
	}{
		{"unexpected char", "(a @ b)", "( ID:a ID:b ) EOF", "E0001"},
		{"non-ascii char", "é", "EOF", "E0001"},
		{"invalid utf8", "\xff", "EOF", "E0001"},
		{"lone colon", ": a", "ID:a EOF", "E0001"},
		{"lone bang", "!", "EOF", "E0001"},
		{"leading dot", ".done", "ID:done EOF", "E0001"},
		{"float", "(f 0.5)", "( ID:f INT:0! ) EOF", "E0001"},
		{"malformed int", "3abc", "INT:0! EOF", "E0001"},
		{"int out of range", "9007199254740992", "INT:0! EOF", "E0001"},
		{"huge int", "99999999999999999999999", "INT:0! EOF", "E0001"},
		{"negative out of range", "-9007199254740992", "INT:0! EOF", "E0001"},
		{"unterminated string", `"abc`, `STR:"abc"! EOF`, "E0002"},
		{"trailing backslash", `"abc\`, `STR:"abc"! EOF`, "E0002"},
		{"bad escape", `"a\tb"`, `STR:"atb"! EOF`, "E0002"},
		{"dotted ident", "t.done", "ID:t.done! EOF", "E0003"},
		{"long dotted ident", "a.b.c", "ID:a.b.c! EOF", "E0003"},
	}
	for _, c := range cases {
		toks, ds := lex(c.in)
		if toks != c.toks {
			t.Errorf("%s: lex(%q)\n got  %s\n want %s", c.name, c.in, toks, c.toks)
		}
		if codes(ds) != c.codes {
			t.Errorf("%s: codes = %q, want %q (%v)", c.name, codes(ds), c.codes, ds)
		}
	}
}

func TestLexDiagnosticDetails(t *testing.T) {
	_, ds := lex("(x t.done)")
	if len(ds) != 1 || ds[0].Fix == nil || ds[0].Fix.Suggestion != "(field t done)" {
		t.Fatalf("E0003 diagnostics = %+v", ds)
	}
	if ds[0].Span.Start != 3 || ds[0].Span.End != 9 {
		t.Errorf("span = %+v", ds[0].Span)
	}
	_, ds = lex(`"abc`)
	if ds[0].Span.Start != 0 || ds[0].Span.End != 4 || ds[0].Expected != `"` {
		t.Errorf("E0002 = %+v", ds[0])
	}
}

func TestLexerNeverStopsEarly(t *testing.T) {
	toks, ds := lex("@ # $ (ok) %")
	if toks != "( ID:ok ) EOF" || len(ds) != 4 {
		t.Errorf("toks=%s diags=%d", toks, len(ds))
	}
}

func FuzzLex(f *testing.F) {
	for _, s := range []string{"", "(a :b \"c\")", "t.done", "\"\\", "-9007199254740992", "(((", ":", "0.5"} {
		f.Add(s)
	}
	for _, p := range []string{"../../examples/counter.keel", "../../examples/todo.keel", "../../examples/kanban.keel"} {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(string(b))
		}
	}
	f.Fuzz(func(t *testing.T, s string) {
		src := ir.NewSource("f", []byte(s))
		toks := Lex(src, diag.NewSink())
		if len(toks) == 0 || toks[len(toks)-1].Kind != EOF {
			t.Fatal("token stream must end with EOF")
		}
		prev := 0
		for _, tk := range toks {
			if tk.Span.Start < prev || tk.Span.End < tk.Span.Start || tk.Span.End > len(s) {
				t.Fatalf("bad span %+v for %q", tk.Span, s)
			}
			prev = tk.Span.End
		}
	})
}
