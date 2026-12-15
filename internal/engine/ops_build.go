package engine

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/gen"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/theme"
	"html"
)

// generate compiles a unit to a page. A unit with errors yields no output
// and no op error: the caller returns its diagnostics.
func generate(u *Unit) (*gen.Output, *Error) {
	if diag.HasErrors(u.Diags) || u.Typed == nil {
		return nil, nil
	}
	out, err := gen.Generate(u.Typed, theme.Default())
	if err != nil {
		var un *gen.UnsupportedError
		if errors.As(err, &un) {
			return nil, errUnsupported(un.Items)
		}
		return nil, errIO(err)
	}
	return out, nil
}

// ---- build

const defaultOutDir = "dist"

type BuildInput struct {
	File   string `json:"file,omitempty"`
	OutDir string `json:"outDir,omitempty"`
}

type BuiltFile struct {
	Path  string `json:"path"`
	Bytes int    `json:"bytes"`
}

type BuildResult struct {
	Envelope
	Files []BuiltFile `json:"files"`
}

func (r *BuildResult) Text() string {
	if len(r.Files) == 0 {
		return diagnosticsText(r.Diagnostics)
	}
	var b strings.Builder
	for _, f := range r.Files {
		b.WriteString("wrote " + f.Path + " (" + itoa(f.Bytes) + " bytes)\n")
	}
	return b.String()
}

func buildOp() Op {
	return newOp("build", "Compile a file to index.html, app.css and app.js in outDir (default dist). Nothing is written if the file has errors. The source file is never changed.",
		false, buildInputSchema, buildOutputSchema,
		func(p *Project, in *BuildInput) (Result, *Error) {
			u, err := p.load(in.File)
			if err != nil {
				return nil, err
			}
			res := &BuildResult{Envelope: envelopeFor(u), Files: []BuiltFile{}}
			out, err := generate(u)
			if err != nil || out == nil {
				return resultOrErr(res, err)
			}
			dir, err := p.outDir(in.OutDir)
			if err != nil {
				return nil, err
			}
			for _, f := range []struct {
				name string
				data []byte
			}{{"index.html", out.HTML}, {"app.css", out.CSS}, {"app.js", out.JS}} {
				target := filepath.Join(dir, f.name)
				if werr := writeFileAtomic(target, f.data); werr != nil {
					return nil, errIO(werr)
				}
				res.Files = append(res.Files, BuiltFile{Path: p.display(target), Bytes: len(f.data)})
			}
			return res, nil
		})
}

func resultOrErr(r Result, e *Error) (Result, *Error) {
	if e != nil {
		return nil, e
	}
	return r, nil
}

// outDir resolves the output directory. It is confined to the root unless
// the project was opened with UnconfinedOutput.
func (p *Project) outDir(dir string) (string, *Error) {
	if dir == "" {
		dir = defaultOutDir
	}
	abs := dir
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(p.Root, dir)
	}
	abs = filepath.Clean(abs)
	if !p.opts.UnconfinedOutput && (!within(p.Root, abs) || !within(p.Root, realPath(abs))) {
		return "", errOutside(dir)
	}
	return abs, nil
}

// display shows a path relative to the root when it is inside it.
func (p *Project) display(abs string) string {
	if within(p.Root, abs) {
		return p.rel(abs)
	}
	return abs
}

// ---- render

type RenderInput struct {
	File string `json:"file,omitempty"`
	Path string `json:"path,omitempty"`
}

type RenderResult struct {
	Envelope
	Path string `json:"path,omitempty"`
	HTML string `json:"html,omitempty"`
}

func (r *RenderResult) Text() string {
	if r.HTML == "" {
		return diagnosticsText(r.Diagnostics)
	}
	return r.HTML + "\n"
}

func renderOp() Op {
	return newOp("render", "The static HTML the compiler produces for a node (default: the whole page), as written to index.html. Rows of a For and branches of an If are templates; their elements carry the data-k path of their node. Nothing is evaluated.",
		false, renderInputSchema, renderOutputSchema,
		func(p *Project, in *RenderInput) (Result, *Error) {
			u, err := p.load(in.File)
			if err != nil {
				return nil, err
			}
			res := &RenderResult{Envelope: envelopeFor(u)}
			out, err := generate(u)
			if err != nil || out == nil {
				return resultOrErr(res, err)
			}
			page := string(out.HTML)
			if in.Path == "" {
				res.HTML = page
				return res, nil
			}
			id, rerr := path.Resolve(u.Tree, in.Path)
			if rerr != nil {
				return nil, errNoNode(in.Path, rerr)
			}
			res.Path = path.Of(u.Tree, id)
			frag, ok := elementOf(page, res.Path)
			if !ok {
				return nil, errInputDetail(map[string][]string{"below": elementsBelow(page, res.Path, 10)},
					"the node at %q has no element of its own (If and For are anchors, props and atoms are parts of an element)", res.Path)
			}
			res.HTML = frag
			return res, nil
		})
}

var voidTags = map[string]bool{"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true,
	"img": true, "input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true}

// elementOf extracts the element whose data-k is p from generated HTML.
func elementOf(page, p string) (string, bool) {
	marker := ` data-k="` + html.EscapeString(p) + `"`
	at := strings.Index(page, marker)
	if at < 0 {
		return "", false
	}
	start := strings.LastIndexByte(page[:at], '<')
	if start < 0 {
		return "", false
	}
	end := elementEnd(page, start)
	if end < 0 {
		return "", false
	}
	return page[start:end], true
}

// elementEnd returns the index after the element that starts at start.
func elementEnd(s string, start int) int {
	name := tagName(s[start+1:])
	i := start
	depth := 0
	for i < len(s) {
		lt := strings.IndexByte(s[i:], '<')
		if lt < 0 {
			return -1
		}
		i += lt
		if strings.HasPrefix(s[i:], "<!--") {
			e := strings.Index(s[i:], "-->")
			if e < 0 {
				return -1
			}
			i += e + 3
			continue
		}
		gt := strings.IndexByte(s[i:], '>')
		if gt < 0 {
			return -1
		}
		tag := s[i : i+gt+1]
		i += gt + 1
		if strings.HasPrefix(tag, "</") {
			if tagName(tag[2:]) == name {
				depth--
				if depth == 0 {
					return i
				}
			}
			continue
		}
		tn := tagName(tag[1:])
		if tn != name {
			continue
		}
		if voidTags[tn] || strings.HasSuffix(tag, "/>") {
			if depth == 0 {
				return i
			}
			continue
		}
		depth++
	}
	return -1
}

func tagName(s string) string {
	end := strings.IndexAny(s, " \t\n/>")
	if end < 0 {
		return s
	}
	return strings.ToLower(s[:end])
}

// elementsBelow lists data-k paths strictly below p, nearest first.
func elementsBelow(page, p string, limit int) []string {
	seen := map[string]bool{}
	var out []string
	rest := page
	for {
		i := strings.Index(rest, ` data-k="`)
		if i < 0 {
			break
		}
		rest = rest[i+len(` data-k="`):]
		j := strings.IndexByte(rest, '"')
		if j < 0 {
			break
		}
		k := html.UnescapeString(rest[:j])
		if strings.HasPrefix(k, p+"/") && !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return strings.Count(out[a], "/") < strings.Count(out[b], "/") })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
