package diag

import "sort"

// Entry is the static data of one diagnostic code.
type Entry struct {
	Severity Severity
	Title    string
}

// catalog lists every code. Codes are assigned once and never reused.
var catalog = map[string]Entry{
	"E0001": {Error, "Unexpected character"},
	"E0002": {Error, "Unterminated string"},
	"E0003": {Error, "Dot in identifier"},
	"E0004": {Error, "Unclosed ("},
	"E0005": {Error, "Unexpected )"},
	"E0006": {Error, "Expected a head identifier after ("},
	"E0007": {Error, "Keyword without a value"},
	"E0008": {Error, "Prop after child"},
	"E0009": {Error, "Duplicate prop"},
}

// Lookup returns the catalog entry for code.
func Lookup(code string) (Entry, bool) {
	e, ok := catalog[code]
	return e, ok
}

// Codes returns every known code in ascending order.
func Codes() []string {
	out := make([]string, 0, len(catalog))
	for c := range catalog {
		out = append(out, c)
	}
	sort.Strings(out)
	return out
}
