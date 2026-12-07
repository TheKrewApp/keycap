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
		// The main block is 15 units; what is beside and above it makes the rest.
		size := map[string][2]float64{"105": {22.5, 6.5}, "104": {22.5, 6.5}, "tkl": {18.25, 6.5}, "75": {16, 6}, "65": {16, 5}, "60": {15, 5}}
		_, kind, _ := strings.Cut(n, "-")
		if wh := size[kind]; l.W != wh[0] || l.H != wh[1] {
			t.Errorf("%s is %gx%g, want %gx%g", n, l.W, l.H, wh[0], wh[1])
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
		codes := []int{14, 28} // Backspace, Enter
		switch {
		case strings.HasSuffix(n, "-60"):
			codes = append(codes, 54, 97) // right Shift, right Ctrl
		case !strings.HasSuffix(n, "-75") && !strings.HasSuffix(n, "-65"): // there the arrows come in
			codes = append(codes, 54, 97, 88) // and F12
		}
		for _, code := range codes {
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
