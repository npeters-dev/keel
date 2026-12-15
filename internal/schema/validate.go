package schema

import (
	"fmt"
	"regexp"
	"unicode"
)

var hookName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// operatorHeads are the symbolic heads that count as lowercase.
var operatorHeads = map[string]bool{
	"+": true, "-": true, "*": true, "=": true, "!=": true,
	"<": true, "<=": true, ">": true, ">=": true,
}

// Validate checks the table's internal consistency and returns every
// problem found. A non-empty result is a bug in the table.
func Validate() []error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	seen := map[string]bool{}
	for _, k := range all {
		if seen[k.Head] {
			add("duplicate head %q", k.Head)
		}
		seen[k.Head] = true
	}
	if seen[fileKind.Head] {
		add("head %q is reserved for the file pseudo-kind", fileKind.Head)
	}

	for _, k := range append([]*KindDef{&fileKind}, all...) {
		errs = append(errs, validateKind(k)...)
	}

	gseen := map[string]bool{}
	for _, g := range groups {
		if gseen[g.Name] {
			add("duplicate group %q", g.Name)
		}
		gseen[g.Name] = true
		keys := map[string]bool{"id": true, "note": true}
		for _, p := range g.Props {
			if keys[p.Key] {
				add("group %s: duplicate or reserved prop %q", g.Name, p.Key)
			}
			keys[p.Key] = true
			if p.CSS == "" || p.Class == "" {
				add("group %s: prop %q needs CSS and Class", g.Name, p.Key)
			}
			errs = append(errs, validateCSSProp(fmt.Sprintf("group %s prop %s", g.Name, p.Key), p)...)
			errs = append(errs, validatePropType(fmt.Sprintf("group %s prop %s", g.Name, p.Key), p.Type)...)
		}
	}
	// props must not collide across a kind's own props and its groups
	for _, k := range all {
		keys := map[string]bool{}
		for _, p := range k.AllProps() {
			if keys[p.Key] {
				add("%s: prop %q is defined twice (own props and groups must not overlap)", k.Head, p.Key)
			}
			keys[p.Key] = true
		}
	}

	cseen := map[string]bool{}
	for _, c := range categories {
		if cseen[c.Name] {
			add("duplicate category %q", c.Name)
		}
		cseen[c.Name] = true
		if c.Keys != KeysInt && c.Keys != KeysSym {
			add("category %s: bad key form %q", c.Name, c.Keys)
		}
	}
	return errs
}

func validateKind(k *KindDef) []error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", k.Head, fmt.Sprintf(format, args...)))
	}

	if k.Head == "" {
		add("empty head")
	}
	first := rune(0)
	if k.Head != "" {
		first = []rune(k.Head)[0]
	}
	switch k.Class {
	case ClassUI, ClassType:
		if !unicode.IsUpper(first) {
			add("class %s heads must be capitalized", k.Class)
		}
	case ClassExpr, ClassDecl, ClassStruct, ClassFile:
		if unicode.IsUpper(first) {
			add("class %s heads must be lowercase", k.Class)
		}
		if !unicode.IsLetter(first) && !operatorHeads[k.Head] {
			add("unknown operator head")
		}
	}
	if k.Doc == "" {
		add("missing Doc")
	}
	if k.Example == "" {
		add("missing Example")
	}
	if k.Class == ClassExpr && k.Result == nil {
		add("expression kinds need a Result type")
	}

	// props
	keys := map[string]bool{"id": true, "note": true}
	for _, p := range k.Props {
		if p.Key == "" {
			add("prop with empty key")
		}
		if keys[p.Key] {
			add("duplicate or reserved prop %q", p.Key)
		}
		keys[p.Key] = true
		if p.Type == nil {
			add("prop %q has no type", p.Key)
			continue
		}
		if p.A11y && !p.Required {
			add("prop %q: A11y props must be required", p.Key)
		}
		errs = append(errs, validatePropType(fmt.Sprintf("%s prop %s", k.Head, p.Key), p.Type)...)
		errs = append(errs, validateCSSProp(k.Head+" prop "+p.Key, p)...)
	}
	if k.OpenProps != nil {
		errs = append(errs, validatePropType(k.Head+" open props", k.OpenProps)...)
	}
	for _, g := range k.Uses {
		if _, ok := groupMap[g]; !ok {
			add("uses unknown group %q", g)
		}
	}

	// children
	roles := map[string]bool{}
	for _, s := range k.Children {
		if s.Role == "" {
			add("slot with empty role")
		}
		if roles[s.Role] {
			add("duplicate slot role %q", s.Role)
		}
		roles[s.Role] = true
		if s.Min < 0 || (s.Max >= 0 && s.Max < s.Min) {
			add("slot %q has bad bounds %d..%d", s.Role, s.Min, s.Max)
		}
		a := s.Accept
		if len(a.Classes) == 0 && len(a.Heads) == 0 && len(a.Atoms) == 0 {
			add("slot %q accepts nothing", s.Role)
		}
		for _, h := range append(append([]string{}, a.Heads...), a.Except...) {
			if _, ok := byHead[h]; !ok {
				add("slot %q names unknown head %q", s.Role, h)
			}
		}
	}

	// binds, declares and type references
	propKeys := map[string]PropDef{}
	for _, p := range k.AllProps() {
		propKeys[p.Key] = p
	}
	for _, b := range k.Binds {
		p, ok := propKeys[b.Prop]
		if !ok {
			add("Bind references unknown prop %q", b.Prop)
		} else if _, isName := p.Type.(Name); !isName {
			add("Bind prop %q must be a Name", b.Prop)
		}
		errs = append(errs, validateTypeRefs(k, roles, propKeys, b.Type)...)
	}
	if d := k.Declares; d != nil {
		p, ok := propKeys[d.NameProp]
		if !ok {
			add("Declares references unknown prop %q", d.NameProp)
		} else if _, isName := p.Type.(Name); !isName {
			add("Declares prop %q must be a Name", d.NameProp)
		}
		if d.Space == "" {
			add("Declares needs a Space")
		}
		if d.Type != nil {
			errs = append(errs, validateTypeRefs(k, roles, propKeys, d.Type)...)
		}
	}
	for _, s := range k.Children {
		if s.Accept.Type != nil {
			errs = append(errs, validateTypeRefs(k, roles, propKeys, s.Accept.Type)...)
		}
	}
	if k.Result != nil {
		errs = append(errs, validateTypeRefs(k, roles, propKeys, k.Result)...)
	}
	for _, p := range k.Props {
		errs = append(errs, validatePropTypeRefs(k, roles, propKeys, p.Type)...)
	}

	// hooks
	for _, h := range []string{k.Rule, k.Emit} {
		if h != "" && !hookName.MatchString(h) {
			add("malformed hook name %q", h)
		}
	}
	if k.Interactive {
		found := false
		for _, p := range k.Props {
			if p.A11y {
				found = true
			}
		}
		if !found {
			add("interactive kinds need an A11y prop")
		}
	}
	if k.HTML != nil && k.HTML.Tag == "" {
		add("HTML spec without a tag")
	}
	if h := k.HTML; h != nil {
		if h.Content != "" {
			if _, ok := k.Prop(h.Content); !ok {
				add("HTML content prop %q does not exist", h.Content)
			}
		}
		for _, b := range h.BoolAttrs {
			if _, ok := k.Prop(b); !ok {
				add("HTML boolean attribute prop %q does not exist", b)
			}
		}
	}
	if k.HTML != nil && k.Emit != "" {
		add("declares both an HTML spec and an Emit hook")
	}
	if k.Class == ClassUI && k.HTML == nil && k.Emit == "" {
		add("UI kinds need an HTML spec or an Emit hook")
	}
	return errs
}

// validateCSSProp checks the CSS mapping of a prop: a Class needs a CSS
// property, and a Bool prop with a Class needs the value applied when true.
func validateCSSProp(where string, p PropDef) []error {
	var errs []error
	if p.Class != "" && p.CSS == "" {
		errs = append(errs, fmt.Errorf("%s: Class without CSS", where))
	}
	if v, isValue := p.Type.(Value); isValue && p.Class != "" {
		if b, _ := BasicName(v.T); b == "Bool" && p.CSSTrue == "" {
			errs = append(errs, fmt.Errorf("%s: a Bool class prop needs CSSTrue", where))
		}
	}
	if p.CSSTrue != "" {
		if v, isValue := p.Type.(Value); !isValue || func() bool { b, _ := BasicName(v.T); return b != "Bool" }() {
			errs = append(errs, fmt.Errorf("%s: CSSTrue is only for Bool props", where))
		}
	}
	return errs
}

func validatePropType(where string, t PropType) []error {
	var errs []error
	add := func(format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", where, fmt.Sprintf(format, args...)))
	}
	switch v := t.(type) {
	case Value:
		if v.T == nil {
			add("Value without a type")
		}
	case Token:
		if len(v.Categories) == 0 {
			add("Token without categories")
		}
		for _, c := range v.Categories {
			if _, ok := CategoryByName(c); !ok {
				add("unknown token category %q", c)
			}
		}
	case OneOf:
		if len(v.Values) == 0 {
			add("OneOf without values")
		}
	case IntRange:
		if v.Lo > v.Hi {
			add("IntRange %d..%d is empty", v.Lo, v.Hi)
		}
	case Path:
		if v.T == nil {
			add("Path without a type")
		}
	}
	return errs
}

// validatePropTypeRefs checks the type references inside a prop type.
func validatePropTypeRefs(k *KindDef, roles map[string]bool, props map[string]PropDef, t PropType) []error {
	switch v := t.(type) {
	case Value:
		return validateTypeRefs(k, roles, props, v.T)
	case Path:
		return validateTypeRefs(k, roles, props, v.T)
	case Handler:
		if v.Payload != nil {
			return validateTypeRefs(k, roles, props, v.Payload)
		}
	}
	return nil
}

func validateTypeRefs(k *KindDef, roles map[string]bool, props map[string]PropDef, t TypeSpec) []error {
	var errs []error
	switch v := t.(type) {
	case listType:
		return validateTypeRefs(k, roles, props, v.Elem)
	case elemOfType:
		if _, ok := props[v.Prop]; !ok {
			errs = append(errs, fmt.Errorf("%s: elem(:%s) references an unknown prop", k.Head, v.Prop))
		}
	case ofPropType:
		p, ok := props[v.Prop]
		if !ok {
			errs = append(errs, fmt.Errorf("%s: type(:%s) references an unknown prop", k.Head, v.Prop))
		} else if _, isType := p.Type.(TypeExpr); !isType {
			errs = append(errs, fmt.Errorf("%s: type(:%s) must reference a TypeExpr prop", k.Head, v.Prop))
		}
	case ofChildType:
		if !roles[v.Role] {
			errs = append(errs, fmt.Errorf("%s: child(%s) references an unknown slot", k.Head, v.Role))
		}
	}
	return errs
}
