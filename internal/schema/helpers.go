package schema

// Small constructors that keep the kind tables readable.

var exprAtoms = []Atom{AtomInt, AtomStr, AtomBool, AtomIdent}

// exprSlot is a child position holding an expression of type t.
func exprSlot(role string, t TypeSpec, min, max int) Slot {
	return Slot{Role: role, Min: min, Max: max,
		Accept: Accept{Classes: []Class{ClassExpr}, Atoms: exprAtoms, Type: t}}
}

// uiSlot is a child position holding UI nodes, optionally excluding more
// heads. App is never nested, so it is always excluded.
func uiSlot(role string, min, max int, except ...string) Slot {
	return Slot{Role: role, Min: min, Max: max,
		Accept: Accept{Classes: []Class{ClassUI}, Except: append([]string{"App"}, except...)}}
}

// headSlot is a child position holding nodes with specific heads.
func headSlot(role string, min, max int, heads ...string) Slot {
	return Slot{Role: role, Min: min, Max: max, Accept: Accept{Heads: heads}}
}

// typeSlot is a child position holding a type node.
func typeSlot(role string, min, max int) Slot {
	return Slot{Role: role, Min: min, Max: max,
		Accept: Accept{Classes: []Class{ClassType}, Atoms: []Atom{AtomIdent}}}
}

// atomSlot is a child position holding atoms of the given kinds.
func atomSlot(role string, min, max int, atoms ...Atom) Slot {
	return Slot{Role: role, Min: min, Max: max, Accept: Accept{Atoms: atoms}}
}

// req and opt build props.
func req(key string, t PropType, doc string) PropDef {
	return PropDef{Key: key, Type: t, Required: true, Doc: doc}
}

func opt(key string, t PropType, doc string) PropDef {
	return PropDef{Key: key, Type: t, Doc: doc}
}

// reqA is a required prop whose absence is an accessibility error.
func reqA(key string, t PropType, doc string) PropDef {
	return PropDef{Key: key, Type: t, Required: true, A11y: true, Doc: doc}
}

// style builds a style-group prop with its CSS property and class prefix.
func style(key string, t PropType, css, class, doc string) PropDef {
	return PropDef{Key: key, Type: t, CSS: css, Class: class, Doc: doc}
}
