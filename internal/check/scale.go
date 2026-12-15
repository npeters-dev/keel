package check

import "github.com/npeters-dev/keel/internal/schema"

// Scale is what the type checker needs from a theme. It is declared here,
// not imported from internal/theme, so that check does not depend on
// theme (the theme loader depends on check). *theme.Theme satisfies it.
type Scale interface {
	// Keys lists the keys of a token category in declaration order.
	Keys(category string) []schema.TokenKey
	// Resolve returns the CSS value of a key.
	Resolve(category string, key schema.TokenKey) (string, bool)
}
