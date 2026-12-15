// Package cli is the command line adapter over the engine: it turns
// arguments into an op input, calls the op through the engine and prints
// the result. It holds no language logic.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/npeters-dev/keel/internal/engine"
)

// Exit codes: 0 ok, 1 the file has errors (diagnostics were printed), 2 the
// op failed or the command line was wrong.
const (
	exitOK    = 0
	exitDiag  = 1
	exitUsage = 2
)

// command maps a command line to an op: positional arguments fill input
// fields in order; flags fill others.
type command struct {
	name  string
	op    string
	args  string   // usage of the positional arguments
	pos   []string // input field of each positional argument
	flags func(f *flags)
}

// flags registers flags that set fields of the op input.
type flags struct {
	fs *flag.FlagSet
	in map[string]any
}

func (f *flags) str(name, field, usage string) {
	f.fs.Func(name, usage, func(s string) error { f.in[field] = s; return nil })
}

// strs is a flag that may be repeated; the values become a list.
func (f *flags) strs(name, field, usage string) {
	f.fs.Func(name, usage, func(s string) error {
		list, _ := f.in[field].([]string)
		f.in[field] = append(list, s)
		return nil
	})
}

func (f *flags) num(name, field, usage string) {
	f.fs.Func(name, usage, func(s string) error {
		n, err := strconv.Atoi(s)
		if err != nil {
			return errors.New("not a number")
		}
		f.in[field] = n
		return nil
	})
}

func (f *flags) boolean(name, field, usage string) {
	f.fs.BoolFunc(name, usage, func(s string) error {
		v := true
		if s != "" {
			b, err := strconv.ParseBool(s)
			if err != nil {
				return errors.New("not a boolean")
			}
			v = b
		}
		f.in[field] = v
		return nil
	})
}

func mutating(f *flags) {
	f.boolean("dry-run", "dryRun", "check and report, write nothing")
	f.str("if-hash", "ifHash", "fail unless the file still has this hash")
}

func positioned(f *flags) {
	f.str("position", "position", "first, last, before:<path> or after:<path>")
}

var commands = []command{
	{name: "check", op: "check", args: "[file]", pos: []string{"file"}},
	{name: "outline", op: "outline", args: "[file]", pos: []string{"file"}, flags: func(f *flags) {
		f.str("path", "path", "start at this node")
		f.num("depth", "depth", "levels to show (default 3)")
		f.num("limit", "limit", "maximum entries (default 200)")
	}},
	{name: "inspect", op: "inspect", args: "[file] <path>", pos: []string{"file", "path"}},
	{name: "patch", op: "patch", args: "[file] <path> <form|->", pos: []string{"file", "path", "form"}, flags: mutating},
	{name: "insert", op: "insert", args: "[file] <parent> <form|->", pos: []string{"file", "parent", "form"}, flags: func(f *flags) {
		mutating(f)
		positioned(f)
	}},
	{name: "remove", op: "remove", args: "[file] <path>", pos: []string{"file", "path"}, flags: mutating},
	{name: "move", op: "move", args: "[file] <path> <to>", pos: []string{"file", "path", "to"}, flags: func(f *flags) {
		mutating(f)
		positioned(f)
	}},
	{name: "write", op: "write", args: "<file>   (source text on stdin)", pos: []string{"file"}, flags: func(f *flags) {
		mutating(f)
		f.boolean("overwrite", "overwrite", "replace an existing file without --if-hash")
	}},
	{name: "fix", op: "fix", args: "[file]", pos: []string{"file"}, flags: func(f *flags) {
		mutating(f)
		f.strs("code", "codes", "fix only diagnostics with this code (repeatable)")
		f.str("path", "path", "fix only diagnostics at this node and below")
	}},
	{name: "fmt", op: "fmt", args: "[-w | --check] [file|-]", pos: []string{"file"}},
	{name: "render", op: "render", args: "[file]", pos: []string{"file"}, flags: func(f *flags) {
		f.str("path", "path", "render this node only")
	}},
	{name: "build", op: "build", args: "[file]", pos: []string{"file"}, flags: func(f *flags) {
		f.str("o", "outDir", "output directory (default dist)")
	}},
	{name: "schema", op: "schema", args: "", flags: func(f *flags) {
		f.str("kind", "kind", "print only this kind (or \"file\")")
		f.boolean("diagnostics", "diagnostics", "print the diagnostic code catalogue")
	}},
}

func usage() string {
	var b strings.Builder
	b.WriteString("usage: keel <command> [flags] [args]\n\ncommands:\n")
	for _, c := range commands {
		op, _ := engine.Lookup(c.op)
		line := "  " + c.name
		if c.args != "" {
			line += " " + c.args
		}
		b.WriteString(fmt.Sprintf("%-46s %s\n", line, firstSentence(op.Doc)))
	}
	b.WriteString(fmt.Sprintf("%-46s %s\n", "  call <op> [json|-]", "Run any op with its JSON input (see the op schemas)."))
	b.WriteString(`
flags of every command:
  --root DIR       the project root; every file path is inside it (default .)
  --format F       text (the default) or json; call defaults to json
  --trace FILE     append one JSON line per op (also KEEL_TRACE)

A file may be left out when the project has exactly one .keel file with an
App. A form, or "-", is Keel source; "-" reads it from stdin.
Run "keel help <command>" for the flags of one command.
Exit codes: 0 ok, 1 the file has errors (diagnostics printed), 2 the op
failed or bad usage.
`)
	return b.String()
}

func firstSentence(s string) string {
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}

// Run executes one command line and returns the exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage())
		return exitUsage
	}
	name, rest := args[0], args[1:]
	switch name {
	case "help", "-h", "--help":
		if len(rest) == 1 {
			for _, c := range commands {
				if c.name == rest[0] {
					fmt.Fprint(stdout, commandHelp(c))
					return exitOK
				}
			}
		}
		fmt.Fprint(stdout, usage())
		return exitOK
	case "call":
		return runCall(rest, stdin, stdout, stderr)
	}
	for _, c := range commands {
		if c.name == name {
			return runCommand(c, rest, stdin, stdout, stderr)
		}
	}
	fmt.Fprintf(stderr, "keel: unknown command %q\n\n%s", name, usage())
	return exitUsage
}

// session is what the shared flags and the environment decide.
type session struct {
	root, format, trace string
	jsonByDefault       bool // call takes JSON in, so it gives JSON out
	fmtCheck            bool // fmt --check
	stdin               io.Reader
	stdout, stderr      io.Writer
}

func newFlagSet(name string, s *session, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&s.root, "root", ".", "the project root")
	fs.StringVar(&s.format, "format", "", "text or json")
	fs.StringVar(&s.trace, "trace", os.Getenv("KEEL_TRACE"), "trace file")
	return fs
}

// parse accepts flags before, between and after the positional arguments.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return pos, nil
		}
		pos = append(pos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}

func (s *session) project() (*engine.Project, int) {
	switch s.format {
	case "":
		s.format = "text"
		if s.jsonByDefault {
			s.format = "json"
		}
	case "json", "text":
	default:
		fmt.Fprintf(s.stderr, "keel: --format must be text or json, not %q\n", s.format)
		return nil, exitUsage
	}
	p, err := engine.Open(s.root, engine.Options{UnconfinedOutput: true, TracePath: s.trace})
	if err != nil {
		fmt.Fprintf(s.stderr, "keel: %v\n", err)
		return nil, exitUsage
	}
	return p, exitOK
}

// commandFlags builds the flag set of a command and the input its flags fill.
func commandFlags(c command, s *session, stderr io.Writer) (fs *flag.FlagSet, in map[string]any, write *bool) {
	fs = newFlagSet(c.name, s, stderr)
	fs.Usage = func() {} // errors print a usage line, --help prints commandHelp
	in = map[string]any{}
	write = new(bool)
	if c.flags != nil {
		c.flags(&flags{fs: fs, in: in})
	}
	if c.name == "fmt" {
		fs.BoolVar(write, "w", false, "rewrite the file in place")
		fs.BoolVar(&s.fmtCheck, "check", false, "exit 1 if the file is not canonical; print nothing else")
	}
	return fs, in, write
}

// commandHelp describes one command: its arguments, what its op does and
// every flag, written the way the docs write them.
func commandHelp(c command) string {
	s := &session{}
	fs, _, _ := commandFlags(c, s, io.Discard)
	op, _ := engine.Lookup(c.op)
	var b strings.Builder
	fmt.Fprintf(&b, "usage: keel %s [flags] %s\n\n%s\n\nflags:\n", c.name, c.args, op.Doc)
	fs.VisitAll(func(f *flag.Flag) {
		name := "--" + f.Name
		if f.Name == "w" || f.Name == "o" {
			name = "-" + f.Name
		}
		fmt.Fprintf(&b, "  %-14s %s\n", name, f.Usage)
	})
	return b.String()
}

// fileOptional says whether a command may leave out its file argument; the
// engine then picks the project's one .keel file with an App.
func fileOptional(c command) bool { return len(c.pos) > 0 && c.pos[0] == "file" && c.op != "write" }

func runCommand(c command, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	s := &session{stdin: stdin, stdout: stdout, stderr: stderr}
	fs, in, writeFlag := commandFlags(c, s, stderr)
	pos, err := parse(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, commandHelp(c))
			return exitOK
		}
		fmt.Fprintf(stderr, "usage: keel %s [flags] %s   (keel help %s)\n", c.name, c.args, c.name)
		return exitUsage
	}
	fields := c.pos
	if len(pos) == len(c.pos)-1 && fileOptional(c) {
		fields = c.pos[1:]
	}
	if len(pos) != len(fields) {
		fmt.Fprintf(stderr, "usage: keel %s [flags] %s   (keel help %s)\n", c.name, c.args, c.name)
		return exitUsage
	}
	for i, field := range fields {
		in[field] = pos[i]
	}
	write := *writeFlag
	p, code := s.project()
	if p == nil {
		return code
	}
	// "-" means stdin for a form and for the file of fmt; write always reads
	// its source from stdin.
	fromStdin := func(field string) bool {
		b, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "keel: reading stdin: %v\n", err)
			return false
		}
		in[field] = string(b)
		return true
	}
	if in["form"] == "-" && !fromStdin("form") {
		return exitUsage
	}
	if c.op == "write" && !fromStdin("source") {
		return exitUsage
	}
	if c.op == "fmt" && in["file"] == "-" {
		if write {
			fmt.Fprintln(stderr, "keel: -w needs a file, not stdin")
			return exitUsage
		}
		delete(in, "file")
		if !fromStdin("source") {
			return exitUsage
		}
	}
	if c.op == "fmt" && write {
		if s.fmtCheck {
			fmt.Fprintln(stderr, "keel: --check and -w cannot be combined")
			return exitUsage
		}
		return s.formatInPlace(p, in)
	}
	if c.op == "fmt" && s.fmtCheck {
		return s.formatCheck(p, in)
	}
	return s.call(p, c.op, in)
}

// formatCheck is fmt that only reports whether the file is canonical.
func (s *session) formatCheck(p *engine.Project, in map[string]any) int {
	res, e := callOp(p, "fmt", in)
	if e != nil {
		return s.fail(e)
	}
	f := res.(*engine.FmtResult)
	changed := f.OK && f.Changed
	f.Source = ""
	if changed {
		f.OK = false
		if s.format == "text" {
			fmt.Fprintln(s.stdout, "not canonical: keel fmt -w rewrites it")
			return exitDiag
		}
	}
	if s.format == "text" && f.OK {
		return exitOK
	}
	return s.print(f)
}

// formatInPlace is fmt followed by write: the op layer never writes in fmt.
func (s *session) formatInPlace(p *engine.Project, in map[string]any) int {
	res, e := callOp(p, "fmt", in)
	if e != nil {
		return s.fail(e)
	}
	f := res.(*engine.FmtResult)
	if !f.OK || !f.Changed {
		if !f.OK {
			return s.print(res)
		}
		return exitOK
	}
	// write has no default file: use the one fmt resolved
	res, e = callOp(p, "write", map[string]any{"file": f.File, "source": f.Source, "ifHash": f.SourceHash})
	if e != nil {
		return s.fail(e)
	}
	if res.Passed() {
		return exitOK
	}
	return s.print(res)
}

func callOp(p *engine.Project, op string, in map[string]any) (engine.Result, *engine.Error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, &engine.Error{Code: engine.CodeInput, Message: err.Error()}
	}
	return p.Call(op, raw)
}

func (s *session) call(p *engine.Project, op string, in map[string]any) int {
	res, e := callOp(p, op, in)
	if e != nil {
		return s.fail(e)
	}
	return s.print(res)
}

func (s *session) print(res engine.Result) int {
	if s.format == "json" {
		b, err := json.Marshal(res)
		if err != nil {
			fmt.Fprintf(s.stderr, "keel: %v\n", err)
			return exitUsage
		}
		fmt.Fprintf(s.stdout, "%s\n", b)
	} else {
		fmt.Fprint(s.stdout, res.Text())
	}
	if res.Passed() {
		return exitOK
	}
	return exitDiag
}

func (s *session) fail(e *engine.Error) int {
	if s.format == "json" {
		b, _ := json.Marshal(map[string]any{"error": e})
		fmt.Fprintf(s.stdout, "%s\n", b)
		return exitUsage
	}
	fmt.Fprint(s.stderr, e.Text())
	if e.Code == engine.CodeOutside {
		fmt.Fprintf(s.stderr, "  hint: files must be inside the project root; choose it with --root (now %q)\n", s.root)
	}
	return exitUsage
}

// runCall runs any op with its JSON input.
func runCall(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	s := &session{stdin: stdin, stdout: stdout, stderr: stderr}
	s.jsonByDefault = true
	fs := newFlagSet("call", s, stderr)
	pos, err := parse(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitOK
		}
		return exitUsage
	}
	if len(pos) < 1 || len(pos) > 2 {
		var names []string
		for _, o := range engine.Ops() {
			names = append(names, o.Name)
		}
		sort.Strings(names)
		fmt.Fprintf(stderr, "usage: keel call <op> [json|-]   ops: %s\n", strings.Join(names, " "))
		return exitUsage
	}
	input := "{}"
	if len(pos) == 2 {
		input = pos[1]
	}
	if input == "-" {
		b, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintf(stderr, "keel: reading stdin: %v\n", err)
			return exitUsage
		}
		input = string(b)
	}
	p, code := s.project()
	if p == nil {
		return code
	}
	res, e := p.Call(pos[0], json.RawMessage(input))
	if e != nil {
		return s.fail(e)
	}
	return s.print(res)
}
