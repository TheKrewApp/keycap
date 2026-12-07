package layout

import (
	"strings"
	"testing"
)

func TestBuiltins(t *testing.T) {
	want := map[string]int{"ansi-104": 104, "iso-105": 105}
	for _, n := range Names() {
		l, err := Builtin(n)
		if err != nil {
			t.Fatalf("%s: %v", n, err)
		}
		if c, ok := want[n]; ok && len(l.Keys) != c {
			t.Errorf("%s has %d keys, want %d", n, len(l.Keys), c)
		}
		// The main block is 15 units, the whole 22.5 wide and 6.5 tall.
		if l.W != 22.5 || l.H != 6.5 {
			t.Errorf("%s is %gx%g, want 22.5x6.5", n, l.W, l.H)
		}
	}
	iso, _ := Builtin("iso-105")
	if !iso.Has(86) {
		t.Error("ISO has no key beside left Shift")
	}
	ansi, _ := Builtin("ansi-104")
	if ansi.Has(86) {
		t.Error("ANSI has the ISO key")
	}
}

// Rows of the main block end at the same edge.
func TestMainBlockIsSquare(t *testing.T) {
	for _, n := range Names() {
		l, _ := Builtin(n)
		for _, code := range []int{14, 28, 54, 97, 88} { // Backspace, Enter, right Shift, right Ctrl, F12
			k := l.Keys[l.at[code]]
			if k.X+k.W != 15 {
				t.Errorf("%s: key %d ends at %g, want 15", n, code, k.X+k.W)
			}
		}
	}
}

func TestErrors(t *testing.T) {
	cases := map[string]string{
		`rows = ["A A"]`:            "already",
		`rows = ["Nonsense"]`:       "no key types",
		`rows = ["A:0"]`:            "not a size",
		`rows = ["A:1x-1"]`:         "not a size",
		`rows = ["#0"]`:             "not a key code",
		`rows = ["A:1x2", "B"]`:     "overlap",
		`rows = ["_1"]`:             "no keys",
		"rows = [\"A\"]\nother = 1": "other",
	}
	for src, want := range cases {
		_, err := Parse([]byte(src))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want %q", src, err, want)
		}
	}
	if _, err := Builtin("../x"); err == nil {
		t.Error("a path as a layout name")
	}
}

func TestATallKeyWithItsGap(t *testing.T) {
	l, err := Parse([]byte(`rows = ["A B:1x2", "C"]`))
	if err != nil {
		t.Fatal(err)
	}
	if l.H != 2 || l.W != 2 {
		t.Fatalf("%gx%g", l.W, l.H)
	}
}
