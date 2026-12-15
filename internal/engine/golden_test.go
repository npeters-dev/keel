package engine_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/npeters-dev/keel/internal/testutil"
)

// A transcript of every op on the Counter. Mutations chain, so each step
// sees the file the one before left. The JSON and the compact text of every
// response are golden files: they are the contract agents read.
func TestTranscript(t *testing.T) {
	p, _ := project(t, map[string]string{"counter.keel": example(t, "counter"), "broken.keel": `(App (VStack (Buton :labl "x")))`})
	// Note step "move": the Text is Text[1] once the Heading is inserted before
	// it: the index of a UI child counts all UI siblings, so indexed paths
	// shift on insert. Anchor nodes that are edited repeatedly with :id.
	steps := []struct {
		op string
		in map[string]any
	}{
		{"check", map[string]any{}},
		{"check", map[string]any{"file": "broken.keel"}},
		{"outline", map[string]any{}},
		{"outline", map[string]any{"path": "App/VStack[0]", "depth": 1}},
		{"outline", map[string]any{"depth": 9, "limit": 4}},
		{"inspect", map[string]any{"path": "App/VStack[0]/Button[1]"}},
		{"inspect", map[string]any{"path": "state:count"}},
		{"inspect", map[string]any{"path": "App/Missing[0]"}},
		{"schema", map[string]any{"kind": "Checkbox"}},
		{"fmt", map[string]any{"source": `(App   (Text :text "x"))`}},
		{"fmt", map[string]any{"source": `(App (Text`}},
		{"render", map[string]any{"path": "App/VStack[0]/Button[1]"}},
		{"build", map[string]any{"outDir": "out"}},
		{"patch", map[string]any{"path": "App/VStack[0]/Button[1]/:label", "form": `"Add one"`, "dryRun": true}},
		{"patch", map[string]any{"path": "App/VStack[0]/Button[1]/:label", "form": `"Add one"`}},
		{"patch", map[string]any{"path": "App/VStack[0]/Button[1]/:label", "form": `7`}},
		{"patch", map[string]any{"path": "App/VStack[0]/Button[1]/:label", "form": `"x"`, "ifHash": "0123456789abcdef"}},
		{"insert", map[string]any{"parent": "App/VStack[0]", "position": "first", "form": `(Heading :level 2 :text "Counter" :id "title")`}},
		{"move", map[string]any{"path": "#title", "to": "App/VStack[0]", "position": "after:App/VStack[0]/Text[1]"}},
		{"remove", map[string]any{"path": "#title"}},
		{"remove", map[string]any{"path": "state:count"}},
		{"fix", map[string]any{"file": "counter.keel"}},
		{"fix", map[string]any{"file": "broken.keel"}},
		{"fix", map[string]any{"file": "broken.keel", "codes": []string{"E0102"}, "dryRun": true}},
		{"write", map[string]any{"file": "extra.keel", "source": `(App (Text :text "extra"))`}},
		{"write", map[string]any{"file": "extra.keel", "source": `(App (Text :text "again"))`}},
		{"nope", map[string]any{}},
	}
	var js, txt bytes.Buffer
	for i, s := range steps {
		if _, has := s.in["file"]; !has && s.op != "schema" && s.op != "fmt" && s.op != "nope" {
			s.in["file"] = "counter.keel" // broken.keel has an App too, so there is no default file
		}
		in, _ := json.Marshal(s.in)
		fmt.Fprintf(&js, "### %02d %s %s\n", i, s.op, in)
		fmt.Fprintf(&txt, "### %02d %s %s\n", i, s.op, in)
		res, err := p.Call(s.op, in)
		if err != nil {
			b, _ := json.MarshalIndent(map[string]any{"error": err}, "", "  ")
			js.Write(append(b, '\n'))
			txt.WriteString(err.Text())
			continue
		}
		b, _ := json.MarshalIndent(res, "", "  ")
		js.Write(append(b, '\n'))
		txt.WriteString(res.Text())
	}
	testutil.Golden(t, "../../testdata/engine/transcript.json", js.Bytes())
	testutil.Golden(t, "../../testdata/engine/transcript.txt", txt.Bytes())
}
