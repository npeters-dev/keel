package engine

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/format"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/theme"
)

// ---- check

type CheckInput struct {
	File string `json:"file"`
}

type Counts struct {
	Error   int `json:"error"`
	Warning int `json:"warning"`
}

type CheckResult struct {
	Envelope
	Counts Counts `json:"counts"`
}

func (r *CheckResult) Text() string {
	if len(r.Diagnostics) == 0 {
		return "ok\n"
	}
	return diagnosticsText(r.Diagnostics) + skippedText(r.Skipped) + itoa(r.Counts.Error) + " errors, " + itoa(r.Counts.Warning) + " warnings\n"
}

func checkOp() Op {
	return newOp("check", "Parse and check a file: syntax, structure, types, style tokens and accessibility. Returns diagnostics; the file is fine when ok is true.",
		false, checkInputSchema, checkOutputSchema,
		func(p *Project, in *CheckInput) (Result, *Error) {
			u, err := p.load(in.File)
			if err != nil {
				return nil, err
			}
			res := &CheckResult{Envelope: envelopeFor(u)}
			for _, d := range u.Diags {
				if d.Severity == diag.Error {
					res.Counts.Error++
				} else {
					res.Counts.Warning++
				}
			}
			return res, nil
		})
}

// load is Load with a typed error.
func (p *Project) load(file string) (*Unit, *Error) {
	u, err := p.Load(file)
	if err != nil {
		if e, ok := err.(*Error); ok {
			return nil, e
		}
		return nil, errIO(err)
	}
	return u, nil
}

// ---- schema

type SchemaInput struct {
	Kind        string `json:"kind,omitempty"`
	Diagnostics bool   `json:"diagnostics,omitempty"`
}

type SchemaResult struct {
	Envelope
	Schema    json.RawMessage     `json:"schema,omitempty"`
	Catalogue []diag.CatalogEntry `json:"catalogue,omitempty"`
	// Tokens lists the keys of the theme in scope per category (with the
	// whole schema): `space: ["0", "1", ...]`, `color: ["surface", ...]`. A
	// key is the number or the name inside (sym ...); the form of each
	// category is in the schema's categories.
	Tokens map[string][]string `json:"tokens,omitempty"`
}

func (r *SchemaResult) Text() string {
	if r.Catalogue != nil {
		var b strings.Builder
		for _, c := range r.Catalogue {
			b.WriteString(c.Code + " " + string(c.Severity) + "  " + c.Title + "\n")
		}
		return b.String()
	}
	if r.Tokens != nil {
		cats := make([]string, 0, len(r.Tokens))
		for c := range r.Tokens {
			cats = append(cats, c)
		}
		sort.Strings(cats)
		var b strings.Builder
		for _, c := range cats {
			b.WriteString("token keys " + c + ": " + strings.Join(r.Tokens[c], " ") + "\n")
		}
		return string(r.Schema) + b.String()
	}
	return string(r.Schema)
}

func schemaOp() Op {
	return newOp("schema", "The language schema: every kind with its props, types, children and an example; token keys; groups. Pass kind for one kind, or diagnostics for the catalogue of diagnostic codes.",
		false, schemaInputSchema, schemaOutputSchema,
		func(p *Project, in *SchemaInput) (Result, *Error) {
			res := &SchemaResult{Envelope: Envelope{OK: true, Diagnostics: []diag.Diagnostic{}}}
			switch {
			case in.Diagnostics && in.Kind != "":
				return nil, errInput("pass kind or diagnostics, not both")
			case in.Diagnostics:
				res.Catalogue = diag.Catalog()
			case in.Kind != "":
				out, err := schema.ExportKind(in.Kind)
				if err != nil {
					kinds := []string{"file"}
					for _, k := range schema.All() {
						kinds = append(kinds, k.Head)
					}
					return nil, errInputDetail(map[string][]string{"kinds": kinds}, "unknown kind %q", in.Kind)
				}
				res.Schema = out
			default:
				out, err := schema.Export()
				if err != nil {
					return nil, errIO(err)
				}
				res.Schema = out
				res.Tokens = map[string][]string{}
				th := theme.Default()
				for _, cat := range th.Categories() {
					keys := []string{}
					for _, k := range th.Keys(cat) {
						keys = append(keys, k.String())
					}
					res.Tokens[cat] = keys
				}
			}
			return res, nil
		})
}

// ---- fmt

type FmtInput struct {
	File   string  `json:"file,omitempty"`
	Source *string `json:"source,omitempty"`
}

type FmtResult struct {
	Envelope
	Source  string `json:"source,omitempty"`
	Changed bool   `json:"changed"`
}

func (r *FmtResult) Text() string {
	if len(r.Diagnostics) > 0 {
		return diagnosticsText(r.Diagnostics)
	}
	return r.Source
}

// canonical prints a parsed tree in the one canonical layout.
func canonical(t *ir.Tree) []byte {
	return format.Format(t, format.Options{Order: schema.CanonicalPropOrder, EnsureVersion: true})
}

// parseText parses source text. If parse errors prevent printing it
// returns the diagnostics and a nil tree.
func parseText(name string, data []byte) (*ir.Tree, []diag.Diagnostic) {
	tree, ds := syntax.Parse(ir.NewSource(name, data))
	if blocking(ds) {
		diag.Sort(ds)
		return nil, ds
	}
	return tree, nil
}

func fmtOp() Op {
	return newOp("fmt", "Print a file, or a piece of source text, in the canonical layout. Does not write anything; mutating ops format the file they write.",
		false, fmtInputSchema, fmtOutputSchema,
		func(p *Project, in *FmtInput) (Result, *Error) {
			if in.Source != nil && in.File != "" {
				return nil, errInput("pass file or source, not both")
			}
			var data []byte
			res := &FmtResult{}
			if in.Source != nil {
				data = []byte(*in.Source)
				res.Envelope = Envelope{Diagnostics: []diag.Diagnostic{}}
			} else {
				u, err := p.load(in.File)
				if err != nil {
					return nil, err
				}
				data = u.Source
				res.Envelope = Envelope{Diagnostics: []diag.Diagnostic{}, SourceHash: u.Hash, file: u.Path}
			}
			tree, ds := parseText("source", data)
			if tree == nil {
				res.Diagnostics = ds
				return res, nil
			}
			out := canonical(tree)
			res.OK, res.Source, res.Changed = true, string(out), string(out) != string(data)
			return res, nil
		})
}
