// Command keel is the Keel compiler CLI. At this stage it offers parsing
// and canonical formatting; the full command set arrives with the engine
// layer.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/format"
	"github.com/npeters-dev/keel/internal/gen"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/theme"
)

// Exit codes: 0 ok, 1 diagnostics with errors, 2 usage or I/O error.
const (
	exitOK    = 0
	exitDiag  = 1
	exitUsage = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = `usage: keel <command> [args]

commands:
  check <file>              parse and check a file against the schema
  build [-o dir] <file>     compile a file to index.html, app.css and app.js (default dir: dist)
  fmt [-w] <file>           print the canonical form of a file (-w rewrites it)
  schema [--kind K]         print the language schema as JSON
  schema --diagnostics      print the diagnostic code catalogue as JSON
  parse <file>              dump the parsed tree (debugging aid)

Diagnostics are printed as a JSON array on stdout; the exit code is 1 if
there are errors.
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return exitUsage
	}
	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "schema":
		return runSchema(args[1:], stdout, stderr)
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "fmt":
		return runFmt(args[1:], stdout, stderr)
	case "parse":
		return runParse(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	fmt.Fprintf(stderr, "keel: unknown command %q\n\n%s", args[0], usage)
	return exitUsage
}

func load(path string) (*ir.Source, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ir.NewSource(path, text), nil
}

func writeDiagnostics(w io.Writer, ds []diag.Diagnostic) {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(ds)
}

// blocksFormat reports whether a diagnostic prevents formatting. A prop
// after a child (E0008) does not: formatting is its fix.
func blocksFormat(d diag.Diagnostic) bool {
	return d.Severity == diag.Error && d.Code != "E0008"
}

func runFmt(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fmt", flag.ContinueOnError)
	fs.SetOutput(stderr)
	write := fs.Bool("w", false, "rewrite the file in place")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprint(stderr, "usage: keel fmt [-w] <file>\n")
		return exitUsage
	}
	path := fs.Arg(0)
	src, err := load(path)
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	tree, ds := syntax.Parse(src)
	for _, d := range ds {
		if blocksFormat(d) {
			writeDiagnostics(stdout, ds)
			return exitDiag
		}
	}
	out := format.Format(tree, format.Options{Order: schema.CanonicalPropOrder, EnsureVersion: true})
	if !*write {
		_, _ = stdout.Write(out)
		return exitOK
	}
	if string(out) == string(src.Text) {
		return exitOK
	}
	if err := writeFileAtomic(path, out); err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	return exitOK
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprint(stderr, "usage: keel check <file>\n")
		return exitUsage
	}
	src, err := load(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	ds := checkSource(src)
	if len(ds) > diag.Limit {
		ds = ds[:diag.Limit]
	}
	if ds == nil {
		ds = []diag.Diagnostic{}
	}
	writeDiagnostics(stdout, ds)
	if diag.HasErrors(ds) {
		return exitDiag
	}
	return exitOK
}

// checkSource runs the front end in stages: parse, then structure, then
// types. A later stage runs only if the earlier ones found no errors, so a
// mistake is reported once and not as a cascade. After parse errors the
// structure pass still runs on the partial tree, which helps with typos.
func checkSource(src *ir.Source) []diag.Diagnostic {
	tree, ds := syntax.Parse(src)
	if diag.HasErrors(ds) {
		ds = append(ds, check.Structure(tree)...)
	} else {
		_, more := check.Check(tree, theme.Default())
		ds = append(ds, more...)
	}
	diag.Sort(ds)
	return ds
}

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("o", "dist", "output directory")
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}
	if fs.NArg() != 1 {
		fmt.Fprint(stderr, "usage: keel build [-o dir] <file>\n")
		return exitUsage
	}
	src, err := load(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	tree, ds := syntax.Parse(src)
	if diag.HasErrors(ds) {
		writeDiagnostics(stdout, checkSource(src))
		return exitDiag
	}
	typed, more := check.Check(tree, theme.Default())
	if diag.HasErrors(more) {
		diag.Sort(more)
		writeDiagnostics(stdout, more)
		return exitDiag
	}
	out, err := gen.Generate(typed, theme.Default())
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	files := []struct {
		name string
		data []byte
	}{{"index.html", out.HTML}, {"app.css", out.CSS}, {"app.js", out.JS}}
	for _, f := range files {
		if err := writeFileAtomic(filepath.Join(*outDir, f.name), f.data); err != nil {
			fmt.Fprintf(stderr, "keel: %v\n", err)
			return exitUsage
		}
	}
	return exitOK
}

func runSchema(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("schema", flag.ContinueOnError)
	fs.SetOutput(stderr)
	kind := fs.String("kind", "", "print only this kind (or \"file\")")
	diags := fs.Bool("diagnostics", false, "print the diagnostic code catalogue")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		fmt.Fprint(stderr, "usage: keel schema [--kind K | --diagnostics]\n")
		return exitUsage
	}
	var out []byte
	var err error
	switch {
	case *diags:
		out, err = json.MarshalIndent(diag.Catalog(), "", "  ")
		out = append(out, '\n')
	case *kind != "":
		out, err = schema.ExportKind(*kind)
	default:
		out, err = schema.Export()
	}
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	_, _ = stdout.Write(out)
	return exitOK
}

func runParse(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprint(stderr, "usage: keel parse <file>\n")
		return exitUsage
	}
	src, err := load(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "keel: %v\n", err)
		return exitUsage
	}
	tree, ds := syntax.Parse(src)
	if len(ds) > 0 {
		writeDiagnostics(stdout, ds)
		return exitDiag
	}
	fmt.Fprint(stdout, ir.Dump(tree))
	return exitOK
}

// writeFileAtomic writes data to a temp file in the same directory and
// renames it over path, keeping the original file mode.
func writeFileAtomic(path string, data []byte) error {
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".keel-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() { _ = os.Remove(name) }
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(name, path); err != nil {
		cleanup()
		return err
	}
	return nil
}
