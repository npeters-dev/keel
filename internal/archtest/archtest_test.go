package archtest

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/npeters-dev/keel/"

// layer of each package under internal/. Every package must be listed, so
// adding one forces a decision.
var layer = map[string]string{
	"ir": "pipeline", "diag": "pipeline", "syntax": "pipeline", "schema": "pipeline", "path": "pipeline",
	"format": "pipeline", "theme": "pipeline", "check": "pipeline", "gen": "pipeline", "runtime": "pipeline",
	"engine":   "engine",
	"cli":      "adapter",
	"mcp":      "adapter",
	"dev":      "adapter",
	"testutil": "support",
	"archtest": "support",
	"doctest":  "support",
}

// allowed internal imports of the adapters; testutil is for tests only.
var adapterMay = map[string]bool{"engine": true, "diag": true, "testutil": true}

// leaves import nothing from the module.
var leaves = map[string]bool{"ir": true, "runtime": true, "testutil": true}

// imports returns, per package directory (relative to the module root, such
// as "internal/gen" or "cmd/keel"), the module packages it imports.
func imports(t *testing.T) map[string]map[string]bool {
	t.Helper()
	root := "../.."
	out := map[string]map[string]bool{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") && p != root || d.Name() == "testdata" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		dir, _ := filepath.Rel(root, filepath.Dir(p))
		dir = filepath.ToSlash(dir)
		if out[dir] == nil {
			out[dir] = map[string]bool{}
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if strings.HasPrefix(path, module) {
				out[dir][strings.TrimPrefix(path, module)] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sorted(m map[string]bool) []string {
	var s []string
	for k := range m {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}

func TestEveryPackageHasALayer(t *testing.T) {
	for dir := range imports(t) {
		if name, ok := strings.CutPrefix(dir, "internal/"); ok {
			if strings.Contains(name, "/") {
				t.Errorf("%s: nested packages are not classified; add a rule", dir)
			} else if layer[name] == "" {
				t.Errorf("%s has no layer in archtest: classify it as pipeline, engine, adapter or support", dir)
			}
		}
	}
}

func TestImportDirection(t *testing.T) {
	for dir, deps := range imports(t) {
		name, ok := strings.CutPrefix(dir, "internal/")
		if !ok {
			continue
		}
		for _, dep := range sorted(deps) {
			depName, internal := strings.CutPrefix(dep, "internal/")
			switch {
			case strings.HasPrefix(dep, "cmd/"):
				t.Errorf("%s imports %s: no package imports a command", dir, dep)
			case !internal || depName == name:
			case layer[name] == "pipeline" && (layer[depName] == "engine" || layer[depName] == "adapter"):
				t.Errorf("%s (pipeline) imports %s: the pipeline never imports the engine or an adapter", dir, dep)
			case layer[name] == "engine" && layer[depName] == "adapter":
				t.Errorf("%s (engine) imports %s: the engine never imports an adapter", dir, dep)
			case layer[name] == "adapter" && !adapterMay[depName]:
				t.Errorf("%s (adapter) imports %s: adapters talk to the engine only (and diag types)", dir, dep)
			case leaves[name] && name != "testutil" && layer[depName] != "support":
				t.Errorf("%s imports %s but must import nothing from the module", dir, dep)
			}
		}
	}
}

func TestCommandsImportOnlyAdapters(t *testing.T) {
	for dir, deps := range imports(t) {
		if !strings.HasPrefix(dir, "cmd/") {
			continue
		}
		for _, dep := range sorted(deps) {
			name := strings.TrimPrefix(dep, "internal/")
			if layer[name] != "adapter" && layer[name] != "support" {
				t.Errorf("%s imports %s: commands import adapters only", dir, dep)
			}
		}
	}
}

func TestSchemaDoesNotDependOnThePipeline(t *testing.T) {
	for _, dep := range sorted(imports(t)["internal/schema"]) {
		if dep != "internal/testutil" && dep != "internal/ir" && dep != "internal/schema" {
			t.Errorf("schema imports %s; it may import only ir", dep)
		}
	}
}
