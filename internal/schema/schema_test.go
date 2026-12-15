package schema_test

import (
	"strings"
	"testing"

	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/testutil"
)

func TestValidate(t *testing.T) {
	for _, err := range schema.Validate() {
		t.Error(err)
	}
}

func TestTier0KindsArePresent(t *testing.T) {
	want := strings.Fields(`
		App VStack HStack Text Heading Button IconButton Input Checkbox If For
		then else case param
		type state derived action theme token keel
		List Record Enum
		list record sym field + - * div mod = != < <= > >= and or not fmt trim
		count next-id where if match set push remove toggle do when`)
	for _, h := range want {
		if _, ok := schema.Lookup(h); !ok {
			t.Errorf("missing kind %q", h)
		}
	}
	if got := len(schema.All()); got != len(want) {
		t.Errorf("table has %d kinds, catalogue lists %d", got, len(want))
	}
	if _, ok := schema.Lookup("file"); ok {
		t.Error("the file pseudo-kind must not be reachable by head")
	}
}

func TestEveryKindHasExampleAndDoc(t *testing.T) {
	for _, k := range append(schema.All(), schema.File()) {
		if k.Doc == "" || k.Example == "" {
			t.Errorf("%s: missing doc or example", k.Head)
		}
	}
}

func TestAllPropsOrder(t *testing.T) {
	k, _ := schema.Lookup("Button")
	got := strings.Join(k.PropKeys(), " ")
	want := "id label disabled on-click padding margin w h grow bg radius elevation note"
	if got != want {
		t.Errorf("Button props = %s\nwant %s", got, want)
	}
	v, _ := schema.Lookup("VStack")
	got = strings.Join(v.PropKeys(), " ")
	want = "id padding margin w h grow bg radius elevation gap align justify note"
	if got != want {
		t.Errorf("VStack props = %s\nwant %s", got, want)
	}
	if schema.CanonicalPropOrder("nope") != nil {
		t.Error("unknown heads have no canonical order")
	}
}

func TestPropLookup(t *testing.T) {
	k, _ := schema.Lookup("Text")
	if p, ok := k.Prop("text"); !ok || !p.Required {
		t.Errorf("text prop = %+v", p)
	}
	if p, ok := k.Prop("tone"); !ok || p.CSS != "color" {
		t.Errorf("tone prop from the type group = %+v", p)
	}
	if _, ok := k.Prop("gap"); ok {
		t.Error("Text must not accept the flow group")
	}
	if _, ok := k.Prop("id"); !ok {
		t.Error("every kind accepts :id")
	}
}

func TestAccept(t *testing.T) {
	forKind, _ := schema.Lookup("For")
	body := forKind.Children[0].Accept
	ui := func(h string) *schema.KindDef { k, _ := schema.Lookup(h); return k }
	if !body.AcceptsKind(ui("VStack")) || !body.AcceptsKind(ui("Text")) {
		t.Error("For body should accept element-producing UI kinds")
	}
	if body.AcceptsKind(ui("If")) || body.AcceptsKind(ui("For")) {
		t.Error("For body must not accept If or For")
	}
	if body.AcceptsKind(ui("App")) {
		t.Error("App is never nested")
	}
	if body.AcceptsKind(ui("state")) {
		t.Error("For body must not accept declarations")
	}
	file := schema.File()
	if !file.Children[2].Accept.AcceptsKind(ui("App")) || file.Children[2].Accept.AcceptsKind(ui("VStack")) {
		t.Error("file app slot accepts only App")
	}
	shape := schema.Value{T: schema.TStr}.Shape()
	if !shape.AcceptsAtom(schema.AtomStr) {
		t.Error("value shape accepts Str atoms")
	}
}

func TestExportGolden(t *testing.T) {
	b, err := schema.Export()
	if err != nil {
		t.Fatal(err)
	}
	testutil.Golden(t, "../../testdata/schema/export.golden.json", b)
}

func TestExportKind(t *testing.T) {
	b, err := schema.ExportKind("Button")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"head": "Button"`, `"interactive": true`, `"a11y": true`, `"propOrder"`} {
		if !strings.Contains(string(b), s) {
			t.Errorf("export lacks %s", s)
		}
	}
	if _, err := schema.ExportKind("file"); err != nil {
		t.Errorf("file export: %v", err)
	}
	if _, err := schema.ExportKind("nope"); err == nil {
		t.Error("expected an error for an unknown kind")
	}
}

func TestExportIsDeterministic(t *testing.T) {
	a, _ := schema.Export()
	b, _ := schema.Export()
	if string(a) != string(b) {
		t.Error("two exports differ")
	}
}

func TestTokenKey(t *testing.T) {
	i, s := schema.IntKey(4), schema.SymKey("primary")
	if i.String() != "4" || i.Source() != "4" || i.Form() != schema.KeysInt {
		t.Errorf("int key: %q %q %v", i.String(), i.Source(), i.Form())
	}
	if s.String() != "primary" || s.Source() != "(sym primary)" || s.Form() != schema.KeysSym {
		t.Errorf("sym key: %q %q %v", s.String(), s.Source(), s.Form())
	}
	m := map[schema.TokenKey]int{i: 1, s: 2}
	if m[schema.IntKey(4)] != 1 || m[schema.SymKey("primary")] != 2 {
		t.Error("keys must be usable as map keys")
	}
	if schema.IntKey(0) == schema.SymKey("") {
		t.Error("an Int key and a symbol key must differ")
	}
}
