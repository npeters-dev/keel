package diag

import (
	"fmt"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
)

// renameFix builds a fix that replaces span with text.
func renameFix(sp ir.Span, text string) *Fix {
	return &Fix{
		Kind:       "rename",
		Message:    "did you mean " + text + "?",
		Suggestion: text,
		Edits:      []Edit{{Start: sp.Start, End: sp.End, Text: text}},
	}
}

// E0101 unknown kind. replace is the span of the head identifier and
// suggest the closest legal head (may be empty).
func E0101UnknownKind(src *ir.Source, sp, replace ir.Span, head, where string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0101", sp, fmt.Sprintf("unknown kind %q in %s", head, where))
	d.Found = head
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(replace, suggest)
	}
	return d
}

// E0102 unknown prop. replace is the span of the `:key` token and suggest
// the closest legal prop written with its colon (may be empty).
func E0102UnknownProp(src *ir.Source, sp ir.Span, kind, key string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0102", sp, fmt.Sprintf("%s has no prop :%s", kind, key))
	d.Found = ":" + key
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(sp, suggest)
		d.Fix.Prop = ":" + key
	}
	return d
}

// E0103 missing required prop.
func E0103MissingProp(src *ir.Source, sp ir.Span, kind, key, typ string) Diagnostic {
	d := New(src, "E0103", sp, fmt.Sprintf("%s requires :%s (%s)", kind, key, typ))
	d.Expected = ":" + key
	return d
}

// A0101 missing accessible name.
func A0101MissingName(src *ir.Source, sp ir.Span, kind, key string) Diagnostic {
	d := New(src, "A0101", sp, fmt.Sprintf("%s needs an accessible name: add :%s", kind, key))
	d.Expected = ":" + key
	return d
}

// E0104 a node is not allowed in this position (a child slot or a prop
// value). what describes the node, where the position.
func E0104NotAllowed(src *ir.Source, sp ir.Span, what, where string, legal []string) Diagnostic {
	d := New(src, "E0104", sp, fmt.Sprintf("%s is not allowed in %s", what, where))
	d.Found = what
	d.Legal = legal
	return d
}

// E0105 too few children.
func E0105TooFew(src *ir.Source, sp ir.Span, kind, role string, min, got int, legal []string) Diagnostic {
	d := New(src, "E0105", sp, fmt.Sprintf("%s needs at least %d in slot %q, found %d", kind, min, role, got))
	d.Expected = fmt.Sprintf("at least %d", min)
	d.Found = fmt.Sprintf("%d", got)
	d.Legal = legal
	return d
}

// E0106 too many children.
func E0106TooMany(src *ir.Source, sp ir.Span, kind, role string, max int) Diagnostic {
	d := New(src, "E0106", sp, fmt.Sprintf("%s allows at most %d in slot %q", kind, max, role))
	d.Expected = fmt.Sprintf("at most %d", max)
	return d
}

// E0107 children out of order.
func E0107OutOfOrder(src *ir.Source, sp ir.Span, kind, what, role string, order []string) Diagnostic {
	d := New(src, "E0107", sp, fmt.Sprintf("%s is out of order in %s: it belongs in slot %q, which comes earlier (order: %s)", what, kind, role, strings.Join(order, ", ")))
	d.Found = what
	d.Legal = order
	return d
}

// E0108 file structure violation.
func E0108FileStructure(src *ir.Source, sp ir.Span, msg string) Diagnostic {
	return New(src, "E0108", sp, msg)
}

// E0109 duplicate :id. first is a human position such as "3:5".
func E0109DuplicateID(src *ir.Source, sp ir.Span, id, first string) Diagnostic {
	d := New(src, "E0109", sp, fmt.Sprintf("duplicate :id %q (first used at %s)", id, first))
	d.Found = id
	return d
}

// E0110 duplicate declaration name.
func E0110DuplicateName(src *ir.Source, sp ir.Span, kind, name, first string) Diagnostic {
	d := New(src, "E0110", sp, fmt.Sprintf("%s name %q is already declared (first at %s)", kind, name, first))
	d.Found = name
	return d
}

// E0207 a literal is required here. what names the position.
func E0207LiteralRequired(src *ir.Source, sp ir.Span, what, expected string) Diagnostic {
	d := New(src, "E0207", sp, fmt.Sprintf("%s must be a literal: %s", what, expected))
	d.Expected = expected
	return d
}

// E0302 wrong token form: an Int where a symbol is needed, or the reverse.
func E0302WrongTokenForm(src *ir.Source, sp ir.Span, category, expected, found string) Diagnostic {
	d := New(src, "E0302", sp, fmt.Sprintf("token category %s is keyed by %s, found %s", category, expected, found))
	d.Expected = expected
	d.Found = found
	return d
}

// E0311 invalid token value (it cannot be written into a CSS declaration).
func E0311InvalidTokenValue(src *ir.Source, sp ir.Span, reason string) Diagnostic {
	return New(src, "E0311", sp, "invalid token value: "+reason)
}

// E0110 variant: the name is reserved by the language.
func E0110ReservedName(src *ir.Source, sp ir.Span, kind, name string) Diagnostic {
	d := New(src, "E0110", sp, fmt.Sprintf("%s name %q is built in and cannot be declared", kind, name))
	d.Found = name
	return d
}
