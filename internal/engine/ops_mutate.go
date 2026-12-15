package engine

import (
	"os"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
)

// ---- patch

type PatchInput struct {
	File   string `json:"file,omitempty"`
	Path   string `json:"path"`
	Form   string `json:"form"`
	DryRun bool   `json:"dryRun,omitempty"`
	IfHash string `json:"ifHash,omitempty"`
}

func patchOp() Op {
	return newOp("patch", "Replace the node at path with a new form (one node). If path names a prop that is not set (Button[1]/:disabled), the prop is added. The whole file is reprinted canonically and checked; nothing is written if the result has errors.",
		true, patchInputSchema, mutationOutputSchema,
		func(p *Project, in *PatchInput) (Result, *Error) {
			if in.Path == "" {
				return nil, errInput("path is required")
			}
			return p.mutateTree(in.File, in.IfHash, in.DryRun, &in.Form, func(t, f *ir.Tree) (ir.NodeID, ir.NodeID, *Error) {
				root := f.Roots[0]
				id, err := path.Resolve(t, in.Path)
				if err == nil {
					n := graft(t, f, root, 0)
					replace(t, id, n)
					return n, 0, nil
				}
				if i := strings.LastIndexByte(in.Path, '/'); i > 0 && len(in.Path) > i+2 && in.Path[i+1] == ':' {
					if pid, perr := path.Resolve(t, in.Path[:i]); perr == nil && t.Node(pid).Kind == ir.List {
						n := graft(t, f, root, pid)
						pn := t.Node(pid)
						pn.Props = append(pn.Props, ir.Prop{Key: in.Path[i+2:], Value: n})
						return n, 0, nil
					}
				}
				return 0, 0, errNoNode(in.Path, err)
			})
		})
}

// ---- insert

type InsertInput struct {
	File     string `json:"file,omitempty"`
	Parent   string `json:"parent"`
	Position string `json:"position,omitempty"`
	Form     string `json:"form"`
	DryRun   bool   `json:"dryRun,omitempty"`
	IfHash   string `json:"ifHash,omitempty"`
}

func insertOp() Op {
	return newOp("insert", "Insert a new child form below the parent node. position is first, last (default), before:<path> or after:<path>. The parent \"\" means the file level.",
		true, insertInputSchema, mutationOutputSchema,
		func(p *Project, in *InsertInput) (Result, *Error) {
			return p.mutateTree(in.File, in.IfHash, in.DryRun, &in.Form, func(t, f *ir.Tree) (ir.NodeID, ir.NodeID, *Error) {
				parent, e := parentOf(t, in.Parent)
				if e != nil {
					return 0, 0, e
				}
				at, e := position(t, parent, in.Position, 0)
				if e != nil {
					return 0, 0, e
				}
				n := graft(t, f, f.Roots[0], parent)
				attach(t, parent, n, at)
				return n, 0, nil
			})
		})
}

// ---- remove

type RemoveInput struct {
	File   string `json:"file,omitempty"`
	Path   string `json:"path"`
	DryRun bool   `json:"dryRun,omitempty"`
	IfHash string `json:"ifHash,omitempty"`
}

func removeOp() Op {
	return newOp("remove", "Remove the node at path: a child, a root or a prop (Button[1]/:disabled).",
		true, removeInputSchema, mutationOutputSchema,
		func(p *Project, in *RemoveInput) (Result, *Error) {
			if in.Path == "" {
				return nil, errInput("path is required")
			}
			return p.mutateTree(in.File, in.IfHash, in.DryRun, nil, func(t, _ *ir.Tree) (ir.NodeID, ir.NodeID, *Error) {
				id, err := path.Resolve(t, in.Path)
				if err != nil {
					return 0, 0, errNoNode(in.Path, err)
				}
				parent := t.Node(id).Parent
				detach(t, id)
				return 0, parent, nil
			})
		})
}

// ---- move

type MoveInput struct {
	File     string `json:"file,omitempty"`
	Path     string `json:"path"`
	To       string `json:"to"`
	Position string `json:"position,omitempty"`
	DryRun   bool   `json:"dryRun,omitempty"`
	IfHash   string `json:"ifHash,omitempty"`
}

func moveOp() Op {
	return newOp("move", "Move the child at path below another parent (to; \"\" is the file level) at position (first, last, before:<path>, after:<path>). Props cannot be moved.",
		true, moveInputSchema, mutationOutputSchema,
		func(p *Project, in *MoveInput) (Result, *Error) {
			if in.Path == "" {
				return nil, errInput("path is required")
			}
			return p.mutateTree(in.File, in.IfHash, in.DryRun, nil, func(t, _ *ir.Tree) (ir.NodeID, ir.NodeID, *Error) {
				id, err := path.Resolve(t, in.Path)
				if err != nil {
					return 0, 0, errNoNode(in.Path, err)
				}
				if isProp(t, id) {
					return 0, 0, errInput("%q is a prop; use patch to change it and remove to delete it", in.Path)
				}
				to, e := parentOf(t, in.To)
				if e != nil {
					return 0, 0, e
				}
				if below(t, id, to) {
					return 0, 0, errInput("cannot move %q into itself", in.Path)
				}
				at, e := position(t, to, in.Position, id)
				if e != nil {
					return 0, 0, e
				}
				detach(t, id)
				attach(t, to, id, at)
				return id, 0, nil
			})
		})
}

// ---- write

type WriteInput struct {
	File      string `json:"file"`
	Source    string `json:"source"`
	DryRun    bool   `json:"dryRun,omitempty"`
	IfHash    string `json:"ifHash,omitempty"`
	Overwrite bool   `json:"overwrite,omitempty"`
}

func writeOp() Op {
	return newOp("write", "Write a whole file from source text. The text is parsed, printed canonically and checked, and nothing is written if the result has errors. Replacing an existing file needs ifHash (the hash you last read) or overwrite.",
		true, writeInputSchema, mutationOutputSchema,
		func(p *Project, in *WriteInput) (Result, *Error) {
			if in.File == "" {
				return nil, errInput("file is required")
			}
			abs, e := p.resolve(in.File)
			if e != nil {
				return nil, e
			}
			rel := p.rel(abs)
			var oldHash string
			if data, err := os.ReadFile(abs); err == nil {
				oldHash = hashOf(data)
			} else if !os.IsNotExist(err) {
				return nil, errIO(err)
			}
			switch {
			case in.IfHash != "" && in.IfHash != oldHash:
				return nil, errStale(oldHash)
			case oldHash != "" && in.IfHash == "" && !in.Overwrite:
				return nil, errInputDetail(map[string]string{"currentHash": oldHash},
					"%q exists: pass ifHash (the hash you last read) or overwrite", rel)
			}
			tree, ds := parseText(rel, []byte(in.Source))
			if tree == nil {
				return rejected(rel, oldHash, ds, "input"), nil
			}
			return p.finish(abs, rel, oldHash, canonical(tree), in.DryRun, "")
		})
}
