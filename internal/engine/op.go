package engine

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Op is one operation. The registry is data: the command line, the MCP
// server and the dev server's HTTP API are all generated from it, so the
// interfaces cannot drift apart.
type Op struct {
	Name    string
	Doc     string
	Mutates bool
	// Input and Output are hand-written JSON Schemas (type, properties,
	// required, enum, items, $ref into $defs).
	Input  string
	Output string
	// In is the Go type of the input; tests keep it in step with Input.
	In reflect.Type

	run func(p *Project, raw json.RawMessage) (Result, *Error)
}

var ops []Op

func init() {
	ops = []Op{
		checkOp(), schemaOp(), outlineOp(), inspectOp(), patchOp(), insertOp(),
		removeOp(), moveOp(), writeOp(), fixOp(), fmtOp(), renderOp(), buildOp(),
	}
}

// Ops returns every op in a fixed order.
func Ops() []Op { return append([]Op(nil), ops...) }

// Lookup finds an op by name.
func Lookup(name string) (Op, bool) {
	for _, o := range ops {
		if o.Name == name {
			return o, true
		}
	}
	return Op{}, false
}

func newOp[I any](name, doc string, mutates bool, in, out string, run func(*Project, *I) (Result, *Error)) Op {
	typ := reflect.TypeOf((*I)(nil)).Elem()
	return Op{Name: name, Doc: doc, Mutates: mutates, Input: in, Output: out, In: typ,
		run: func(p *Project, raw json.RawMessage) (Result, *Error) {
			var v I
			if e := decodeStrict(raw, &v, typ); e != nil {
				return nil, e
			}
			return run(p, &v)
		}}
}

// decodeStrict decodes an op input and rejects unknown fields, listing the
// legal ones.
func decodeStrict(raw json.RawMessage, v any, typ reflect.Type) *Error {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		raw = json.RawMessage("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, more := dec.Token(); more != io.EOF {
			return errInputDetail(map[string][]string{"legal": jsonFields(typ)}, "invalid input: unexpected data after the JSON object")
		}
		return nil
	}
	return errInputDetail(map[string][]string{"legal": jsonFields(typ)}, "invalid input: %v", err)
}

// jsonFields lists the JSON field names of a struct type.
func jsonFields(t reflect.Type) []string {
	var out []string
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			out = append(out, name)
		}
	}
	return out
}

// Call runs an op with a JSON input and traces it. It is the one entry
// point every interface uses.
func (p *Project) Call(name string, input json.RawMessage) (Result, *Error) {
	start := time.Now()
	var in struct {
		File string `json:"file"`
	}
	_ = json.Unmarshal(input, &in)

	op, ok := Lookup(name)
	if !ok {
		e := errUnknownOp(name)
		p.trace(name, in.File, start, nil, e)
		return nil, e
	}
	if op.Mutates {
		p.mu.Lock()
		defer p.mu.Unlock()
	}
	res, e := op.run(p, input)
	p.trace(name, in.File, start, res, e)
	return res, e
}
