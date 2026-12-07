package layout

import "testing"

// Every layout reads, with the keys it should have (Fn is no key: a gap).
func TestSizes(t *testing.T) {
	want := map[string]int{"iso-105": 105, "ansi-104": 104, "iso-tkl": 88, "ansi-tkl": 87, "iso-75": 84, "ansi-75": 83, "iso-65": 68, "ansi-65": 67, "iso-60": 61, "ansi-60": 60}
	for name, n := range want {
		l, err := Builtin(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(l.Keys) != n {
			t.Errorf("%s: %d keys, want %d", name, len(l.Keys), n)
		}
	}
}
