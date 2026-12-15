package schema

var tT = TVar("T")

// intOp builds a binary Int operation.
func intOp(head, doc, example string) KindDef {
	return KindDef{
		Head: head, Class: ClassExpr, Doc: doc, Example: example,
		Children: []Slot{exprSlot("arg", TInt, 2, 2)},
		Result:   TInt,
	}
}

func cmpInt(head, example string) KindDef {
	return KindDef{
		Head: head, Class: ClassExpr, Doc: "Compares two Ints.", Example: example,
		Children: []Slot{exprSlot("arg", TInt, 2, 2)},
		Result:   TBool,
	}
}

func boolOp(head, doc, example string) KindDef {
	return KindDef{
		Head: head, Class: ClassExpr, Doc: doc, Example: example,
		Children: []Slot{exprSlot("arg", TBool, 2, 2)},
		Result:   TBool,
	}
}

var exprKinds = []KindDef{
	// values
	{
		Head:     "list",
		Class:    ClassExpr,
		Doc:      "A list literal. The empty list needs an expected type.",
		Children: []Slot{exprSlot("item", tT, 0, -1)},
		Result:   TList(tT),
		Rule:     "list",
		Example:  `(list 1 2 3)`,
	},
	{
		Head:      "record",
		Class:     ClassExpr,
		Doc:       "A record literal: each prop is a field and its value; all fields are required.",
		OpenProps: Value{T: TAny},
		Result:    TAny,
		Rule:      "record",
		Example:   `(record :id 1 :text "x" :done false)`,
	},
	{
		Head:     "sym",
		Class:    ClassExpr,
		Doc:      "An enum variant or token name, checked against the expected type.",
		Children: []Slot{atomSlot("name", 1, 1, AtomIdent)},
		Result:   TAny,
		Rule:     "sym",
		Example:  `(sym active)`,
	},
	{
		Head:  "field",
		Class: ClassExpr,
		Doc:   "Reads a field of a record: (field t done).",
		Children: []Slot{
			exprSlot("record", TAny, 1, 1),
			atomSlot("name", 1, 1, AtomIdent),
		},
		Result:  TAny,
		Rule:    "field",
		Example: `(field t done)`,
	},
	// arithmetic
	intOp("+", "Adds two Ints.", `(+ count 1)`),
	intOp("-", "Subtracts two Ints.", `(- count 1)`),
	intOp("*", "Multiplies two Ints.", `(* a b)`),
	intOp("div", "Integer division, truncating toward zero.", `(div a b)`),
	intOp("mod", "Integer remainder.", `(mod a b)`),
	// comparison
	{
		Head: "=", Class: ClassExpr, Doc: "Structural equality of two values of the same type.", Example: `(= remaining 0)`,
		Children: []Slot{exprSlot("arg", tT, 2, 2)}, Result: TBool, Rule: "equality",
	},
	{
		Head: "!=", Class: ClassExpr, Doc: "Structural inequality of two values of the same type.", Example: `(!= (trim draft) "")`,
		Children: []Slot{exprSlot("arg", tT, 2, 2)}, Result: TBool, Rule: "equality",
	},
	cmpInt("<", `(< a b)`),
	cmpInt("<=", `(<= a b)`),
	cmpInt(">", `(> a b)`),
	cmpInt(">=", `(>= a b)`),
	// logic
	boolOp("and", "True if both are true.", `(and a b)`),
	boolOp("or", "True if either is true.", `(or a b)`),
	{
		Head: "not", Class: ClassExpr, Doc: "Negates a Bool.", Example: `(not done)`,
		Children: []Slot{exprSlot("arg", TBool, 1, 1)}, Result: TBool,
	},
	// strings
	{
		Head:  "fmt",
		Class: ClassExpr,
		Doc:   "Formats values into a string: each {} in the constant format string takes the next argument.",
		Children: []Slot{
			atomSlot("format", 1, 1, AtomStr),
			exprSlot("arg", TDisplayable, 0, -1),
		},
		Result:  TStr,
		Rule:    "fmt",
		Example: `(fmt "{} left" remaining)`,
	},
	{
		Head: "trim", Class: ClassExpr, Doc: "Removes leading and trailing whitespace.", Example: `(trim draft)`,
		Children: []Slot{exprSlot("arg", TStr, 1, 1)}, Result: TStr,
	},
	// lists
	{
		Head: "count", Class: ClassExpr, Doc: "The number of items in a list.", Example: `(count todos)`,
		Children: []Slot{exprSlot("list", TList(tT), 1, 1)}, Result: TInt,
	},
	{
		Head: "next-id", Class: ClassExpr, Doc: "The next unused id for a list of records with an Int id field (max + 1, or 1).", Example: `(next-id todos)`,
		Children: []Slot{exprSlot("list", TList(tT), 1, 1)}, Result: TInt, Rule: "next-id",
	},
	{
		Head:  "where",
		Class: ClassExpr,
		Doc:   "The items of a list for which the predicate holds. The item is named by :as.",
		Props: []PropDef{
			req("in", Value{T: TList(tT)}, "The list to filter."),
			req("as", Name{}, "The name of the current item inside the predicate."),
		},
		Binds:    []Bind{{Prop: "as", Type: TElemOf("in")}},
		Children: []Slot{exprSlot("predicate", TBool, 1, 1)},
		Result:   TList(tT),
		Example:  `(where :in todos :as t (not (field t done)))`,
	},
	// control
	{
		Head:  "if",
		Class: ClassExpr,
		Doc:   "A conditional value: (if cond then else). Both branches have the same type.",
		Children: []Slot{
			exprSlot("test", TBool, 1, 1),
			exprSlot("then", tT, 1, 1),
			exprSlot("else", tT, 1, 1),
		},
		Result:  tT,
		Example: `(if done 1 0)`,
	},
	{
		Head:  "match",
		Class: ClassExpr,
		Doc:   "Selects a value by enum variant. It must cover every variant.",
		Children: []Slot{
			exprSlot("scrutinee", TAny, 1, 1),
			headSlot("case", 1, -1, "case"),
		},
		Result:  tT,
		Rule:    "match",
		Example: `(match filter (case (sym all) todos) (case (sym done) todos))`,
	},
	// mutations
	{
		Head:  "set",
		Class: ClassExpr,
		Doc:   "Action: assigns a value to a writable path.",
		Children: []Slot{
			exprSlot("path", tT, 1, 1),
			exprSlot("value", tT, 1, 1),
		},
		Result:  TAction,
		Rule:    "mutation-path",
		Example: `(set count (+ count 1))`,
	},
	{
		Head:  "push",
		Class: ClassExpr,
		Doc:   "Action: appends an item to a writable list path.",
		Children: []Slot{
			exprSlot("path", TList(tT), 1, 1),
			exprSlot("item", tT, 1, 1),
		},
		Result:  TAction,
		Rule:    "mutation-path",
		Example: `(push todos (record :id 1 :text "x" :done false))`,
	},
	{
		Head:  "remove",
		Class: ClassExpr,
		Doc:   "Action: removes the item whose key equals the given item's key (the id field unless :by names another).",
		Props: []PropDef{opt("by", Name{}, "The key field; defaults to id.")},
		Children: []Slot{
			exprSlot("path", TList(tT), 1, 1),
			exprSlot("item", tT, 1, 1),
		},
		Result:  TAction,
		Rule:    "mutation-path",
		Example: `(remove todos t)`,
	},
	{
		Head:     "toggle",
		Class:    ClassExpr,
		Doc:      "Action: flips a writable Bool path.",
		Children: []Slot{exprSlot("path", TBool, 1, 1)},
		Result:   TAction,
		Rule:     "mutation-path",
		Example:  `(toggle (field t done))`,
	},
	{
		Head:     "do",
		Class:    ClassExpr,
		Doc:      "Action: runs steps in order; each step sees the writes of the previous ones.",
		Children: []Slot{exprSlot("step", TAction, 1, -1)},
		Result:   TAction,
		Example:  `(do (set a 1) (set b 2))`,
	},
	{
		Head:  "when",
		Class: ClassExpr,
		Doc:   "Action: runs the action only if the condition is true.",
		Children: []Slot{
			exprSlot("test", TBool, 1, 1),
			exprSlot("action", TAction, 1, 1),
		},
		Result:  TAction,
		Example: `(when (!= (trim draft) "") (set draft ""))`,
	},
}
