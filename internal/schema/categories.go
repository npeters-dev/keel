package schema

// categories is the closed set of token categories. The theme owns each
// category's scale: which keys exist and what they resolve to.
var categories = []Category{
	{Name: "space", Keys: KeysInt, Doc: "Spacing steps for gap, padding, margin and sizes."},
	{Name: "extent", Keys: KeysSym, Doc: "Size keywords for width and height: full, fit."},
	{Name: "text", Keys: KeysInt, Doc: "Font size steps."},
	{Name: "radius", Keys: KeysInt, Doc: "Corner radius steps."},
	{Name: "elevation", Keys: KeysInt, Doc: "Shadow depth steps."},
	{Name: "weight", Keys: KeysSym, Doc: "Font weights: regular, medium, bold."},
	{Name: "color", Keys: KeysSym, Doc: "Semantic color roles: surface, text, primary, ..."},
	{Name: "font", Keys: KeysSym, Doc: "Font stacks: body, mono."},
}

func categoryNames() []string {
	out := make([]string, len(categories))
	for i, c := range categories {
		out[i] = c.Name
	}
	return out
}
