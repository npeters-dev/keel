package doctest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/theme"
)

const root = "../.."

// markdownFiles lists every doc that may hold Keel code.
func markdownFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") && p != root || d.Name() == "testdata" || d.Name() == "node_modules" || d.Name() == "dist") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".md") {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

var fence = regexp.MustCompile("(?s)```keel\n(.*?)```")

// Every fenced block labelled exactly `keel` is a complete, valid program
// (docs/conventions.md); partial snippets and design sketches are labelled
// `keel fragment`.
func TestKeelBlocksAreValidPrograms(t *testing.T) {
	blocks := 0
	for _, f := range markdownFiles(t) {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for i, m := range fence.FindAllStringSubmatch(string(data), -1) {
			blocks++
			name := filepath.ToSlash(f) + "#" + string(rune('1'+i))
			tree, ds := syntax.Parse(ir.NewSource(name, []byte(m[1])))
			if diag.HasErrors(ds) {
				t.Errorf("%s does not parse: %v", name, ds)
				continue
			}
			if _, ds := check.Check(tree, theme.Default()); len(ds) > 0 {
				t.Errorf("%s does not check: %v", name, ds)
			}
		}
	}
	if blocks < 3 {
		t.Errorf("found %d keel blocks, the docs have at least 3", blocks)
	}
}

var span = regexp.MustCompile("`([^`]+)`")

// The catalogue is maintained by hand until it is generated (Tier 1); this
// test keeps it complete: every kind of the schema table is named in it, and
// the row of a kind names each of the kind's own props.
func TestCatalogueCoversTheSchemaTable(t *testing.T) {
	data, err := os.ReadFile(root + "/docs/language/catalogue.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	named := map[string]bool{}
	for _, m := range span.FindAllStringSubmatch(doc, -1) {
		for _, w := range strings.Fields(strings.NewReplacer("(", " ", ")", " ").Replace(m[1])) {
			named[w] = true
		}
	}
	// rows of the tables whose first column is the kind (not the group tables)
	rows := map[string]string{}
	inKinds := false
	for _, line := range strings.Split(doc, "\n") {
		switch {
		case strings.HasPrefix(line, "| Kind |"):
			inKinds = true
		case !strings.HasPrefix(line, "|"):
			inKinds = false
		case inKinds && strings.HasPrefix(line, "| `"):
			head := line[3 : strings.Index(line[3:], "`")+3]
			rows[head] = line
		}
	}
	for _, k := range schema.All() {
		if !named[k.Head] {
			t.Errorf("kind %s is not named in docs/language/catalogue.md", k.Head)
		}
		row, ok := rows[k.Head]
		if !ok {
			continue // grouped rows (expression kinds) are checked by name above
		}
		for _, p := range k.Props {
			if !strings.Contains(row, "`"+p.Key) {
				t.Errorf("the catalogue row of %s does not name its prop :%s", k.Head, p.Key)
			}
		}
	}
}
