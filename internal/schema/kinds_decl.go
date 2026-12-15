package schema

var declKinds = []KindDef{
	{
		Head:     "type",
		Class:    ClassDecl,
		Doc:      "Names a type, usually a record.",
		Props:    []PropDef{req("name", Name{}, "The type name.")},
		Children: []Slot{typeSlot("definition", 1, 1)},
		Declares: &Declares{NameProp: "name", Space: SpaceType},
		Example:  `(type :name Todo (Record :id Int :text Str :done Bool))`,
	},
	{
		Head:  "state",
		Class: ClassDecl,
		Doc:   "Mutable application state with a constant initial value.",
		Props: []PropDef{
			req("name", Name{}, "The state name."),
			req("type", TypeExpr{}, "The state type."),
			req("init", Value{T: TOfProp("type"), Const: true}, "The initial value (a literal, list, record or sym)."),
		},
		Declares: &Declares{NameProp: "name", Space: SpaceValue, Type: TOfProp("type")},
		Example:  `(state :name count :type Int :init 0)`,
	},
	{
		Head:     "derived",
		Class:    ClassDecl,
		Doc:      "A value computed from state and other derived values.",
		Props:    []PropDef{req("name", Name{}, "The derived value's name.")},
		Children: []Slot{exprSlot("value", TAny, 1, 1)},
		Declares: &Declares{NameProp: "name", Space: SpaceValue, Type: TOfChild("value")},
		Example:  `(derived :name total (+ a b))`,
	},
	{
		Head:  "action",
		Class: ClassDecl,
		Doc:   "A named, typed, inlined handler. Invoked as (name args...).",
		Props: []PropDef{req("name", Name{}, "The action name.")},
		Children: []Slot{
			headSlot("param", 0, -1, "param"),
			exprSlot("body", TAction, 1, 1),
		},
		Declares: &Declares{NameProp: "name", Space: SpaceValue, Callable: true},
		Example:  `(action :name reset (set count 0))`,
	},
	{
		Head:  "theme",
		Class: ClassDecl,
		Doc:   "A set of design tokens. Tier 0 ships only the embedded default theme.",
		Props: []PropDef{
			req("name", Name{}, "The theme name."),
			opt("extends", Name{}, "The theme this one builds on."),
		},
		Children: []Slot{headSlot("token", 0, -1, "token")},
		Declares: &Declares{NameProp: "name", Space: SpaceTheme},
		Example:  `(theme :name brand :extends default (token :category color :key (sym primary) :value "#7c3aed"))`,
	},
	{
		Head:  "token",
		Class: ClassDecl,
		Doc:   "One entry of a theme: a category, a key in that category and its CSS value.",
		Props: []PropDef{
			req("category", Name{Values: categoryNames()}, "The token category."),
			req("key", Value{T: TAny, Const: true}, "An Int or (sym name) key within the category."),
			req("value", Value{T: TStr, Const: true}, "The CSS value."),
		},
		Example: `(token :category space :key 4 :value "1rem")`,
	},
	{
		Head:    "keel",
		Class:   ClassDecl,
		Doc:     "The language version of the file. The formatter always writes it first.",
		Props:   []PropDef{req("version", Value{T: TInt, Const: true}, "The language version.")},
		Example: `(keel :version 1)`,
	},
}
