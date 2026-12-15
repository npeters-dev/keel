// Package engine is the one place that touches the file system and shapes
// responses for agents. It sits between the pure compiler packages and every
// interface (CLI, MCP, dev server): each interface is a thin adapter over
// the operations registered here.
package engine

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
)

// Error is a failure of an operation itself, as opposed to a diagnostic
// about the program. Codes are stable.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Detail  any    `json:"detail,omitempty"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Text is the compact form: the message and the detail as one JSON line.
func (e *Error) Text() string {
	s := e.Error() + "\n"
	if e.Detail != nil {
		if b, err := json.Marshal(e.Detail); err == nil {
			s += "  detail: " + string(b) + "\n"
		}
	}
	return s
}

// Op error codes.
const (
	CodeStale       = "K0001" // ifHash does not match the file on disk
	CodeOutside     = "K0002" // path outside the project root
	CodeNoFile      = "K0003" // file not found
	CodeInput       = "K0004" // invalid input
	CodeNoNode      = "K0005" // no node at the given path
	CodeUnknownOp   = "K0006" // unknown op
	CodeUnsupported = "K0007" // code generation cannot compile the program
	CodeIO          = "K0008" // reading or writing failed
)

func errStale(current string) *Error {
	return &Error{CodeStale, "the file changed since you read it: ifHash does not match",
		map[string]string{"currentHash": current}}
}

func errOutside(p string) *Error {
	return &Error{CodeOutside, fmt.Sprintf("%q is outside the project root", p), nil}
}

func errNoFile(p string) *Error {
	return &Error{CodeNoFile, fmt.Sprintf("file %q not found", p), nil}
}

func errInput(format string, args ...any) *Error {
	return &Error{CodeInput, fmt.Sprintf(format, args...), nil}
}

func errInputDetail(detail any, format string, args ...any) *Error {
	return &Error{CodeInput, fmt.Sprintf(format, args...), detail}
}

func errUnknownOp(name string) *Error {
	names := make([]string, 0, len(ops))
	for _, o := range ops {
		names = append(names, o.Name)
	}
	return &Error{CodeUnknownOp, fmt.Sprintf("unknown op %q", name), map[string][]string{"ops": names}}
}

func errUnsupported(items []string) *Error {
	return &Error{CodeUnsupported, "code generation cannot compile this program yet: " + strings.Join(items, "; "),
		map[string][]string{"items": items}}
}

func errIO(err error) *Error {
	return &Error{CodeIO, err.Error(), nil}
}

// errNoAnchor explains a before:/after: path that resolves to nothing. The
// path is absolute, like every path, and it must name a child of the parent
// (found by a mini eval agent that wrote after:HStack[1]); the detail lists
// the parent's children.
func errNoAnchor(t *ir.Tree, parent ir.NodeID, which, anchor string) *Error {
	kids := []string{}
	for _, c := range *siblings(t, parent) {
		if len(kids) == 20 {
			break
		}
		kids = append(kids, path.Of(t, c))
	}
	return &Error{Code: CodeNoNode,
		Message: fmt.Sprintf("no node at %q: the path after %q is absolute (for example %s:App/VStack[0]/HStack[2]) and must name a child of the parent; the children are listed", anchor, which+":", which),
		Detail:  map[string]any{"candidates": kids}}
}

// errNoNode explains a path that resolves to nothing: the longest prefix
// that resolved and the addresses available there.
func errNoNode(p string, err error) *Error {
	e := &Error{Code: CodeNoNode, Message: fmt.Sprintf("no node at %q", p)}
	if nf, ok := err.(*path.NotFoundError); ok {
		e.Detail = map[string]any{"resolved": nf.Resolved, "candidates": nf.Candidates}
	}
	return e
}
