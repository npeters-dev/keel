// Package runtime embeds the small JavaScript runtime that generated
// applications include. It is plain, readable source; the compiler's
// output inlines it.
package runtime

import _ "embed"

// Source is the runtime's JavaScript.
//
//go:embed runtime.js
var Source string
