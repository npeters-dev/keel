package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// The export is the contract for tools and for the Rust port. It is built
// from structs with fixed field order, so the output is deterministic.

type jsonType struct {
	Kind string    `json:"kind"`
	Elem *jsonType `json:"elem,omitempty"`
	Name string    `json:"name,omitempty"`
	Prop string    `json:"prop,omitempty"`
	Role string    `json:"role,omitempty"`
}

type jsonPropType struct {
	Kind       string    `json:"kind"`
	Type       *jsonType `json:"type,omitempty"`
	Const      bool      `json:"const,omitempty"`
	Writable   bool      `json:"writable,omitempty"`
	Values     []string  `json:"values,omitempty"`
	Categories []string  `json:"categories,omitempty"`
	Lo         *int      `json:"lo,omitempty"`
	Hi         *int      `json:"hi,omitempty"`
	Payload    *jsonType `json:"payload,omitempty"`
}

type jsonProp struct {
	Key      string       `json:"key"`
	Type     jsonPropType `json:"type"`
	Required bool         `json:"required,omitempty"`
	A11y     bool         `json:"a11y,omitempty"`
	CSS      string       `json:"css,omitempty"`
	Class    string       `json:"class,omitempty"`
	CSSTrue  string       `json:"cssTrue,omitempty"`
	Doc      string       `json:"doc,omitempty"`
}

type jsonAccept struct {
	Classes []string  `json:"classes,omitempty"`
	Heads   []string  `json:"heads,omitempty"`
	Except  []string  `json:"except,omitempty"`
	Atoms   []string  `json:"atoms,omitempty"`
	Type    *jsonType `json:"type,omitempty"`
}

type jsonSlot struct {
	Role   string     `json:"role"`
	Accept jsonAccept `json:"accept"`
	Min    int        `json:"min"`
	Max    int        `json:"max"`
}

type jsonBind struct {
	Prop string    `json:"prop"`
	Type *jsonType `json:"type"`
}

type jsonDeclares struct {
	NameProp string    `json:"nameProp"`
	Space    string    `json:"space"`
	Type     *jsonType `json:"type,omitempty"`
	Callable bool      `json:"callable,omitempty"`
}

type jsonHTML struct {
	Tag       string      `json:"tag"`
	Class     string      `json:"class,omitempty"`
	Attrs     [][2]string `json:"attrs,omitempty"`
	Content   string      `json:"content,omitempty"`
	BoolAttrs []string    `json:"boolAttrs,omitempty"`
}

type jsonKind struct {
	Head        string        `json:"head"`
	Class       string        `json:"class"`
	Doc         string        `json:"doc"`
	Example     string        `json:"example"`
	PropOrder   []string      `json:"propOrder"`
	Props       []jsonProp    `json:"props,omitempty"`
	OpenProps   *jsonPropType `json:"openProps,omitempty"`
	Uses        []string      `json:"uses,omitempty"`
	Children    []jsonSlot    `json:"children,omitempty"`
	Result      *jsonType     `json:"result,omitempty"`
	Binds       []jsonBind    `json:"binds,omitempty"`
	Declares    *jsonDeclares `json:"declares,omitempty"`
	Interactive bool          `json:"interactive,omitempty"`
	HTML        *jsonHTML     `json:"html,omitempty"`
	Rule        string        `json:"rule,omitempty"`
	Emit        string        `json:"emit,omitempty"`
}

type jsonGroup struct {
	Name  string     `json:"name"`
	Doc   string     `json:"doc"`
	Props []jsonProp `json:"props"`
}

type jsonCategory struct {
	Name string `json:"name"`
	Keys string `json:"keys"`
	Doc  string `json:"doc"`
}

type jsonSchema struct {
	Version    int            `json:"version"`
	Universal  []jsonProp     `json:"universalProps"`
	File       jsonKind       `json:"file"`
	Kinds      []jsonKind     `json:"kinds"`
	Groups     []jsonGroup    `json:"groups"`
	Categories []jsonCategory `json:"categories"`
}

func exportType(t TypeSpec) *jsonType {
	switch v := t.(type) {
	case nil:
		return nil
	case basicType:
		return &jsonType{Kind: string(v)}
	case listType:
		return &jsonType{Kind: "List", Elem: exportType(v.Elem)}
	case varType:
		return &jsonType{Kind: "Var", Name: v.Name}
	case elemOfType:
		return &jsonType{Kind: "ElemOf", Prop: v.Prop}
	case ofPropType:
		return &jsonType{Kind: "OfProp", Prop: v.Prop}
	case ofChildType:
		return &jsonType{Kind: "OfChild", Role: v.Role}
	}
	panic(fmt.Sprintf("schema: unexported TypeSpec %T", t))
}

func exportPropType(t PropType) jsonPropType {
	switch v := t.(type) {
	case Value:
		return jsonPropType{Kind: "Value", Type: exportType(v.T), Const: v.Const}
	case Name:
		return jsonPropType{Kind: "Name", Values: v.Values}
	case TypeExpr:
		return jsonPropType{Kind: "TypeExpr"}
	case Token:
		return jsonPropType{Kind: "Token", Categories: v.Categories}
	case Handler:
		return jsonPropType{Kind: "Handler", Payload: exportType(v.Payload)}
	case Path:
		return jsonPropType{Kind: "Path", Type: exportType(v.T), Writable: v.Writable}
	case OneOf:
		return jsonPropType{Kind: "OneOf", Values: v.Values}
	case IntRange:
		lo, hi := v.Lo, v.Hi
		return jsonPropType{Kind: "IntRange", Lo: &lo, Hi: &hi}
	}
	panic(fmt.Sprintf("schema: unexported PropType %T", t))
}

func exportProps(props []PropDef) []jsonProp {
	var out []jsonProp
	for _, p := range props {
		out = append(out, jsonProp{
			Key: p.Key, Type: exportPropType(p.Type), Required: p.Required, A11y: p.A11y,
			CSS: p.CSS, Class: p.Class, CSSTrue: p.CSSTrue, Doc: p.Doc,
		})
	}
	return out
}

func exportKind(k *KindDef) jsonKind {
	jk := jsonKind{
		Head: k.Head, Class: k.Class.String(), Doc: k.Doc, Example: k.Example,
		PropOrder: k.PropKeys(), Props: exportProps(k.Props), Uses: k.Uses,
		Result: exportType(k.Result), Interactive: k.Interactive, Rule: k.Rule, Emit: k.Emit,
	}
	if k.OpenProps != nil {
		p := exportPropType(k.OpenProps)
		jk.OpenProps = &p
	}
	for _, s := range k.Children {
		a := jsonAccept{Heads: s.Accept.Heads, Except: s.Accept.Except, Type: exportType(s.Accept.Type)}
		for _, c := range s.Accept.Classes {
			a.Classes = append(a.Classes, c.String())
		}
		for _, at := range s.Accept.Atoms {
			a.Atoms = append(a.Atoms, at.String())
		}
		jk.Children = append(jk.Children, jsonSlot{Role: s.Role, Accept: a, Min: s.Min, Max: s.Max})
	}
	for _, b := range k.Binds {
		jk.Binds = append(jk.Binds, jsonBind{Prop: b.Prop, Type: exportType(b.Type)})
	}
	if d := k.Declares; d != nil {
		jk.Declares = &jsonDeclares{NameProp: d.NameProp, Space: string(d.Space), Type: exportType(d.Type), Callable: d.Callable}
	}
	if h := k.HTML; h != nil {
		jh := &jsonHTML{Tag: h.Tag, Class: h.Class, Content: h.Content, BoolAttrs: h.BoolAttrs}
		for _, a := range h.Attrs {
			jh.Attrs = append(jh.Attrs, [2]string{a.Name, a.Value})
		}
		jk.HTML = jh
	}
	return jk
}

// Export returns the whole table as indented JSON.
func Export() ([]byte, error) {
	s := jsonSchema{
		Version:   LanguageVersion,
		Universal: exportProps(UniversalProps()),
		File:      exportKind(&fileKind),
	}
	for _, k := range all {
		s.Kinds = append(s.Kinds, exportKind(k))
	}
	for _, g := range groups {
		s.Groups = append(s.Groups, jsonGroup{Name: g.Name, Doc: g.Doc, Props: exportProps(g.Props)})
	}
	for _, c := range categories {
		s.Categories = append(s.Categories, jsonCategory{Name: c.Name, Keys: string(c.Keys), Doc: c.Doc})
	}
	return marshalIndent(s)
}

// ExportKind returns one kind (or the file pseudo-kind for "file") as
// indented JSON.
func ExportKind(head string) ([]byte, error) {
	if head == fileKind.Head {
		return marshalIndent(exportKind(&fileKind))
	}
	k, ok := byHead[head]
	if !ok {
		return nil, fmt.Errorf("unknown kind %q", head)
	}
	return marshalIndent(exportKind(k))
}

func marshalIndent(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
