package schema

// fileKind is the pseudo-kind that describes a whole file. It is not
// reachable by head: `(file ...)` in source is an unknown kind.
var fileKind = KindDef{
	Head:  "file",
	Class: ClassFile,
	Doc:   "A Keel file: an optional version node, type and theme declarations, then exactly one App.",
	Children: []Slot{
		headSlot("version", 0, 1, "keel"),
		headSlot("decl", 0, -1, "type", "theme"),
		headSlot("app", 1, 1, "App"),
	},
	Example: `(keel :version 1)

(type :name Todo (Record :id Int :text Str :done Bool))

(App :title "Todos" (Text :text "Hello"))`,
}
