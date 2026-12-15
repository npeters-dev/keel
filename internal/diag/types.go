package diag

import (
	"fmt"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
)

func quoteAll(ss []string) string {
	q := make([]string, len(ss))
	for i, s := range ss {
		q[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(q, ", ")
}

// E0201 type mismatch. hint may add a remedy.
func E0201TypeMismatch(src *ir.Source, sp ir.Span, expected, found, hint string) Diagnostic {
	msg := fmt.Sprintf("type mismatch: expected %s, found %s", expected, found)
	if hint != "" {
		msg += " (" + hint + ")"
	}
	d := New(src, "E0201", sp, msg)
	d.Expected, d.Found = expected, found
	return d
}

// E0202 unresolved reference. what is "name" or "type".
func E0202Unresolved(src *ir.Source, sp ir.Span, what, name string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0202", sp, fmt.Sprintf("unknown %s %q", what, name))
	d.Found = name
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(sp, suggest)
	}
	return d
}

// E0202Variant is E0202 for a bare name where a value of an enum type was
// expected and the name is one of its variants: the fix is to write it as
// (sym name).
func E0202Variant(src *ir.Source, sp ir.Span, name, enum string, legal []string) Diagnostic {
	d := E0202Unresolved(src, sp, "name", name, legal, "")
	d.Message += fmt.Sprintf(": %q is a variant of %s, written (sym %s)", name, enum, name)
	d.Fix = &Fix{
		Kind:       "wrap",
		Message:    "enum values are written (sym " + name + ")",
		Suggestion: "(sym " + name + ")",
		Edits:      []Edit{{Start: sp.Start, End: sp.End, Text: "(sym " + name + ")"}},
	}
	return d
}

// E0203 field access on a value that is not a record.
func E0203NotRecord(src *ir.Source, sp ir.Span, found string) Diagnostic {
	d := New(src, "E0203", sp, fmt.Sprintf("field access needs a record, found %s", found))
	d.Expected = "record"
	d.Found = found
	return d
}

// E0204 unknown field of a record type.
func E0204UnknownField(src *ir.Source, sp ir.Span, rec, field string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0204", sp, fmt.Sprintf("%s has no field %q", rec, field))
	d.Found = field
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(sp, suggest)
	}
	return d
}

// E0205 non-exhaustive match.
func E0205NonExhaustive(src *ir.Source, sp ir.Span, missing []string) Diagnostic {
	d := New(src, "E0205", sp, fmt.Sprintf("match is not exhaustive: missing %s", quoteAll(missing)))
	d.Legal = missing
	return d
}

// E0206 unknown variant (of an enum, or of a closed symbol set).
func E0206UnknownVariant(src *ir.Source, sp ir.Span, variant, owner string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0206", sp, fmt.Sprintf("%s has no variant %q", owner, variant))
	d.Found = variant
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(sp, suggest)
	}
	return d
}

// E0208 an empty or untyped literal needs an expected type.
func E0208NeedsExpected(src *ir.Source, sp ir.Span, what, hint string) Diagnostic {
	return New(src, "E0208", sp, fmt.Sprintf("%s needs an expected type: %s", what, hint))
}

// E0210 fmt placeholder count mismatch.
func E0210FmtCount(src *ir.Source, sp ir.Span, placeholders, args int) Diagnostic {
	d := New(src, "E0210", sp, fmt.Sprintf("fmt has %d {} placeholder(s) but %d argument(s)", placeholders, args))
	d.Expected = fmt.Sprintf("%d argument(s)", placeholders)
	d.Found = fmt.Sprintf("%d", args)
	return d
}

// E0211 fmt argument that cannot be displayed.
func E0211NotDisplayable(src *ir.Source, sp ir.Span, found string) Diagnostic {
	d := New(src, "E0211", sp, fmt.Sprintf("fmt can display Int, Str, Bool and enum values, found %s", found))
	d.Expected = "Int, Str, Bool or an enum"
	d.Found = found
	return d
}

// E0212 wrong number of arguments in an action call.
func E0212ArgCount(src *ir.Source, sp ir.Span, action string, expected, found int) Diagnostic {
	d := New(src, "E0212", sp, fmt.Sprintf("action %s takes %d argument(s), found %d", action, expected, found))
	d.Expected = fmt.Sprintf("%d", expected)
	d.Found = fmt.Sprintf("%d", found)
	return d
}

// E0213 record literal missing fields.
func E0213MissingFields(src *ir.Source, sp ir.Span, rec string, missing []string) Diagnostic {
	d := New(src, "E0213", sp, fmt.Sprintf("record literal of %s is missing %s", rec, quoteAll(missing)))
	d.Legal = missing
	return d
}

// E0215 duplicate match case.
func E0215DuplicateCase(src *ir.Source, sp ir.Span, variant string) Diagnostic {
	d := New(src, "E0215", sp, fmt.Sprintf("match already has a case for %q", variant))
	d.Found = variant
	return d
}

// E0301 token key not in the theme's scale. cats are the categories that
// were searched and legal the keys written as in source.
func E0301TokenNotInScale(src *ir.Source, sp ir.Span, key string, cats []string, legal []string, suggest string) Diagnostic {
	d := New(src, "E0301", sp, fmt.Sprintf("%s is not in the theme's %s scale", key, strings.Join(cats, "/")))
	d.Found = key
	d.Legal = legal
	if suggest != "" {
		d.Fix = renameFix(sp, suggest)
	}
	return d
}

// E0302 variant: a bare name was written where a symbol is needed.
func E0302BareSymbol(src *ir.Source, sp ir.Span, name, where string) Diagnostic {
	d := New(src, "E0302", sp, fmt.Sprintf("%s takes a symbol: write (sym %s); a bare name is a reference", where, name))
	d.Expected = "(sym " + name + ")"
	d.Found = name
	d.Fix = &Fix{
		Kind:       "replace",
		Message:    "write it as a symbol",
		Suggestion: "(sym " + name + ")",
		Edits:      []Edit{{Start: sp.Start, End: sp.End, Text: "(sym " + name + ")"}},
	}
	return d
}

// E0302 variant: the value is the wrong form for a token or symbol prop.
func E0302WrongForm(src *ir.Source, sp ir.Span, where, expected, found string) Diagnostic {
	d := New(src, "E0302", sp, fmt.Sprintf("%s takes %s, found %s", where, expected, found))
	d.Expected, d.Found = expected, found
	return d
}

// E0401 path not writable.
func E0401NotWritable(src *ir.Source, sp ir.Span, what, reason string) Diagnostic {
	d := New(src, "E0401", sp, fmt.Sprintf("%s is not writable: %s", what, reason))
	d.Found = what
	return d
}

// E0402 write to the key field of a For.
func E0402KeyFieldWrite(src *ir.Source, sp ir.Span, field string) Diagnostic {
	return New(src, "E0402", sp, fmt.Sprintf("field %q identifies the row (it is the For :key) and cannot be written", field))
}

// E0403 For :key is not a plain field path.
func E0403KeyNotFieldPath(src *ir.Source, sp ir.Span, binder string) Diagnostic {
	d := New(src, "E0403", sp, fmt.Sprintf("For :key must be a plain field path of the row, such as (field %s id)", binder))
	d.Expected = fmt.Sprintf("(field %s <name>)", binder)
	return d
}

// E0404 cycle in derived values.
func E0404CycleDerived(src *ir.Source, sp ir.Span, chain []string) Diagnostic {
	d := New(src, "E0404", sp, "derived values depend on each other in a cycle: "+strings.Join(chain, " -> "))
	d.Legal = chain
	return d
}

// E0405 cycle between actions.
func E0405CycleActions(src *ir.Source, sp ir.Span, chain []string) Diagnostic {
	d := New(src, "E0405", sp, "actions call each other in a cycle: "+strings.Join(chain, " -> "))
	d.Legal = chain
	return d
}

// E0406 the record type lacks the key field an operation needs.
func E0406NoKeyField(src *ir.Source, sp ir.Span, typ, field, why string) Diagnostic {
	d := New(src, "E0406", sp, fmt.Sprintf("%s needs a field %q (%s)", typ, field, why))
	d.Expected = field
	return d
}
