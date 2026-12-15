package schema

var structKinds = []KindDef{
	{
		Head:     "then",
		Class:    ClassStruct,
		Doc:      "The branch of an If shown while its test is true.",
		Children: []Slot{uiSlot("body", 1, 1)},
		Example:  `(then (Text :text "yes"))`,
	},
	{
		Head:     "else",
		Class:    ClassStruct,
		Doc:      "The branch of an If shown while its test is false.",
		Children: []Slot{uiSlot("body", 1, 1)},
		Example:  `(else (Text :text "no"))`,
	},
	{
		Head:  "case",
		Class: ClassStruct,
		Doc:   "One arm of a match: a (sym variant) pattern and the value for it.",
		Children: []Slot{
			headSlot("pattern", 1, 1, "sym"),
			exprSlot("value", TVar("T"), 1, 1),
		},
		Example: `(case (sym all) todos)`,
	},
	{
		Head:  "param",
		Class: ClassStruct,
		Doc:   "A typed parameter of an action.",
		Props: []PropDef{
			req("name", Name{}, "The parameter name."),
			req("type", TypeExpr{}, "The parameter type."),
		},
		Binds:   []Bind{{Prop: "name", Type: TOfProp("type")}},
		Example: `(param :name t :type Todo)`,
	},
}
