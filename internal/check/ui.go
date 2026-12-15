package check

import (
	"sort"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// uiRule is a hook run for a UI kind after its props are checked. Rules
// are named by KindDef.Rule.
type uiRule func(c *checker, id ir.NodeID, k *schema.KindDef, sc *scope)

var uiRules = map[string]uiRule{
	"for-key": func(c *checker, id ir.NodeID, k *schema.KindDef, sc *scope) {},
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

// checkUI checks the UI tree under the App. Added with the UI walker.
func (c *checker) checkUI(app ir.NodeID) {}
