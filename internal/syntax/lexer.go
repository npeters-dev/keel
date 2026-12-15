// Package syntax turns Keel source text into a generic tree. It is
// schema-agnostic: it enforces grammar-level rules only.
package syntax

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
)

// MaxInt is the largest Int literal: 2^53-1, so Go and generated JS agree.
const MaxInt = 1<<53 - 1

// TokenKind is the kind of a lexical token.
type TokenKind uint8

const (
	EOF TokenKind = iota
	LParen
	RParen
	Int
	Str
	Keyword
	Ident
)

func (k TokenKind) String() string {
	return [...]string{"end of file", "(", ")", "integer", "string", "keyword", "identifier"}[k]
}

// Token is one lexeme. Text holds the Str value, the Keyword name (without
// the colon) or the Ident name. Bad marks a token that was reported with a
// diagnostic and was recovered from.
type Token struct {
	Kind TokenKind
	Span ir.Span
	Text string
	Int  int64
	Bad  bool
}

// Lex tokenizes src. It never stops early: problems are reported to sink
// and lexing continues. The result always ends with an EOF token.
func Lex(src *ir.Source, sink *diag.Sink) []Token {
	l := &lexer{src: src, text: src.Text, sink: sink}
	var toks []Token
	for {
		t := l.next()
		toks = append(toks, t)
		if t.Kind == EOF {
			return toks
		}
	}
}

type lexer struct {
	src  *ir.Source
	text []byte
	pos  int
	sink *diag.Sink
}

func isDigit(c byte) bool      { return c >= '0' && c <= '9' }
func isIdentStart(c byte) bool { return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isIdentChar(c byte) bool  { return isIdentStart(c) || isDigit(c) || c == '-' || c == '?' }

func (l *lexer) at(i int) byte {
	if i < len(l.text) {
		return l.text[i]
	}
	return 0
}

func (l *lexer) report(d diag.Diagnostic) { l.sink.Add(d) }

func (l *lexer) next() Token {
	for {
		for l.pos < len(l.text) && isSpace(l.text[l.pos]) {
			l.pos++
		}
		if l.pos >= len(l.text) {
			return Token{Kind: EOF, Span: ir.Span{Start: len(l.text), End: len(l.text)}}
		}
		start := l.pos
		c := l.text[l.pos]
		switch {
		case c == '(':
			l.pos++
			return Token{Kind: LParen, Span: ir.Span{Start: start, End: l.pos}}
		case c == ')':
			l.pos++
			return Token{Kind: RParen, Span: ir.Span{Start: start, End: l.pos}}
		case c == '"':
			return l.str()
		case c == ':':
			if isIdentStart(l.at(start + 1)) {
				l.pos++
				name := l.identChars()
				return Token{Kind: Keyword, Span: ir.Span{Start: start, End: l.pos}, Text: name}
			}
			l.pos++
			l.report(diag.E0001Char(l.src, ir.Span{Start: start, End: l.pos}, "':'"))
		case isDigit(c) || (c == '-' && isDigit(l.at(start+1))):
			return l.number()
		case isIdentStart(c):
			return l.ident()
		case c == '+' || c == '-' || c == '*' || c == '/' || c == '=':
			l.pos++
			return Token{Kind: Ident, Span: ir.Span{Start: start, End: l.pos}, Text: string(c)}
		case c == '<' || c == '>':
			l.pos++
			if l.at(l.pos) == '=' {
				l.pos++
			}
			return Token{Kind: Ident, Span: ir.Span{Start: start, End: l.pos}, Text: string(l.text[start:l.pos])}
		case c == '!' && l.at(start+1) == '=':
			l.pos += 2
			return Token{Kind: Ident, Span: ir.Span{Start: start, End: l.pos}, Text: "!="}
		default:
			l.badChar()
		}
	}
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

// badChar reports and skips one unexpected rune (or byte if invalid UTF-8).
func (l *lexer) badChar() {
	start := l.pos
	r, w := utf8.DecodeRune(l.text[l.pos:])
	l.pos += w
	sp := ir.Span{Start: start, End: l.pos}
	if r == utf8.RuneError && w == 1 {
		l.report(diag.E0001Char(l.src, sp, fmt.Sprintf("byte 0x%02x", l.text[start])))
		return
	}
	l.report(diag.E0001Char(l.src, sp, diag.Quote(r)))
}

func (l *lexer) identChars() string {
	start := l.pos
	for l.pos < len(l.text) && isIdentChar(l.text[l.pos]) {
		l.pos++
	}
	return string(l.text[start:l.pos])
}

// ident lexes an identifier. A dotted run such as `t.done` is reported
// as E0003 and returned as one bad identifier.
func (l *lexer) ident() Token {
	start := l.pos
	l.identChars()
	dotted := false
	for l.at(l.pos) == '.' && isIdentStart(l.at(l.pos+1)) {
		dotted = true
		l.pos++
		l.identChars()
	}
	text := string(l.text[start:l.pos])
	sp := ir.Span{Start: start, End: l.pos}
	if dotted {
		l.report(diag.E0003DotInIdent(l.src, sp, text))
		return Token{Kind: Ident, Span: sp, Text: text, Bad: true}
	}
	return Token{Kind: Ident, Span: sp, Text: text}
}

func (l *lexer) number() Token {
	start := l.pos
	if l.text[l.pos] == '-' {
		l.pos++
	}
	digitsStart := l.pos
	for isDigit(l.at(l.pos)) {
		l.pos++
	}
	digits := string(l.text[digitsStart:l.pos])
	bad := false

	switch {
	case l.at(l.pos) == '.' && isDigit(l.at(l.pos+1)):
		l.pos++
		for isDigit(l.at(l.pos)) {
			l.pos++
		}
		l.report(diag.E0001Msg(l.src, ir.Span{Start: start, End: l.pos}, "Float literals are not supported yet; only Int"))
		bad = true
	case isIdentStart(l.at(l.pos)):
		for isIdentChar(l.at(l.pos)) {
			l.pos++
		}
		l.report(diag.E0001Msg(l.src, ir.Span{Start: start, End: l.pos}, fmt.Sprintf("malformed integer %q", string(l.text[start:l.pos]))))
		bad = true
	}
	sp := ir.Span{Start: start, End: l.pos}
	if bad {
		return Token{Kind: Int, Span: sp, Bad: true}
	}
	v, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || v > MaxInt {
		l.report(diag.E0001Msg(l.src, sp, fmt.Sprintf("integer out of range: %s (limit %d)", string(l.text[start:l.pos]), int64(MaxInt))))
		return Token{Kind: Int, Span: sp, Bad: true}
	}
	if l.text[start] == '-' {
		v = -v
	}
	return Token{Kind: Int, Span: sp, Int: v}
}

func (l *lexer) str() Token {
	start := l.pos
	l.pos++ // opening quote
	var b strings.Builder
	bad := false
	for {
		if l.pos >= len(l.text) {
			l.report(diag.E0002Unterminated(l.src, ir.Span{Start: start, End: l.pos}))
			return Token{Kind: Str, Span: ir.Span{Start: start, End: l.pos}, Text: b.String(), Bad: true}
		}
		c := l.text[l.pos]
		switch c {
		case '"':
			l.pos++
			return Token{Kind: Str, Span: ir.Span{Start: start, End: l.pos}, Text: b.String(), Bad: bad}
		case '\\':
			if l.pos+1 >= len(l.text) {
				l.pos++
				continue // the loop reports the unterminated string
			}
			e := l.text[l.pos+1]
			switch e {
			case '"', '\\':
				b.WriteByte(e)
				l.pos += 2
			case 'n':
				b.WriteByte('\n')
				l.pos += 2
			default:
				_, w := utf8.DecodeRune(l.text[l.pos+1:])
				esc := string(l.text[l.pos : l.pos+1+w])
				l.report(diag.E0002BadEscape(l.src, ir.Span{Start: l.pos, End: l.pos + 1 + w}, esc))
				b.WriteString(string(l.text[l.pos+1 : l.pos+1+w]))
				l.pos += 1 + w
				bad = true
			}
		default:
			b.WriteByte(c)
			l.pos++
		}
	}
}
