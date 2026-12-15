package check

import (
	"sort"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// uiRule is a hook run for a UI kind after its props are checked and
// before its children are. sc is the scope for the children. Rules are
// named by KindDef.Rule.
type uiRule func(c *checker, id ir.NodeID, k *schema.KindDef, sc *scope)

var uiRules = map[string]uiRule{
	"for-key": ruleForKey,
}

// MissingRules lists the hook names used by the schema table that have no
// implementation in the checker. A test requires it to be empty.
func MissingRules() []string {
	seen := map[string]bool{}
	var missing []string
	for _, k := range schema.All() {
		if k.Rule == "" || seen[k.Rule] {
			continue
		}
		seen[k.Rule] = true
		_, isExpr := exprRules[k.Rule]
		_, isUI := uiRules[k.Rule]
		if !isExpr && !isUI {
			missing = append(missing, k.Rule)
		}
	}
	sort.Strings(missing)
	return missing
}

// checkUI checks the App's props and its UI root.
func (c *checker) checkUI(app ir.NodeID) {
	n := c.node(app)
	k, ok := schema.Lookup(n.Head)
	if !ok {
		return
	}
	sc := (&scope{}).child()
	inner := c.checkPropsAt(app, k, newTenv(), sc, true)
	for _, ch := range n.Children {
		c.uiChild(ch, inner)
	}
}

// uiChild checks a child of a UI node: a UI kind or a structure kind such
// as then or else. Declarations are checked elsewhere.
func (c *checker) uiChild(id ir.NodeID, sc *scope) {
	n := c.node(id)
	if n.Kind != ir.List || c.opaque[id] {
		return
	}
	k, ok := schema.Lookup(n.Head)
	if !ok || (k.Class != schema.ClassUI && k.Class != schema.ClassStruct) {
		return
	}
	if len(k.Binds) > 0 && (c.taint[id] || c.propTainted(n)) {
		// A node that binds a name (a For) and has a structure error: its
		// children use a name that cannot be trusted, so they are not
		// checked. Everything else is checked part by part; a prop whose
		// value has an error is skipped in checkProp.
		return
	}
	inner := c.checkPropsAt(id, k, newTenv(), sc, true)
	if r, ok := uiRules[k.Rule]; ok && k.Rule != "" {
		r(c, id, k, inner)
	}
	for _, ch := range n.Children {
		c.uiChild(ch, inner)
	}
}

// ruleForKey checks a For: its :key must be a plain field path of the row,
// and the rows' source decides whether bindings inside can write back.
func ruleForKey(c *checker, id ir.NodeID, k *schema.KindDef, sc *scope) {
	n := c.node(id)
	binder, _, ok := c.propIdent(n, "as")
	if !ok {
		return
	}
	row := sc.vars[binder]
	if row == nil {
		return
	}
	fv := &forVar{node: id, binder: binder}
	row.fv = fv
	c.forSources[id] = fv

	if each, ok := n.Prop("each"); ok {
		src := c.source(each, sc.parent)
		fv.source, fv.reason = src.state, src.reason
	}

	keyID, ok := n.Prop("key")
	if !ok {
		return
	}
	key := c.node(keyID)
	plain := key.Kind == ir.List && key.Head == "field" && len(key.Children) == 2 &&
		c.node(key.Children[0]).Kind == ir.Ident && c.node(key.Children[0]).Text == binder
	if !plain {
		c.report(keyID, diag.E0403KeyNotFieldPath(c.src, c.label(keyID), binder))
		return
	}
	fv.keyField = c.node(key.Children[1]).Text
	// A missing field was already reported by typing the key; a field of
	// the wrong type is reported here.
	if rec, isRec := row.typ.(*RecordType); isRec {
		if _, has := rec.Field(fv.keyField); has {
			c.requireKeyField(keyID, row.typ, fv.keyField, "a For key identifies the row for write-back")
		}
	}
}
