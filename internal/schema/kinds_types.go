package schema

var typeKinds = []KindDef{
	{
		Head:     "List",
		Class:    ClassType,
		Doc:      "The type of lists with elements of one type.",
		Children: []Slot{typeSlot("element", 1, 1)},
		Example:  `(List Todo)`,
	},
	{
		Head:      "Record",
		Class:     ClassType,
		Doc:       "A record type: each prop is a field name and its type.",
		OpenProps: TypeExpr{},
		Example:   `(Record :id Int :text Str :done Bool)`,
	},
	{
		Head:     "Enum",
		Class:    ClassType,
		Doc:      "A type with a closed set of named variants.",
		Children: []Slot{atomSlot("variant", 1, -1, AtomIdent)},
		Example:  `(Enum all active done)`,
	},
}
