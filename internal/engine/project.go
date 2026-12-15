package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/syntax"
	"github.com/npeters-dev/keel/internal/theme"
)

// Options configure a Project.
type Options struct {
	// UnconfinedOutput lets `build` write outside the project root. It is for
	// the command line, where a human chose the directory; interfaces used by
	// agents leave it off.
	UnconfinedOutput bool
	// TracePath is a file to which every completed op appends a JSON line.
	TracePath string
}

// Project is a directory of Keel files. Every path an op receives is
// confined to it.
type Project struct {
	Root string // absolute, symlinks resolved
	opts Options

	mu    sync.Mutex // serializes ops that write
	cmu   sync.Mutex // guards cache
	cache map[string]*Unit
}

// Unit is one analyzed file. It is immutable once created.
type Unit struct {
	Path   string // relative to the root, slash separated
	Abs    string
	Source []byte
	Hash   string // first 16 hex digits of the SHA-256 of Source
	Tree   *ir.Tree
	Diags  []diag.Diagnostic // parse, structure and type diagnostics, sorted
	Typed  *check.Typed      // nil unless the file is structurally valid

	// Blocked is set when parse errors prevent printing the file. A prop
	// after a child (E0008) does not block: printing is its fix.
	Blocked bool
}

// Open returns a project rooted at dir ("" means the working directory).
func Open(dir string, opts Options) (*Project, error) {
	if dir == "" {
		dir = "."
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(real)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return nil, errors.New("the project root must be a directory")
	}
	return &Project{Root: real, opts: opts, cache: map[string]*Unit{}}, nil
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:16]
}

// resolve turns a file argument into an absolute path inside the root.
// Only .keel files are accepted.
func (p *Project) resolve(file string) (string, *Error) {
	if file == "" {
		name, err := p.defaultFile()
		if err != nil {
			return "", err
		}
		file = name
	}
	var abs string
	if filepath.IsAbs(file) {
		abs = filepath.Clean(file)
	} else {
		abs = filepath.Join(p.Root, file)
	}
	if !within(p.Root, abs) || !within(p.Root, realPath(abs)) {
		return "", errOutside(file)
	}
	if filepath.Ext(abs) != ".keel" {
		return "", errInput("%q is not a .keel file", file)
	}
	return abs, nil
}

func (p *Project) rel(abs string) string {
	r, err := filepath.Rel(p.Root, abs)
	if err != nil {
		return abs
	}
	return filepath.ToSlash(r)
}

// defaultFile finds the one *.keel file in the root that contains an App.
func (p *Project) defaultFile() (string, *Error) {
	entries, err := os.ReadDir(p.Root)
	if err != nil {
		return "", errIO(err)
	}
	var apps, all []string
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".keel" {
			continue
		}
		all = append(all, e.Name())
		data, err := os.ReadFile(filepath.Join(p.Root, e.Name()))
		if err != nil {
			continue
		}
		tree, _ := syntax.Parse(ir.NewSource(e.Name(), data))
		for _, r := range tree.Roots {
			if n := tree.Node(r); n.Kind == ir.List && n.Head == "App" {
				apps = append(apps, e.Name())
				break
			}
		}
	}
	sort.Strings(apps)
	switch {
	case len(apps) == 1:
		return apps[0], nil
	case len(apps) == 0:
		return "", errInputDetail(map[string][]string{"files": all}, "no file given and no .keel file with an App in the project root")
	}
	return "", errInputDetail(map[string][]string{"files": apps}, "no file given and the project has several files with an App")
}

// Load reads and analyzes a file. Results are cached by content hash.
func (p *Project) Load(file string) (*Unit, error) {
	abs, e := p.resolve(file)
	if e != nil {
		return nil, e
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errNoFile(p.rel(abs))
		}
		return nil, errIO(err)
	}
	h := hashOf(data)
	p.cmu.Lock()
	if u, ok := p.cache[abs]; ok && u.Hash == h {
		p.cmu.Unlock()
		return u, nil
	}
	p.cmu.Unlock()
	u := analyze(p.rel(abs), data)
	u.Abs = abs
	p.cmu.Lock()
	p.cache[abs] = u
	p.cmu.Unlock()
	return u, nil
}

// analyze runs the front end in stages: parse, then structure, then types.
// A later stage runs only if the earlier ones found no errors; after parse
// errors the structure pass still runs on the partial tree.
func analyze(name string, data []byte) *Unit {
	src := ir.NewSource(name, data)
	tree, ds := syntax.Parse(src)
	u := &Unit{Path: name, Source: data, Hash: hashOf(data), Tree: tree, Blocked: blocking(ds)}
	if diag.HasErrors(ds) {
		ds = append(ds, check.Structure(tree)...)
	} else {
		typed, more := check.Check(tree, theme.Default())
		u.Typed = typed
		ds = append(ds, more...)
	}
	diag.Sort(ds)
	if len(ds) > diag.Limit {
		ds = ds[:diag.Limit]
	}
	if ds == nil {
		ds = []diag.Diagnostic{}
	}
	u.Diags = ds
	return u
}

// blocking reports whether parse diagnostics prevent printing the tree.
func blocking(ds []diag.Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == diag.Error && d.Code != "E0008" {
			return true
		}
	}
	return false
}

// readHash returns the current hash of a file on disk, or "" if absent.
func (p *Project) readHash(abs string) string {
	data, err := os.ReadFile(abs)
	if err != nil {
		return ""
	}
	return hashOf(data)
}
