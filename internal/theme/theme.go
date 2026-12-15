// Package theme loads design-token themes written in Keel and exposes
// their scales. The scales belong to the theme, not to the language: the
// schema fixes the token categories, a theme says which keys exist in each
// and what they resolve to. The default theme is embedded Keel data.
package theme

import (
	_ "embed"
	"fmt"
	"strings"
	"sync"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
)

//go:embed default.keel
var defaultSource []byte

// DefaultSource returns the text of the embedded default theme file.
func DefaultSource() []byte { return append([]byte(nil), defaultSource...) }

// Token is one entry of a theme: a key in a category and its CSS value.
type Token struct {
	Category string
	Key      schema.TokenKey
	Value    string
}

// Contract is reserved for the theme contract (Tier 2): the set of keys a
// theme must provide so that code written for one theme works under any
// other. It is not enforced in Tier 0.
type Contract struct{}

// Scale is how the rest of the compiler reads a theme. Consumers (the
// checker, code generation) depend on this interface, not on Theme.
type Scale interface {
	Name() string
	// Categories lists the categories that have at least one token, in
	// schema order.
	Categories() []string
	// Keys lists the keys of a category in declaration order.
	Keys(category string) []schema.TokenKey
	// Resolve returns the CSS value of a key.
	Resolve(category string, key schema.TokenKey) (string, bool)
	// Contract is reserved (nil in Tier 0).
	Contract() *Contract
}

type ref struct {
	category string
	key      schema.TokenKey
}

// Theme is a loaded theme. It implements Scale.
type Theme struct {
	name    string
	extends string
	tokens  []Token
	index   map[ref]int
}

var _ Scale = (*Theme)(nil)

func (t *Theme) Name() string { return t.name }

// Extends is the name given by :extends, or "". Tier 0 does not resolve it.
func (t *Theme) Extends() string { return t.extends }

func (t *Theme) Contract() *Contract { return nil }

// Tokens returns every token in declaration order.
func (t *Theme) Tokens() []Token { return append([]Token(nil), t.tokens...) }

func (t *Theme) Resolve(category string, key schema.TokenKey) (string, bool) {
	i, ok := t.index[ref{category, key}]
	if !ok {
		return "", false
	}
	return t.tokens[i].Value, true
}

func (t *Theme) Keys(category string) []schema.TokenKey {
	var keys []schema.TokenKey
	for _, tk := range t.tokens {
		if tk.Category == category {
			keys = append(keys, tk.Key)
		}
	}
	return keys
}

func (t *Theme) Categories() []string {
	var out []string
	for _, c := range schema.Categories() {
		for _, tk := range t.tokens {
			if tk.Category == c.Name {
				out = append(out, c.Name)
				break
			}
		}
	}
	return out
}

// MissingCategories lists the schema categories the theme has no token
// for. A usable base theme has none.
func (t *Theme) MissingCategories() []string {
	have := map[string]bool{}
	for _, c := range t.Categories() {
		have[c] = true
	}
	var out []string
	for _, c := range schema.Categories() {
		if !have[c.Name] {
			out = append(out, c.Name)
		}
	}
	return out
}

// CSSVar is one custom property declaration.
type CSSVar struct {
	Name  string // --space-4
	Value string
}

// CSSVarName is the custom property for a key, such as --color-primary.
func CSSVarName(category string, key schema.TokenKey) string {
	return "--" + category + "-" + key.String()
}

// CSSVars returns the theme's custom properties ordered by category (in
// schema order) and then by declaration order, so output is deterministic.
func (t *Theme) CSSVars() []CSSVar {
	var out []CSSVar
	for _, c := range schema.Categories() {
		for _, tk := range t.tokens {
			if tk.Category == c.Name {
				out = append(out, CSSVar{Name: CSSVarName(tk.Category, tk.Key), Value: tk.Value})
			}
		}
	}
	return out
}

var (
	defaultOnce  sync.Once
	defaultTheme *Theme
)

// Default returns the embedded default theme. A problem with the embedded
// file is a bug and panics; tests keep it from happening.
func Default() *Theme {
	defaultOnce.Do(func() {
		src := ir.NewSource("internal/theme/default.keel", defaultSource)
		t, ds := Parse(src)
		if len(ds) != 0 || t == nil {
			panic(fmt.Sprintf("theme: embedded default theme is invalid: %v", ds))
		}
		if m := t.MissingCategories(); len(m) != 0 {
			panic("theme: embedded default theme lacks categories: " + strings.Join(m, ", "))
		}
		defaultTheme = t
	})
	return defaultTheme
}

// Parse loads a theme file: an optional (keel :version N) node followed by
// exactly one (theme ...) node. Diagnostics are returned for every problem;
// the theme is nil if there is any.
func Parse(src *ir.Source) (*Theme, []diag.Diagnostic) {
	tree, ds := syntax.Parse(src)
	if diag.HasErrors(ds) {
		return nil, ds
	}

	var themeID ir.NodeID
	for i, r := range tree.Roots {
		n := tree.Node(r)
		switch {
		case n.Kind == ir.List && n.Head == "keel" && i == 0:
		case n.Kind == ir.List && n.Head == "theme" && themeID == 0:
			themeID = r
		default:
			ds = append(ds, withPath(tree, r, diag.E0108FileStructure(src, n.Span, fmt.Sprintf(
				"a theme file holds an optional keel version node and exactly one theme, found %s", describeRoot(n)))))
		}
	}
	if themeID == 0 && !diag.HasErrors(ds) {
		ds = append(ds, diag.E0108FileStructure(src, ir.Span{}, "a theme file needs exactly one theme node"))
	}
	if diag.HasErrors(ds) {
		diag.Sort(ds)
		return nil, ds
	}

	ds = append(ds, check.StructureNode(tree, themeID)...)
	if diag.HasErrors(ds) {
		diag.Sort(ds)
		return nil, ds
	}

	t, more := build(tree, themeID)
	ds = append(ds, more...)
	diag.Sort(ds)
	if diag.HasErrors(ds) {
		return nil, ds
	}
	return t, ds
}

func describeRoot(n *ir.Node) string {
	if n.Kind == ir.List {
		return n.Head
	}
	return "an atom"
}

func withPath(t *ir.Tree, id ir.NodeID, d diag.Diagnostic) diag.Diagnostic {
	d.Path = path.Of(t, id)
	return d
}

// build turns a structurally valid theme node into a Theme, reporting
// semantic problems with its tokens.
func build(tree *ir.Tree, id ir.NodeID) (*Theme, []diag.Diagnostic) {
	src := tree.Src
	var ds []diag.Diagnostic
	n := tree.Node(id)
	t := &Theme{index: map[ref]int{}}
	if v, ok := n.Prop("name"); ok {
		t.name = tree.Node(v).Text
	}
	if v, ok := n.Prop("extends"); ok {
		t.extends = tree.Node(v).Text
	}

	first := map[ref]ir.Span{}
	for _, c := range n.Children {
		tn := tree.Node(c)
		category := tree.Node(mustProp(tn, "category")).Text
		cat, _ := schema.CategoryByName(category) // structure checked membership
		keyID, valueID := mustProp(tn, "key"), mustProp(tn, "value")

		key, ok := tokenKey(tree, keyID)
		if !ok {
			ds = append(ds, withPath(tree, keyID, diag.E0207LiteralRequired(src, tree.Node(keyID).Span,
				"a token key", "an Int such as 4 or (sym name)")))
			continue
		}
		if key.Form() != cat.Keys {
			expected, found := "an Int", "the symbol "+key.Source()
			if cat.Keys == schema.KeysSym {
				expected, found = "a symbol such as (sym name)", "the Int "+key.Source()
			}
			ds = append(ds, withPath(tree, keyID, diag.E0302WrongTokenForm(src, tree.Node(keyID).Span, category, expected, found)))
			continue
		}

		vn := tree.Node(valueID)
		if vn.Kind != ir.Str {
			ds = append(ds, withPath(tree, valueID, diag.E0207LiteralRequired(src, vn.Span, "a token value", "a string such as \"1rem\"")))
			continue
		}
		if reason := invalidCSSValue(vn.Text); reason != "" {
			ds = append(ds, withPath(tree, valueID, diag.E0311InvalidTokenValue(src, vn.Span, reason)))
			continue
		}

		r := ref{category, key}
		if prev, dup := first[r]; dup {
			l, col := src.Position(prev.Start)
			ds = append(ds, withPath(tree, keyID, diag.E0110DuplicateName(src, tree.Node(keyID).Span,
				"token", category+" "+key.Source(), fmt.Sprintf("%d:%d", l, col))))
			continue
		}
		first[r] = tree.Node(keyID).Span
		t.index[r] = len(t.tokens)
		t.tokens = append(t.tokens, Token{Category: category, Key: key, Value: vn.Text})
	}
	return t, ds
}

func mustProp(n *ir.Node, key string) ir.NodeID {
	v, ok := n.Prop(key)
	if !ok {
		panic("theme: structure pass guarantees :" + key)
	}
	return v
}

// tokenKey reads an Int atom or (sym name).
func tokenKey(tree *ir.Tree, id ir.NodeID) (schema.TokenKey, bool) {
	n := tree.Node(id)
	switch {
	case n.Kind == ir.Int:
		return schema.IntKey(n.Int), true
	case n.Kind == ir.List && n.Head == "sym" && len(n.Children) == 1 && len(n.Props) == 0:
		if c := tree.Node(n.Children[0]); c.Kind == ir.Ident {
			return schema.SymKey(c.Text), true
		}
	}
	return schema.TokenKey{}, false
}

// invalidCSSValue explains why s cannot be written into a CSS declaration,
// or returns "".
func invalidCSSValue(s string) string {
	switch {
	case strings.TrimSpace(s) == "":
		return "the value is empty"
	case strings.ContainsAny(s, ";{}"):
		return "the value contains ; { or }, which would end the declaration"
	case strings.ContainsAny(s, "<>"):
		return "the value contains < or >"
	case strings.ContainsAny(s, "\r\n"):
		return "the value spans lines"
	}
	return ""
}
