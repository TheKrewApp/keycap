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
	return Build(binds)
}

func TestLayers(t *testing.T) {
	m := recorded(t)
	ls := m.Layers()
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
	})
	var got []string
	for _, l := range m.Layers() {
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
	})
	es := m.On(Layer{Mods: hypr.Super}, 17)
	if len(es) != 3 || !m.Shared(es[0]) || !m.Shared(es[1]) || m.Shared(es[2]) {
		t.Fatalf("shared: %v %v %v", m.Shared(es[0]), m.Shared(es[1]), m.Shared(es[2]))
	}
	if m.Shared(m.On(Layer{Mods: hypr.Super}, 16)[0]) {
		t.Fatal("SUPER+Q shared with nothing")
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
	e := Build([]hypr.Bind{{Key: "slash", Modmask: hypr.Super | hypr.Alt}}).Entries[0]
	if e.Combo() != "SUPER + ALT + /" {
		t.Errorf("combo %q", e.Combo())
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
