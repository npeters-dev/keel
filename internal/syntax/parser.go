package syntax

import (
	"fmt"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
)

// MaxDepth is the deepest list nesting the parser follows. Deeper lists are
// reported (E0001) and skipped, which keeps hostile input from exhausting
// the stack.
const MaxDepth = 200

// Parse lexes and parses src into a generic tree. It always returns a
// tree, even when diagnostics were reported; downstream passes must skip
// nodes with an empty Head.
//
// Grammar:
//
//	file := node*
//	node := atom | "(" Ident item* ")"
//	item := Keyword node | node
//
// `true` and `false` become Bool nodes. All props must come before all
// children (E0008 otherwise, but the prop is still recorded).
func Parse(src *ir.Source) (*ir.Tree, []diag.Diagnostic) {
	sink := diag.NewSink()
	p := &parser{
		src:  src,
		toks: Lex(src, sink),
		tree: ir.NewTree(src),
		sink: sink,
	}
	for p.peek().Kind != EOF {
		if p.peek().Kind == RParen {
			t := p.advance()
			p.sink.Add(diag.E0005Unexpected(src, t.Span))
			continue
		}
		if id := p.parseNode(0); id != 0 {
			p.tree.Roots = append(p.tree.Roots, id)
		}
	}
	p.reportUnclosed()
	return p.tree, sink.All()
}

type unclosedForm struct {
	open ir.Span
	head string
}

type parser struct {
	src  *ir.Source
	toks []Token
	pos  int
	tree *ir.Tree
	sink *diag.Sink

	depth         int
	depthReported bool
	unclosed      []unclosedForm // innermost first
}

func (p *parser) peek() Token { return p.toks[p.pos] }

func (p *parser) advance() Token {
	t := p.toks[p.pos]
	if t.Kind != EOF {
		p.pos++
	}
	return t
}

func (p *parser) node(id ir.NodeID) *ir.Node { return p.tree.Node(id) }

// parseNode parses one node. The caller must not call it at RParen or EOF.
func (p *parser) parseNode(parent ir.NodeID) ir.NodeID {
	t := p.advance()
	switch t.Kind {
	case LParen:
		return p.parseList(t, parent)
	case Int:
		return p.tree.Add(ir.Node{Kind: ir.Int, Span: t.Span, Parent: parent, Int: t.Int})
	case Str:
		return p.tree.Add(ir.Node{Kind: ir.Str, Span: t.Span, Parent: parent, Text: t.Text})
	case Keyword:
		return p.tree.Add(ir.Node{Kind: ir.Keyword, Span: t.Span, Parent: parent, Text: t.Text})
	case Ident:
		switch t.Text {
		case "true", "false":
			if !t.Bad {
				return p.tree.Add(ir.Node{Kind: ir.Bool, Span: t.Span, Parent: parent, Bool: t.Text == "true"})
			}
		}
		return p.tree.Add(ir.Node{Kind: ir.Ident, Span: t.Span, Parent: parent, Text: t.Text})
	}
	return 0
}

func describe(t Token) string {
	switch t.Kind {
	case EOF:
		return "end of file"
	case LParen:
		return "("
	case RParen:
		return ")"
	case Keyword:
		return ":" + t.Text
	case Int:
		return "an integer"
	case Str:
		return "a string"
	}
	return t.Kind.String()
}

func (p *parser) parseList(open Token, parent ir.NodeID) ir.NodeID {
	id := p.tree.Add(ir.Node{Kind: ir.List, Span: open.Span, Parent: parent})
	p.depth++
	defer func() { p.depth-- }()

	if p.depth > MaxDepth {
		if !p.depthReported {
			p.depthReported = true
			p.sink.Add(diag.E0001Msg(p.src, open.Span, fmt.Sprintf("nesting too deep (limit %d)", MaxDepth)))
		}
		p.skipBalanced(id, open, "")
		return id
	}

	h := p.peek()
	switch {
	case h.Kind == Ident && h.Text != "true" && h.Text != "false":
		p.advance()
		p.node(id).Head = h.Text
	default:
		found := describe(h)
		if h.Kind == Ident {
			found = "reserved atom " + h.Text
		}
		if h.Kind == RParen {
			found = "an empty list"
		}
		sp := h.Span
		if h.Kind == RParen || h.Kind == EOF {
			sp = open.Span
		}
		p.sink.Add(diag.E0006ExpectedHead(p.src, sp, found))
		p.skipBalanced(id, open, "")
		return id
	}

	for {
		t := p.peek()
		switch t.Kind {
		case EOF:
			p.unclosed = append(p.unclosed, unclosedForm{open: open.Span, head: p.node(id).Head})
			p.node(id).Span.End = len(p.src.Text)
			return id
		case RParen:
			p.advance()
			p.node(id).Span.End = t.Span.End
			return id
		case Keyword:
			p.parseProp(id)
		default:
			c := p.parseNode(id)
			n := p.node(id)
			n.Children = append(n.Children, c)
		}
	}
}

func (p *parser) parseProp(list ir.NodeID) {
	key := p.advance()
	if nt := p.peek(); nt.Kind == RParen || nt.Kind == EOF {
		p.sink.Add(diag.E0007MissingValue(p.src, key.Span, key.Text))
		return
	}
	if len(p.node(list).Children) > 0 {
		p.sink.Add(diag.E0008PropAfterChild(p.src, key.Span, key.Text))
	}
	for _, existing := range p.node(list).Props {
		if existing.Key == key.Text {
			p.sink.Add(diag.E0009DuplicateProp(p.src, key.Span, key.Text))
			break
		}
	}
	v := p.parseNode(list)
	n := p.node(list)
	n.Props = append(n.Props, ir.Prop{Key: key.Text, KeySpan: key.Span, Value: v})
}

// skipBalanced consumes tokens up to and including the `)` that closes the
// list opened by open, without building nodes. It records the list as
// unclosed if the file ends first.
func (p *parser) skipBalanced(id ir.NodeID, open Token, head string) {
	depth := 1
	for depth > 0 {
		t := p.advance()
		switch t.Kind {
		case LParen:
			depth++
		case RParen:
			depth--
			if depth == 0 {
				p.node(id).Span.End = t.Span.End
				return
			}
		case EOF:
			p.unclosed = append(p.unclosed, unclosedForm{open: open.Span, head: head})
			p.node(id).Span.End = len(p.src.Text)
			return
		}
	}
}

// reportUnclosed emits one E0004 for the outermost unclosed list, naming
// every unclosed form so an agent knows which parentheses are missing.
func (p *parser) reportUnclosed() {
	if len(p.unclosed) == 0 {
		return
	}
	outer := p.unclosed[len(p.unclosed)-1]
	forms := make([]string, 0, len(p.unclosed))
	for i := len(p.unclosed) - 1; i >= 0; i-- {
		f := p.unclosed[i]
		line, col := p.src.Position(f.open.Start)
		name := f.head
		if name == "" {
			name = "("
		}
		forms = append(forms, fmt.Sprintf("%s at %d:%d", name, line, col))
	}
	p.sink.Add(diag.E0004Unclosed(p.src, outer.open, forms, len(p.src.Text)))
}
