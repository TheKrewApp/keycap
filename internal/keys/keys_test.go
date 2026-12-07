package keys

import (
	"os"
	"testing"

	"github.com/TheKrewApp/keycap/internal/hypr"
)

func TestCodes(t *testing.T) {
	cases := []struct {
		key  string
		xkb  int
		want int
	}{
		{"W", 0, 17}, {"w", 0, 17}, {"1", 0, 2}, {"0", 0, 11}, {"exclam", 0, 2},
		{"DELETE", 0, 111}, {"Delete", 0, 111}, {"ESCAPE", 0, 1}, {"SPACE", 0, 57},
		{"minus", 0, 12}, {"equal", 0, 13}, {"slash", 0, 53}, {"COMMA", 0, 51},
		{"TAB", 0, 15}, {"BACKSPACE", 0, 14}, {"PRINT", 0, 99}, {"F1", 0, 59}, {"F11", 0, 87},
		{"F12", 0, 88}, {"F13", 0, 183}, {"F24", 0, 194}, {"LEFT", 0, 105},
		{"XF86AudioRaiseVolume", 0, 115}, {"XF86MonBrightnessUp", 0, 225}, {"XF86PowerOff", 0, 116},
		{"anything", 18, 10}, // code:18 is the 9 key (evdev 10)
	}
	for _, c := range cases {
		got, ok := Code(c.key, c.xkb)
		if !ok || got != c.want {
			t.Errorf("Code(%q, %d) = %d, %v; want %d", c.key, c.xkb, got, ok, c.want)
		}
	}
	if _, ok := Code("XF86Nonsense", 0); ok {
		t.Error("an unknown keysym found a key")
	}
}

// Every keyboard bind of the recorded session finds its key.
func TestEveryRecordedBindHasAKey(t *testing.T) {
	data, err := os.ReadFile("../../testdata/binds.json")
	if err != nil {
		t.Fatal(err)
	}
	binds, err := hypr.ParseBinds(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range binds {
		if Mouse(b.Key) {
			continue
		}
		if _, ok := Code(b.Key, b.Keycode); !ok {
			t.Errorf("no key for %q (keycode %d)", b.Key, b.Keycode)
		}
	}
}

func TestEveryNamedKeyHasALabel(t *testing.T) {
	for name, code := range byName {
		if Label[code] == "" {
			t.Errorf("%s (key %d) has no label", name, code)
		}
	}
}
