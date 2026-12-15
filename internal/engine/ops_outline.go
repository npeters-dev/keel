package engine

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/schema"
)

// ---- outline

type OutlineInput struct {
	File  string `json:"file,omitempty"`
	Path  string `json:"path,omitempty"`
	Depth int    `json:"depth,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

// Entry is one node of an outline.
type Entry struct {
	Path    string `json:"path"`
	Kind    string `json:"kind"`
	ID      string `json:"id,omitempty"`
	Type    string `json:"type,omitempty"`
	Summary string `json:"summary"`
}

type OutlineResult struct {
	Envelope
	Entries   []Entry `json:"entries"`
	Truncated bool    `json:"truncated"`
}

func (r *OutlineResult) Text() string {
	var b strings.Builder
	b.WriteString(entriesText(r.Entries))
	if r.Truncated {
		b.WriteString("... truncated: narrow with path or lower depth\n")
	}
	if len(r.Diagnostics) > 0 {
		b.WriteString(diagnosticsText(r.Diagnostics))
	}
	return b.String()
}

func entriesText(es []Entry) string {
	var b strings.Builder
	for _, e := range es {
		b.WriteString(e.Path)
		if e.Type != "" {
			b.WriteString("  : " + e.Type)
		}
		if e.Summary != "" {
			b.WriteString("  " + e.Summary)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

const (
	defaultOutlineDepth = 3
	defaultOutlineLimit = 200
)

func outlineOp() Op {
	return newOp("outline", "The structure of a file as a list of node paths with kind, id, type and a one-line summary. Starts at path (default: the whole file) and shows depth levels (default 3, the start node counts as level 1). Props are not listed; use inspect for a node.",
		false, outlineInputSchema, outlineOutputSchema,
		func(p *Project, in *OutlineInput) (Result, *Error) {
			if in.Depth < 0 || in.Limit < 0 {
				return nil, errInput("depth and limit must not be negative")
			}
			u, err := p.load(in.File)
			if err != nil {
				return nil, err
			}
			depth, limit := in.Depth, in.Limit
			if depth == 0 {
				depth = defaultOutlineDepth
			}
			if limit == 0 {
				limit = defaultOutlineLimit
			}
			res := &OutlineResult{Envelope: envelopeFor(u), Entries: []Entry{}}
			var start []ir.NodeID
			if in.Path == "" {
				start = u.Tree.Roots
			} else {
				id, rerr := path.Resolve(u.Tree, in.Path)
				if rerr != nil {
					return nil, errNoNode(in.Path, rerr)
				}
				start = []ir.NodeID{id}
			}
			res.Entries, res.Truncated = outline(u, start, depth, limit)
			return res, nil
		})
}

// outline lists the List nodes reachable through children from start, to
// depth levels (start is level 1), in document order.
func outline(u *Unit, start []ir.NodeID, depth, limit int) ([]Entry, bool) {
	entries := []Entry{}
	truncated := false
	var walk func(id ir.NodeID, level int)
	walk = func(id ir.NodeID, level int) {
		if truncated {
			return
		}
		n := u.Tree.Node(id)
		if n.Kind != ir.List {
			return
		}
		if len(entries) == limit {
			truncated = true
			return
		}
		entries = append(entries, entryOf(u, n))
		if level >= depth {
			return
		}
		for _, c := range n.Children {
			walk(c, level+1)
		}
	}
	for _, id := range start {
		walk(id, 1)
	}
	return entries, truncated
}

func entryOf(u *Unit, n *ir.Node) Entry {
	e := Entry{Path: path.Of(u.Tree, n.ID), Kind: n.Head, Summary: summaryOf(u.Tree, n), Type: typeOf(u, n)}
	if v, ok := n.Prop("id"); ok && u.Tree.Node(v).Kind == ir.Str {
		e.ID = u.Tree.Node(v).Text
	}
	return e
}

const (
	summaryPropWidth  = 28
	summaryTotalWidth = 90
)

// summaryOf shows a node's own props as written, abbreviated, and the
// first words of an atom child (a heading's text, for instance).
func summaryOf(t *ir.Tree, n *ir.Node) string {
	var parts []string
	for _, p := range n.Props {
		if p.Key == "id" || p.Key == "note" {
			continue
		}
		parts = append(parts, ":"+p.Key+" "+clip(oneLine(t.Src.Slice(t.Node(p.Value).Span)), summaryPropWidth))
	}
	return clip(strings.Join(parts, " "), summaryTotalWidth)
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func clip(s string, width int) string {
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	r := []rune(s)
	return string(r[:width-1]) + "…"
}

// typeOf is the declared type of a state, or the inferred type of an
// expression or derived value.
func typeOf(u *Unit, n *ir.Node) string {
	if n.Head == "state" {
		if v, ok := n.Prop("type"); ok {
			return oneLine(u.Tree.Src.Slice(u.Tree.Node(v).Span))
		}
	}
	if u.Typed == nil {
		return ""
	}
	id := n.ID
	if n.Head == "derived" && len(n.Children) > 0 {
		id = n.Children[0]
	}
	if int(id) < len(u.Typed.Types) && u.Typed.Types[id] != nil {
		return u.Typed.Types[id].String()
	}
	return ""
}

// ---- inspect

type InspectInput struct {
	File string `json:"file,omitempty"`
	Path string `json:"path"`
}

type MissingProp struct {
	Key      string `json:"key"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

type InspectResult struct {
	Envelope
	Path     string            `json:"path"`
	Kind     string            `json:"kind"`
	ID       string            `json:"id,omitempty"`
	Props    map[string]string `json:"props"`
	Missing  []MissingProp     `json:"missing,omitempty"`
	Type     string            `json:"type,omitempty"`
	Deps     []string          `json:"deps,omitempty"`
	Children []string          `json:"children"`
	Span     diag.Span         `json:"span"`
	Source   string            `json:"source"`
}

func (r *InspectResult) Text() string {
	var b strings.Builder
	b.WriteString(r.Path + "  " + r.Kind)
	if r.Type != "" {
		b.WriteString("  : " + r.Type)
	}
	b.WriteString("  " + itoa(r.Span.Line) + ":" + itoa(r.Span.Col) + "\n")
	keys := make([]string, 0, len(r.Props))
	for k := range r.Props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b.WriteString("  :" + k + " " + r.Props[k] + "\n")
	}
	if len(r.Deps) > 0 {
		b.WriteString("  reads: " + strings.Join(r.Deps, " ") + "\n")
	}
	if len(r.Missing) > 0 {
		var ms []string
		for _, m := range r.Missing {
			s := ":" + m.Key
			if m.Required {
				s += "!"
			}
			ms = append(ms, s)
		}
		b.WriteString("  not set (! required): " + strings.Join(ms, " ") + "\n")
	}
	for _, c := range r.Children {
		b.WriteString("  child " + c + "\n")
	}
	b.WriteString("source:\n" + r.Source + "\n")
	if len(r.Diagnostics) > 0 {
		b.WriteString(diagnosticsText(r.Diagnostics))
	}
	return b.String()
}

func inspectOp() Op {
	return newOp("inspect", "Everything about one node: its props as written, props it could have, its type, the state it reads, its children's paths, its position and its source text. Use it before editing a node.",
		false, inspectInputSchema, inspectOutputSchema,
		func(p *Project, in *InspectInput) (Result, *Error) {
			if in.Path == "" {
				return nil, errInput("path is required")
			}
			u, err := p.load(in.File)
			if err != nil {
				return nil, err
			}
			id, rerr := path.Resolve(u.Tree, in.Path)
			if rerr != nil {
				return nil, errNoNode(in.Path, rerr)
			}
			n := u.Tree.Node(id)
			res := &InspectResult{
				Envelope: envelopeFor(u), Path: path.Of(u.Tree, id), Props: map[string]string{}, Children: []string{},
				Span:   diag.NewSpan(u.Tree.Src, n.Span),
				Source: u.Tree.Src.Slice(n.Span),
			}
			if n.Kind != ir.List {
				res.Kind = n.Kind.String()
				return res, nil
			}
			res.Kind = n.Head
			res.Type = typeOf(u, n)
			if v, ok := n.Prop("id"); ok && u.Tree.Node(v).Kind == ir.Str {
				res.ID = u.Tree.Node(v).Text
			}
			set := map[string]bool{}
			for _, pr := range n.Props {
				set[pr.Key] = true
				res.Props[pr.Key] = u.Tree.Src.Slice(u.Tree.Node(pr.Value).Span)
			}
			if k, ok := schema.Lookup(n.Head); ok {
				for _, pd := range k.Props { // the kind's own props; style props are in the schema
					if !set[pd.Key] {
						res.Missing = append(res.Missing, MissingProp{Key: pd.Key, Type: pd.Type.String(), Required: pd.Required})
					}
				}
			}
			for _, c := range n.Children {
				res.Children = append(res.Children, path.Of(u.Tree, c))
			}
			res.Deps = depsOf(u, n)
			return res, nil
		})
}

// depsOf lists the states and derived values a node's expressions read.
func depsOf(u *Unit, n *ir.Node) []string {
	if u.Typed == nil {
		return nil
	}
	seen := map[string]bool{}
	add := func(id ir.NodeID) {
		for _, name := range u.Typed.Deps[id] {
			seen[name] = true
		}
	}
	add(n.ID)
	for _, p := range n.Props {
		add(p.Value)
	}
	if n.Head == "derived" {
		for _, c := range n.Children {
			add(c)
		}
	}
	var out []string
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
