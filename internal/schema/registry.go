package schema

// Universal props: every kind accepts them (see docs/language/rules.md).
var (
	idProp   = PropDef{Key: "id", Type: Value{T: TStr, Const: true}, Doc: "Stable address for tools; unique within the file."}
	noteProp = PropDef{Key: "note", Type: Value{T: TStr, Const: true}, Doc: "A comment; the only comment mechanism."}
)

var (
	all      []*KindDef
	byHead   map[string]*KindDef
	groupMap map[string]*GroupDef
)

func init() {
	for _, list := range [][]KindDef{uiKinds, structKinds, declKinds, typeKinds, exprKinds} {
		for i := range list {
			all = append(all, &list[i])
		}
	}
	byHead = make(map[string]*KindDef, len(all))
	for _, k := range all {
		byHead[k.Head] = k
	}
	groupMap = make(map[string]*GroupDef, len(groups))
	for i := range groups {
		groupMap[groups[i].Name] = &groups[i]
	}
}

// Lookup returns the kind with the given head. The file pseudo-kind is not
// reachable this way.
func Lookup(head string) (*KindDef, bool) {
	k, ok := byHead[head]
	return k, ok
}

// All returns every kind in definition order (UI, structure, declarations,
// types, expressions). The file pseudo-kind is not included.
func All() []*KindDef { return all }

// File returns the pseudo-kind describing a whole file.
func File() *KindDef { return &fileKind }

// Group returns a shared prop group.
func Group(name string) (*GroupDef, bool) {
	g, ok := groupMap[name]
	return g, ok
}

// Groups returns every group in definition order.
func Groups() []GroupDef { return groups }

// Categories returns the token categories in definition order.
func Categories() []Category { return categories }

// CategoryByName looks up a token category.
func CategoryByName(name string) (Category, bool) {
	for _, c := range categories {
		if c.Name == name {
			return c, true
		}
	}
	return Category{}, false
}

// UniversalProps returns the props every kind accepts: id and note.
func UniversalProps() []PropDef { return []PropDef{idProp, noteProp} }

// AllProps returns every prop k accepts in canonical order: id, the kind's
// own props, the props of its groups, then note.
func (k *KindDef) AllProps() []PropDef {
	out := []PropDef{idProp}
	out = append(out, k.Props...)
	for _, g := range k.Uses {
		if gd, ok := groupMap[g]; ok {
			out = append(out, gd.Props...)
		}
	}
	return append(out, noteProp)
}

// Prop returns the definition of the prop with the given key.
func (k *KindDef) Prop(key string) (PropDef, bool) {
	for _, p := range k.AllProps() {
		if p.Key == key {
			return p, true
		}
	}
	return PropDef{}, false
}

// PropKeys returns the keys of AllProps.
func (k *KindDef) PropKeys() []string {
	props := k.AllProps()
	keys := make([]string, len(props))
	for i, p := range props {
		keys[i] = p.Key
	}
	return keys
}

// CanonicalPropOrder returns the formatter's prop order for head, or nil
// for an unknown head (the formatter then keeps the source order).
func CanonicalPropOrder(head string) []string {
	k, ok := byHead[head]
	if !ok {
		return nil
	}
	return k.PropKeys()
}
