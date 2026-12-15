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

	"E0101": {Error, "Unknown kind"},
	"E0102": {Error, "Unknown prop"},
	"E0103": {Error, "Missing required prop"},
	"E0104": {Error, "Node not allowed here"},
	"E0105": {Error, "Too few children"},
	"E0106": {Error, "Too many children"},
	"E0107": {Error, "Children out of order"},
	"E0108": {Error, "File structure violation"},
	"E0109": {Error, "Duplicate :id"},
	"E0110": {Error, "Duplicate declaration name"},

	"E0201": {Error, "Type mismatch"},
	"E0202": {Error, "Unresolved reference"},
	"E0203": {Error, "Field access on a non-record"},
	"E0204": {Error, "Unknown field"},
	"E0205": {Error, "Non-exhaustive match"},
	"E0206": {Error, "Unknown variant"},
	"E0207": {Error, "Literal required"},
	"E0208": {Error, "Expected type needed"},
	"E0210": {Error, "fmt placeholder count mismatch"},
	"E0211": {Error, "Value not displayable by fmt"},
	"E0212": {Error, "Wrong argument count for an action call"},
	"E0213": {Error, "Record literal missing a field"},
	"E0215": {Error, "Duplicate match case"},
	"E0301": {Error, "Token key not in the theme's scale"},
	"E0302": {Error, "Wrong token form"},
	"E0311": {Error, "Invalid token value"},

	"E0401": {Error, "Path not writable"},
	"E0402": {Error, "Write to a For key field"},
	"E0403": {Error, "For key must be a plain field path"},
	"E0404": {Error, "Cycle in derived"},
	"E0405": {Error, "Cycle between actions"},
	"E0406": {Error, "Record lacks the key field"},

	"A0101": {Error, "Missing accessible name"},
}

// Lookup returns the catalog entry for code.
func Lookup(code string) (Entry, bool) {
	e, ok := catalog[code]
	return e, ok
}

// CatalogEntry is one row of the dumped catalogue.
type CatalogEntry struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	Title    string   `json:"title"`
}

// Catalog returns every code with its default severity and title, in
// ascending code order.
func Catalog() []CatalogEntry {
	codes := Codes()
	out := make([]CatalogEntry, len(codes))
	for i, c := range codes {
		e := catalog[c]
		out[i] = CatalogEntry{Code: c, Severity: e.Severity, Title: e.Title}
	}
	return out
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
