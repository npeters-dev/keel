package schema

import "strconv"

// TokenKey identifies one entry of a token category: an Int step such as 4
// or a symbol such as primary. It is comparable and usable as a map key.
type TokenKey struct {
	IsSym bool
	Int   int64
	Sym   string
}

// IntKey returns the key for an Int step.
func IntKey(n int64) TokenKey { return TokenKey{Int: n} }

// SymKey returns the key for a symbol.
func SymKey(name string) TokenKey { return TokenKey{IsSym: true, Sym: name} }

// Form is the key form of k.
func (k TokenKey) Form() KeyForm {
	if k.IsSym {
		return KeysSym
	}
	return KeysInt
}

// String is the key's bare name: "4" or "primary". It is also the suffix
// of its CSS variable and atomic class.
func (k TokenKey) String() string {
	if k.IsSym {
		return k.Sym
	}
	return strconv.FormatInt(k.Int, 10)
}

// Source is the key as written in Keel: "4" or "(sym primary)".
func (k TokenKey) Source() string {
	if k.IsSym {
		return "(sym " + k.Sym + ")"
	}
	return strconv.FormatInt(k.Int, 10)
}
