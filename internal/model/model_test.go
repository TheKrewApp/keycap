package model

import (
	"os"
	"testing"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/layout"
)

func recorded(t *testing.T) *Model {
	t.Helper()
	data, err := os.ReadFile("../../testdata/binds.json")
	if err != nil {
		t.Fatal(err)
	}
	binds, err := hypr.ParseBinds(data)
	if err != nil {
		t.Fatal(err)
	}
	return Build(binds, nil)
}

func TestLayers(t *testing.T) {
	m := recorded(t)
	ls := m.Layers(nil)
	if len(ls) == 0 || ls[0].Layer != (Layer{}) {
		t.Fatalf("the first layer is %v, want no modifier", ls)
	}
	if ls[1].Layer.Mods != hypr.Super {
		t.Fatalf("the second layer is %v, want SUPER", ls[1])
	}
	for i := 1; i < len(ls); i++ {
		if ls[i].Layer == ls[i-1].Layer {
			t.Fatalf("layer %v twice", ls[i])
		}
	}
	w := m.On(Layer{Mods: hypr.Super}, 17) // SUPER+W
	if len(w) != 1 || w[0].Label() != "Close (or dismiss a spot dialog)" {
		t.Fatalf("SUPER+W is %v", w)
	}
}

func TestLayerNames(t *testing.T) {
	cases := map[Layer]string{
		{}:                 "no modifier",
		{Mods: hypr.Super}: "SUPER",
		{Mods: hypr.Alt | hypr.Shift | hypr.Super}: "SUPER + SHIFT + ALT",
		{Submap: "resize", Mods: hypr.Ctrl}:        "resize: CTRL",
	}
	for l, want := range cases {
		if l.String() != want {
			t.Errorf("%v is %q, want %q", l.Mods, l.String(), want)
		}
	}
}

func TestOrder(t *testing.T) {
	m := Build([]hypr.Bind{
		{Key: "A", Modmask: hypr.Super | hypr.Shift},
		{Key: "A", Modmask: hypr.Shift},
		{Key: "A", Modmask: hypr.Super},
		{Key: "A", Modmask: 0, Submap: "resize"},
		{Key: "A"},
	}, nil)
	var got []string
	for _, l := range m.Layers(nil) {
		got = append(got, l.String())
	}
	want := []string{"no modifier", "SUPER", "SHIFT", "SUPER + SHIFT", "resize: no modifier"}
	if len(got) != len(want) {
		t.Fatalf("%q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%q, want %q", got, want)
		}
	}
}

func TestShared(t *testing.T) {
	m := Build([]hypr.Bind{
		{Key: "W", Modmask: hypr.Super, Description: "one"},
		{Key: "w", Modmask: hypr.Super, Description: "two"},
		{Key: "W", Modmask: hypr.Super, Release: true, Description: "on release"},
		{Key: "Q", Modmask: hypr.Super},
		{Key: "Q", Modmask: hypr.Super | hypr.Mod5}, // not the same combination
	}, nil)
	es := m.On(Layer{Mods: hypr.Super}, 17)
	if len(es) != 3 || !m.Shared(es[0]) || !m.Shared(es[1]) || m.Shared(es[2]) {
		t.Fatalf("shared: %v %v %v", m.Shared(es[0]), m.Shared(es[1]), m.Shared(es[2]))
	}
	for _, e := range m.On(Layer{Mods: hypr.Super}, 16) {
		if m.Shared(e) {
			t.Fatalf("%s shared, though SUPER + MOD5 + Q is another combination", e.Combo())
		}
	}
	if q := m.On(Layer{Mods: hypr.Super}, 16); q[1].Combo() != "SUPER + MOD5 + Q" {
		t.Fatalf("combo %q", q[1].Combo())
	}
}

func TestMouseAndUnplaced(t *testing.T) {
	m := recorded(t)
	// SUPER + left and right drag, SUPER + wheel, SUPER + ALT + wheel
	if n := len(m.Mouse()); n != 6 {
		t.Fatalf("%d mouse binds, the recording has 6", n)
	}
	iso, _ := layout.Builtin("iso-105")
	for _, e := range m.Unplaced(iso.Has) {
		if len(e.Key) < 4 || e.Key[:4] != "XF86" {
			t.Errorf("%s is not on a full ISO keyboard", e.Combo())
		}
	}
}

func TestLabels(t *testing.T) {
	cases := []struct {
		b    hypr.Bind
		want string
	}{
		{hypr.Bind{Description: "Close"}, "Close"},
		{hypr.Bind{Dispatcher: "HL.Dispatcher(exec_cmd)", Arg: "7"}, "exec_cmd"},
		{hypr.Bind{Dispatcher: "exec", Arg: "kitty"}, "exec kitty"},
	}
	for _, c := range cases {
		e := &Entry{Bind: c.b}
		if e.Label() != c.want {
			t.Errorf("%+v is %q, want %q", c.b, e.Label(), c.want)
		}
	}
	combos := map[string]string{"mouse:272": "SUPER + ALT + left click", "mouse_down": "SUPER + ALT + wheel down", "slash": "SUPER + ALT + /", "KP_1": "SUPER + ALT + KP_1", "KP_End": "SUPER + ALT + KP_End", "1": "SUPER + ALT + 1", "Left": "SUPER + ALT + ←"}
	for key, want := range combos {
		e := Build([]hypr.Bind{{Key: key, Modmask: hypr.Super | hypr.Alt}}, nil).Entries[0]
		if e.Combo() != want {
			t.Errorf("%s: combo %q, want %q", key, e.Combo(), want)
		}
	}
}

func TestSearch(t *testing.T) {
	m := recorded(t)
	if got := m.Search("volume up precise"); len(got) != 1 || got[0].Label() != "Volume up precise" {
		t.Fatalf("%v", got)
	}
	if got := m.Search("SUPER SHIFT workspace 3"); len(got) == 0 {
		t.Fatal("nothing for super shift workspace 3")
	}
	if m.Search("   ") != nil {
		t.Fatal("results for no words")
	}
}

// Layer counts are of the keys drawn: the media keys a full keyboard lacks are
// not counted, they are listed apart.
func TestCountsAreOfKeysDrawn(t *testing.T) {
	iso, _ := layout.Builtin("iso-105")
	data, _ := os.ReadFile("../../testdata/binds.json")
	binds, _ := hypr.ParseBinds(data)
	m := Build(binds, iso.Has)
	for _, lc := range m.Layers(iso.Has) {
		drawn := 0
		for _, k := range iso.Keys {
			if len(m.On(lc.Layer, k.Code)) > 0 {
				drawn++
			}
		}
		if drawn != lc.Keys {
			t.Errorf("%s counts %d keys, %d are drawn", lc.Layer, lc.Keys, drawn)
		}
	}
	if m.Layers(iso.Has)[0].Keys != 1 { // PrtSc alone: the rest are media keys
		t.Errorf("no modifier: %d keys", m.Layers(iso.Has)[0].Keys)
	}
}

// A keysym some keys type goes on the one the keyboard has.
func TestTheKeyTheKeyboardHas(t *testing.T) {
	bind := []hypr.Bind{{Key: "XF86AudioMicMute"}}
	if e := Build(bind, nil).Entries[0]; e.Code != 248 {
		t.Errorf("mic mute on %d, want 248 (KEY_MICMUTE)", e.Code)
	}
	only190 := func(c int) bool { return c == 190 }
	if e := Build(bind, only190).Entries[0]; e.Code != 190 {
		t.Errorf("mic mute on %d, want 190 (KEY_F20, as laptops send it)", e.Code)
	}
	none := func(int) bool { return false }
	m := Build(bind, none)
	if len(m.Unplaced(none)) != 1 {
		t.Error("a key the keyboard lacks is not listed apart")
	}
}

// A Lua bind's arg is an id ("37"): searching "3" must not find it there.
func TestSearchSkipsLuaIDs(t *testing.T) {
	m := Build([]hypr.Bind{
		{Key: "W", Modmask: hypr.Super, Description: "Close", Dispatcher: "HL.Dispatcher(window.close)", Arg: "37"},
		{Key: "3", Modmask: hypr.Super, Description: "Workspace", Dispatcher: "HL.Dispatcher(focus)", Arg: "12"},
		{Key: "K", Modmask: hypr.Super, Dispatcher: "exec", Arg: "kitty --title 3"},
	}, nil)
	got := m.Search("3")
	if len(got) != 2 || got[0].Key != "3" || got[1].Key != "K" {
		var keys []string
		for _, e := range got {
			keys = append(keys, e.Key)
		}
		t.Fatalf("found %v, want 3 (by its key) and K (by its command)", keys)
	}
}

func TestDragOnlyForBindm(t *testing.T) {
	e := Build([]hypr.Bind{{Key: "mouse:272", Modmask: hypr.Super, Mouse: true}}, nil).Entries[0]
	if e.Combo() != "SUPER + left drag" {
		t.Fatalf("bindm: %q", e.Combo())
	}
}
