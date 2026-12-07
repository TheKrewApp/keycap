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
		{"F12", 0, 88}, {"F19", 0, 189}, {"F24", 0, 194}, {"LEFT", 0, 105},
		{"KP_End", 0, 79}, {"KP_1", 0, 79}, {"KP_Delete", 0, 83}, {"KP_Page_Up", 0, 73},
		{"less", 0, 86}, {"greater", 0, 52}, {"XF86Tools", 0, 183}, {"XF86Launch9", 0, 188},
		{"XF86AudioRaiseVolume", 0, 115}, {"XF86MonBrightnessUp", 0, 225}, {"XF86PowerOff", 0, 116},
		{"anything", 18, 10}, // code:18 is the 9 key (evdev 10)
	}
	for _, c := range cases {
		got, ok := Code(c.key, c.xkb)
		if !ok || got != c.want {
			t.Errorf("Code(%q, %d) = %d, %v; want %d", c.key, c.xkb, got, ok, c.want)
		}
	}
	// F13 is a key, but on us it types XF86Tools: a bind on F13 never fires.
	for _, never := range []string{"XF86Nonsense", "F13", "F20"} {
		if _, ok := Code(never, 0); ok {
			t.Errorf("%s found a key", never)
		}
	}
	if cs := Codes("XF86AudioMicMute", 0); len(cs) != 2 || cs[0] != 248 || cs[1] != 190 {
		t.Errorf("mic mute is on %v, want [248 190]", cs)
	}
	if cs := Codes("KP_Home", 0); len(cs) != 1 {
		t.Errorf("KP_Home is on %v", cs)
	}
}

func TestLabelsThatName(t *testing.T) {
	for code, want := range map[int]bool{105: true, 17: true, 2: true, 79: false, 29: true, 97: false, 53: true, 98: false, 119: true, 201: true, 164: true, 200: false} {
		if Names(code) != want {
			t.Errorf("Names(%d [%s]) = %v", code, Label[code], !want)
		}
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
	for name, codes := range byName {
		for _, code := range codes {
			if Label[code] == "" {
				t.Errorf("%s (key %d) has no label", name, code)
			}
		}
	}
}
