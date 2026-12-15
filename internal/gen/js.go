package gen

import (
	"encoding/json"
	"strings"
)

// jsString returns s as a JavaScript string literal.
func jsString(s string) string {
	b, _ := json.Marshal(s)
	out := string(b)
	out = strings.ReplaceAll(out, "\u2028", `\u2028`)
	out = strings.ReplaceAll(out, "\u2029", `\u2029`)
	return out
}

// mangle turns a Keel name into a JavaScript identifier. The mapping is
// injective: letters and digits stay, `_` becomes `__`, `-` becomes `_h`
// and `?` becomes `_q`, so two different Keel names never collide.
func mangle(prefix, name string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for i := 0; i < len(name); i++ {
		switch c := name[i]; c {
		case '_':
			b.WriteString("__")
		case '-':
			b.WriteString("_h")
		case '?':
			b.WriteString("_q")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

var jsReserved = map[string]bool{
	"break": true, "case": true, "catch": true, "class": true, "const": true, "continue": true,
	"debugger": true, "default": true, "delete": true, "do": true, "else": true, "enum": true,
	"export": true, "extends": true, "false": true, "finally": true, "for": true, "function": true,
	"if": true, "import": true, "in": true, "instanceof": true, "new": true, "null": true,
	"return": true, "super": true, "switch": true, "this": true, "throw": true, "true": true,
	"try": true, "typeof": true, "var": true, "void": true, "while": true, "with": true, "yield": true,
}

func isJSIdent(s string) bool {
	if s == "" || jsReserved[s] {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		if !letter && !(i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

// jsMember is `obj.name` or `obj["name"]`.
func jsMember(obj, name string) string {
	if isJSIdent(name) {
		return obj + "." + name
	}
	return obj + "[" + jsString(name) + "]"
}

// jsKey is a property name in an object literal.
func jsKey(name string) string {
	if isJSIdent(name) {
		return name
	}
	return jsString(name)
}
