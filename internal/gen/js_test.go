package gen

import "testing"

func TestMangleIsInjective(t *testing.T) {
	names := []string{"a", "a-b", "a_b", "a__b", "a_hb", "a?", "a_q", "is-done?", "x1", "X1", "add-todo", "add_todo"}
	seen := map[string]string{}
	for _, n := range names {
		m := mangle("s_", n)
		if prev, dup := seen[m]; dup {
			t.Errorf("%q and %q both mangle to %q", prev, n, m)
		}
		seen[m] = n
		if !isJSIdent(m) {
			t.Errorf("%q mangles to %q, which is not an identifier", n, m)
		}
	}
	if got := mangle("a_", "add-todo"); got != "a_add_htodo" {
		t.Errorf("mangle = %q", got)
	}
}

func TestJSString(t *testing.T) {
	cases := map[string]string{
		`plain`:       `"plain"`,
		"a\"b":        `"a\"b"`,
		"line\nbreak": `"line\nbreak"`,
		"back\\slash": `"back\\slash"`,
		"</script>":   `"\u003c/script\u003e"`,
		"\u2028x":     `"\u2028x"`,
	}
	for in, want := range cases {
		if got := jsString(in); got != want {
			t.Errorf("jsString(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestJSMember(t *testing.T) {
	cases := map[string]string{"done": "o.done", "is-done": `o["is-done"]`, "class": `o["class"]`, "x1": "o.x1", "1x": `o["1x"]`, "ok?": `o["ok?"]`}
	for name, want := range cases {
		if got := jsMember("o", name); got != want {
			t.Errorf("jsMember(o, %q) = %s, want %s", name, got, want)
		}
	}
}
