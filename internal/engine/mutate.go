package engine

import (
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/syntax"
)

// MutationResult is the response of patch, insert, remove, move and write.
//
// DiagnosticsOf says what the diagnostics describe: "result" is the file as
// it would be after the edit (not the file on disk, so use their path and
// not their line numbers), "input" is the submitted form or source text,
// and "disk" is the file as it is now, when it cannot be edited because of
// parse errors.
type MutationResult struct {
	Envelope
	Applied       bool    `json:"applied"`
	NewHash       string  `json:"newHash,omitempty"`
	Outline       []Entry `json:"outline"`
	Source        string  `json:"source,omitempty"`
	DiagnosticsOf string  `json:"diagnosticsOf,omitempty"`
}

func (r *MutationResult) Text() string {
	var b strings.Builder
	switch {
	case r.Applied && r.SourceHash == "":
		b.WriteString("created  " + r.NewHash + "\n")
	case r.Applied:
		b.WriteString("applied  " + r.SourceHash + " -> " + r.NewHash + "\n")
	case r.OK && r.Source != "":
		b.WriteString("dry run, would apply  " + r.SourceHash + " -> " + r.NewHash + "\n")
	case r.OK:
		b.WriteString("no change\n")
	default:
		b.WriteString("rejected, nothing written\n")
	}
	b.WriteString(entriesText(r.Outline))
	b.WriteString(diagnosticsText(r.Diagnostics) + skippedText(r.Skipped))
	if r.Source != "" {
		b.WriteString("source:\n" + r.Source)
	}
	return b.String()
}

func (r *MutationResult) traceInfo() traceInfo {
	ti := r.Envelope.traceInfo()
	ti.Applied, ti.HashAfter = r.Applied, r.NewHash
	return ti
}

func rejected(file, hash string, ds []diag.Diagnostic, of string) *MutationResult {
	if ds == nil {
		ds = []diag.Diagnostic{}
	}
	return &MutationResult{Envelope: Envelope{Diagnostics: ds, SourceHash: hash, file: file}, Outline: []Entry{}, DiagnosticsOf: of}
}

// parseForm parses the form of a patch or insert: exactly one node.
func parseForm(form string) (*ir.Tree, []diag.Diagnostic, *Error) {
	src := ir.NewSource("form", []byte(form))
	tree, ds := syntax.Parse(src)
	if blocking(ds) {
		diag.Sort(ds)
		return nil, ds, nil
	}
	if len(tree.Roots) != 1 {
		return nil, nil, errInputDetail(map[string]int{"nodes": len(tree.Roots)}, "form must be exactly one node, found %d", len(tree.Roots))
	}
	return tree, nil, nil
}

// mutateTree is the shared algorithm of patch, insert, remove and move.
//
// apply edits the clone t (f is the parsed form, nil if there is none) and
// returns the node to show in the outline, or the node to fall back to
// when it was removed.
func (p *Project) mutateTree(file, ifHash string, dryRun bool, form *string, apply func(t, f *ir.Tree) (focus, fallback ir.NodeID, e *Error)) (Result, *Error) {
	u, e := p.load(file)
	if e != nil {
		return nil, e
	}
	if ifHash != "" && ifHash != u.Hash {
		return nil, errStale(u.Hash)
	}
	var formTree *ir.Tree
	if form != nil {
		ft, ds, ferr := parseForm(*form)
		if ferr != nil {
			return nil, ferr
		}
		if ft == nil {
			return rejected(u.Path, u.Hash, ds, "input"), nil
		}
		formTree = ft
	}
	if u.Blocked {
		return rejected(u.Path, u.Hash, u.Diags, "disk"), nil
	}
	t := clone(u.Tree)
	focus, fallback, e := apply(t, formTree)
	if e != nil {
		return nil, e
	}
	focusPath := ""
	if focus != 0 {
		focusPath = path.Of(t, focus)
	} else if fallback != 0 {
		focusPath = path.Of(t, fallback)
	}
	return p.finish(u.Abs, u.Path, u.Hash, canonical(t), dryRun, focusPath)
}

// finish checks the new source from scratch and, if it is free of errors,
// writes it. oldHash is "" for a file that does not exist yet.
func (p *Project) finish(abs, rel, oldHash string, out []byte, dryRun bool, focus string) (Result, *Error) {
	nu := analyze(rel, out)
	res := &MutationResult{
		Envelope: Envelope{OK: !diag.HasErrors(nu.Diags), SourceHash: oldHash, Diagnostics: nu.Diags, Skipped: skipped(nu), file: rel},
		NewHash:  nu.Hash, Outline: []Entry{}, DiagnosticsOf: "result",
	}
	if !res.OK {
		res.NewHash = ""
		return res, nil
	}
	res.Outline = outlineAround(nu, focus)
	if dryRun {
		res.Source = string(out)
		return res, nil
	}
	if oldHash == nu.Hash {
		return res, nil
	}
	if err := writeFileAtomic(abs, out); err != nil {
		return nil, errIO(err)
	}
	res.Applied = true
	return res, nil
}

// outlineAround shows the edited node (or the node that holds the edited
// atom) and its children; if the path no
// longer resolves it shows the file's top levels.
func outlineAround(u *Unit, focus string) []Entry {
	if focus != "" {
		if id, err := path.Resolve(u.Tree, focus); err == nil {
			for u.Tree.Node(id).Kind != ir.List && u.Tree.Node(id).Parent != 0 {
				id = u.Tree.Node(id).Parent // a prop value or an atom: show its node
			}
			es, _ := outline(u, []ir.NodeID{id}, 2, 50)
			return es
		}
	}
	es, _ := outline(u, u.Tree.Roots, 2, 50)
	return es
}
