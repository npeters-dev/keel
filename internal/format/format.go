// Package format prints a Keel tree in its single canonical layout. The
// output is deterministic and idempotent: formatting formatted source
// returns it unchanged.
package format

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/npeters-dev/keel/internal/ir"
)

// CurrentVersion is the language version the formatter writes into the
// `(keel :version N)` node.
const CurrentVersion = 1

// DefaultWidth is the line width used when Options.Width is zero.
const DefaultWidth = 80

// PropOrder returns the canonical prop order for a head. Props it does not
// list keep their source order after the listed ones. It is supplied by the
// schema table once that exists.
type PropOrder func(head string) []string

// Options controls Format.
type Options struct {
	// Order is the canonical prop order; nil keeps the source order.
	Order PropOrder
	// EnsureVersion prepends `(keel :version N)` when the file has none.
	EnsureVersion bool
	// Width is the target line width; zero means DefaultWidth.
	Width int
}

// Format prints t canonically. The tree must have been parsed without
// errors; headless lists print as `()`.
func Format(t *ir.Tree, o Options) []byte {
	p := &printer{t: t, o: o, width: o.Width, memo: map[ir.NodeID]string{}}
	if p.width <= 0 {
		p.width = DefaultWidth
	}

	type item struct {
		head string
		id   ir.NodeID
		raw  string
	}
	var items []item
	hasKeel := len(t.Roots) > 0 && t.Node(t.Roots[0]).Kind == ir.List && t.Node(t.Roots[0]).Head == "keel"
	if o.EnsureVersion && !hasKeel {
		items = append(items, item{head: "keel", raw: "(keel :version " + strconv.Itoa(CurrentVersion) + ")"})
	}
	for _, r := range t.Roots {
		items = append(items, item{head: t.Node(r).Head, id: r})
	}

	for i, it := range items {
		if i > 0 {
			p.buf.WriteByte('\n')
			if it.head != items[i-1].head {
				p.buf.WriteByte('\n')
			}
		}
		p.col = 0
		if it.raw != "" {
			p.write(it.raw)
		} else {
			p.emit(it.id, 0)
		}
	}
	if len(items) > 0 {
		p.buf.WriteByte('\n')
	}
	return []byte(p.buf.String())
}

type printer struct {
	t     *ir.Tree
	o     Options
	width int
	memo  map[ir.NodeID]string
	buf   strings.Builder
	col   int
}

func (p *printer) write(s string) {
	p.buf.WriteString(s)
	p.col += utf8.RuneCountInString(s)
}

func (p *printer) newline(indent int) {
	p.buf.WriteByte('\n')
	p.buf.WriteString(strings.Repeat(" ", indent))
	p.col = indent
}

// props returns n's props in canonical order.
func (p *printer) props(n *ir.Node) []ir.Prop {
	if p.o.Order == nil || len(n.Props) < 2 {
		return n.Props
	}
	rank := map[string]int{}
	for i, k := range p.o.Order(n.Head) {
		if _, dup := rank[k]; !dup {
			rank[k] = i
		}
	}
	out := append([]ir.Prop(nil), n.Props...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, iok := rank[out[i].Key]
		rj, jok := rank[out[j].Key]
		switch {
		case iok && jok:
			return ri < rj
		case iok:
			return true
		default:
			return false
		}
	})
	return out
}

// flat returns the single-line form of a node.
func (p *printer) flat(id ir.NodeID) string {
	if s, ok := p.memo[id]; ok {
		return s
	}
	n := p.t.Node(id)
	var s string
	if n.Kind != ir.List {
		s = atomText(n)
	} else {
		var b strings.Builder
		b.WriteByte('(')
		b.WriteString(n.Head)
		for _, pr := range p.props(n) {
			b.WriteString(" :" + pr.Key + " " + p.flat(pr.Value))
		}
		for _, c := range n.Children {
			b.WriteByte(' ')
			b.WriteString(p.flat(c))
		}
		b.WriteByte(')')
		s = b.String()
	}
	p.memo[id] = s
	return s
}

// emit prints a node starting at the current column. indent is the
// indentation of the line the node starts on; continuation lines are
// indented by two more. It reports whether the output spans several lines.
func (p *printer) emit(id ir.NodeID, indent int) (multiline bool) {
	n := p.t.Node(id)
	flat := p.flat(id)
	if n.Kind != ir.List || (len(n.Props) == 0 && len(n.Children) == 0) ||
		p.col+utf8.RuneCountInString(flat) <= p.width {
		p.write(flat)
		return false
	}

	p.write("(" + n.Head)
	afterBroken := false
	wrapped := false
	for _, pr := range p.props(n) {
		pf := ":" + pr.Key + " " + p.flat(pr.Value)
		if !afterBroken && p.col+1+utf8.RuneCountInString(pf) <= p.width {
			p.write(" " + pf)
			continue
		}
		wrapped = true
		p.newline(indent + 2)
		p.write(":" + pr.Key + " ")
		afterBroken = p.emit(pr.Value, indent+2)
	}
	rest := n.Children
	if !wrapped {
		// Leading atom children, like the scrutinee of `match`, stay on the
		// head line while they fit.
		for len(rest) > 0 && p.t.Node(rest[0]).Kind != ir.List {
			a := p.flat(rest[0])
			if p.col+1+utf8.RuneCountInString(a) > p.width {
				break
			}
			p.write(" " + a)
			rest = rest[1:]
		}
	}
	for _, c := range rest {
		p.newline(indent + 2)
		p.emit(c, indent+2)
	}
	p.write(")")
	return true
}

func atomText(n *ir.Node) string {
	switch n.Kind {
	case ir.Int:
		return strconv.FormatInt(n.Int, 10)
	case ir.Str:
		return quote(n.Text)
	case ir.Bool:
		return strconv.FormatBool(n.Bool)
	case ir.Ident:
		return n.Text
	case ir.Keyword:
		return ":" + n.Text
	}
	return "()" // headless list
}

// quote writes s with the three escapes the lexer accepts.
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
