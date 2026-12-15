package engine

import (
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
)

// Diagnostic is the diagnostic type of every response.
type Diagnostic = diag.Diagnostic

// Envelope is the part of every response that all ops share.
type Envelope struct {
	// OK means the op ran and the file is free of errors afterwards.
	OK bool `json:"ok"`
	// SourceHash is the hash of the file on disk when the op ran. It is what
	// a later mutation passes as ifHash.
	SourceHash  string            `json:"sourceHash,omitempty"`
	Diagnostics []diag.Diagnostic `json:"diagnostics"`
	// Skipped says which checking did not happen because of errors: "types"
	// (parse errors, the type pass did not run) or "types-partial" (structure
	// errors, the type pass skipped the parts that contain them). More errors
	// may appear once the errors are fixed.
	Skipped []string `json:"skipped,omitempty"`

	file string // the project-relative file, for the trace
}

func envelopeFor(u *Unit) Envelope {
	return Envelope{OK: !diag.HasErrors(u.Diags), SourceHash: u.Hash, Diagnostics: u.Diags, Skipped: skipped(u), file: u.Path}
}

// skipped lists the checking that did not happen. After parse errors the
// type pass does not run ("types"); after structure errors it runs on the
// parts that are free of them ("types-partial").
func skipped(u *Unit) []string {
	switch {
	case !diag.HasErrors(u.Diags):
		return nil
	case u.Typed == nil:
		return []string{"types"}
	case u.Typed.Partial:
		return []string{"types-partial"}
	}
	return nil
}

func skippedText(s []string) string {
	var b strings.Builder
	for _, st := range s {
		switch st {
		case "types":
			b.WriteString("note: type checking did not run because of the errors above; more errors may appear once they are fixed\n")
		case "types-partial":
			b.WriteString("note: type checking skipped the parts with errors above; more errors may appear in them once they are fixed\n")
		default:
			b.WriteString("note: " + st + " did not run because of the errors above\n")
		}
	}
	return b.String()
}

// Passed reports whether the op succeeded without errors in the file. It
// decides the exit code of the command line.
func (e Envelope) Passed() bool { return e.OK }

// Result is what every op returns.
type Result interface {
	Passed() bool
	// Text is the compact form of the result, cheaper in tokens than JSON.
	Text() string
	traceInfo() traceInfo
}

// Text renders the diagnostics, or "ok".
func (e Envelope) Text() string {
	if len(e.Diagnostics) == 0 {
		return "ok\n"
	}
	return diagnosticsText(e.Diagnostics) + skippedText(e.Skipped)
}

func (e Envelope) traceInfo() traceInfo {
	return traceInfo{File: e.file, OK: e.OK, Codes: codesOf(e.Diagnostics), HashBefore: e.SourceHash}
}

func codesOf(ds []diag.Diagnostic) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, d := range ds {
		if !seen[d.Code] {
			seen[d.Code] = true
			out = append(out, d.Code)
		}
	}
	return out
}

// diagnosticsText prints diagnostics in the compact form:
//
//	E0102 error App/VStack[0]/Button[0] 14:7  unknown prop :onclick
//	  legal: :label :disabled
//	  fix: rename to :on-click
func diagnosticsText(ds []diag.Diagnostic) string {
	var b strings.Builder
	for _, d := range ds {
		b.WriteString(d.Code + " " + string(d.Severity))
		if d.Path != "" {
			b.WriteString(" " + d.Path)
		}
		if d.Span.Line > 0 {
			b.WriteString(" " + itoa(d.Span.Line) + ":" + itoa(d.Span.Col))
		}
		b.WriteString("  " + d.Message + "\n")
		switch {
		case d.Expected != "" && d.Found != "":
			b.WriteString("  expected: " + d.Expected + "  found: " + d.Found + "\n")
		case d.Expected != "":
			b.WriteString("  expected: " + d.Expected + "\n")
		case d.Found != "":
			b.WriteString("  found: " + d.Found + "\n")
		}
		if len(d.Legal) > 0 {
			b.WriteString("  legal: " + strings.Join(d.Legal, " ") + "\n")
		}
		if f := d.Fix; f != nil {
			switch {
			case f.Message != "":
				b.WriteString("  fix: " + f.Message + "\n")
			case f.Suggestion != "":
				b.WriteString("  fix: " + f.Kind + " " + f.Suggestion + "\n")
			default:
				b.WriteString("  fix: " + f.Kind + "\n")
			}
		}
	}
	return b.String()
}
