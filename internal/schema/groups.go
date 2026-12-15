package schema

// groups are the shared style prop sets. Values resolve through the
// active theme's scales, so valid token keys come from theme data.
var groups = []GroupDef{
	{Name: "box", Doc: "Box model and surface props.", Props: []PropDef{
		style("padding", Token{Categories: []string{"space"}}, "padding", "p", "Inner spacing."),
		style("margin", Token{Categories: []string{"space"}}, "margin", "m", "Outer spacing."),
		style("w", Token{Categories: []string{"space", "extent"}}, "width", "w", "Width: a space step or (sym full) (sym fit)."),
		style("h", Token{Categories: []string{"space", "extent"}}, "height", "h", "Height: a space step or (sym full) (sym fit)."),
		{Key: "grow", Type: Value{T: TBool, Const: true}, CSS: "flex-grow", Class: "grow", CSSTrue: "1",
			Doc: "Grow to fill free space in a stack."},
		style("bg", Token{Categories: []string{"color"}}, "background-color", "bg", "Background color role."),
		style("radius", Token{Categories: []string{"radius"}}, "border-radius", "r", "Corner radius."),
		style("elevation", Token{Categories: []string{"elevation"}}, "box-shadow", "e", "Shadow depth."),
	}},
	{Name: "flow", Doc: "Layout flow of a stack.", Props: []PropDef{
		style("gap", Token{Categories: []string{"space"}}, "gap", "gap", "Space between children."),
		style("align", OneOf{Values: []string{"start", "center", "end", "stretch"}}, "align-items", "al", "Cross-axis alignment."),
		style("justify", OneOf{Values: []string{"start", "center", "end", "between"}}, "justify-content", "ju", "Main-axis distribution."),
	}},
	{Name: "type", Doc: "Typography.", Props: []PropDef{
		style("size", Token{Categories: []string{"text"}}, "font-size", "fs", "Font size step."),
		style("weight", Token{Categories: []string{"weight"}}, "font-weight", "fw", "Font weight."),
		style("tone", Token{Categories: []string{"color"}}, "color", "tone", "Text color role."),
	}},
}
