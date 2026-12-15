package diag

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
)

// E0001 unexpected character.
func E0001Char(src *ir.Source, sp ir.Span, found string) Diagnostic {
	d := New(src, "E0001", sp, fmt.Sprintf("unexpected character %s", found))
	d.Found = found
	return d
}

// E0001 variant with a custom message (integer range, malformed number,
// floats, nesting depth).
func E0001Msg(src *ir.Source, sp ir.Span, msg string) Diagnostic {
	return New(src, "E0001", sp, msg)
}

// E0002 unterminated string.
func E0002Unterminated(src *ir.Source, sp ir.Span) Diagnostic {
	d := New(src, "E0002", sp, "unterminated string: missing closing \"")
	d.Expected = "\""
	d.Found = "end of file"
	return d
}

// E0002 variant for an unknown escape sequence.
func E0002BadEscape(src *ir.Source, sp ir.Span, esc string) Diagnostic {
	d := New(src, "E0002", sp, fmt.Sprintf("unknown escape sequence %s in string", esc))
	d.Legal = []string{`\"`, `\\`, `\n`}
	d.Found = esc
	return d
}

// E0003 dot in identifier. text is the whole dotted run, such as "t.done".
func E0003DotInIdent(src *ir.Source, sp ir.Span, text string) Diagnostic {
	parts := strings.Split(text, ".")
	fixed := parts[0]
	for _, p := range parts[1:] {
		fixed = "(field " + fixed + " " + p + ")"
	}
	d := New(src, "E0003", sp, fmt.Sprintf("%s: field access is written %s; dots are not part of identifiers", text, fixed))
	d.Found = text
	d.Fix = &Fix{
		Kind:       "replace",
		Message:    "use the field form",
		Suggestion: fixed,
		Edits:      []Edit{{Start: sp.Start, End: sp.End, Text: fixed}},
	}
	return d
}

// E0004 unclosed parenthesis. open is the outermost unclosed `(`; forms
// lists every unclosed form, outermost first, as "head at line:col".
func E0004Unclosed(src *ir.Source, open ir.Span, forms []string, eof int) Diagnostic {
	n := len(forms)
	line, col := src.Position(open.Start)
	d := New(src, "E0004", open, fmt.Sprintf("unclosed ( opened at %d:%d: %d closing ) missing at end of file", line, col, n))
	noun := "parentheses"
	if n == 1 {
		noun = "parenthesis"
	}
	d.Expected = strings.Repeat(")", n)
	d.Found = "end of file"
	d.Legal = forms
	d.Fix = &Fix{
		Kind:       "insert",
		Message:    fmt.Sprintf("insert %d closing %s at the end of the file", n, noun),
		Suggestion: strings.Repeat(")", n),
		Edits:      []Edit{{Start: eof, End: eof, Text: strings.Repeat(")", n)}},
	}
	return d
}

// E0005 unexpected closing parenthesis.
func E0005Unexpected(src *ir.Source, sp ir.Span) Diagnostic {
	d := New(src, "E0005", sp, "unexpected ): there is no matching (")
	d.Fix = &Fix{
		Kind:    "delete",
		Message: "remove the extra )",
		Edits:   []Edit{{Start: sp.Start, End: sp.End, Text: ""}},
	}
	return d
}

// E0006 missing head identifier. found describes what was there instead.
func E0006ExpectedHead(src *ir.Source, sp ir.Span, found string) Diagnostic {
	d := New(src, "E0006", sp, fmt.Sprintf("expected a head identifier after (, found %s", found))
	d.Expected = "identifier"
	d.Found = found
	return d
}

// E0007 keyword without a value.
func E0007MissingValue(src *ir.Source, sp ir.Span, key string) Diagnostic {
	d := New(src, "E0007", sp, fmt.Sprintf("prop :%s has no value", key))
	d.Expected = "a node after :" + key
	return d
}

// E0008 prop after a child.
func E0008PropAfterChild(src *ir.Source, sp ir.Span, key string) Diagnostic {
	d := New(src, "E0008", sp, fmt.Sprintf("prop :%s comes after a child: all props must come before all children", key))
	d.Fix = &Fix{
		Kind:       "reorder",
		Message:    "move props before children (keel fmt does this)",
		Prop:       ":" + key,
		Suggestion: "props first, then children",
	}
	return d
}

// E0009 duplicate prop.
func E0009DuplicateProp(src *ir.Source, sp ir.Span, key string) Diagnostic {
	d := New(src, "E0009", sp, fmt.Sprintf("duplicate prop :%s", key))
	d.Found = ":" + key
	return d
}

// Quote renders a rune for use in messages.
func Quote(r rune) string { return strconv.QuoteRune(r) }
