//go:build gui

package ui

import (
	"os"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"testing"
	"time"

	"github.com/TheKrewApp/keycap/internal/ui/shot"
)

// TestShot draws the window into PNGs, when KEYCAP_SHOT names a folder: a look
// at it without anybody's screen (the display is broadway's).
func TestShot(t *testing.T) {
	dir := os.Getenv("KEYCAP_SHOT")
	if dir == "" {
		t.Skip("KEYCAP_SHOT not set")
	}
	w, win := window(t)
	win.SetDefaultSize(1400, 900)
	shot := func(name string) {
		win.QueueDraw()
		deadline := time.Now().Add(1500 * time.Millisecond)
		for time.Now().Before(deadline) {
			glibIterate()
			time.Sleep(5 * time.Millisecond)
		}
		if !shot.Save(win, dir+"/"+name+".png") {
			t.Fatal("not saved")
		}
	}
	shot("super")
	w.Press(gdk.KEY_Shift_L, 50)
	w.Press(gdk.KEY_Super_L, 133)
	w.Select(2)
	shot("super-shift")
	w.Release(gdk.KEY_Super_L, 133)
	w.Release(gdk.KEY_Shift_L, 50)
	w.Select(2)
	w.search.SetText("workspace")
	w.applySearch()
	shot("search")
	w.search.SetText("")
	w.applySearch()
	w.Press(gdk.KEY_Super_L, 133)
	w.Press(gdk.KEY_t, 28)
	shot("held-super-t")
	w.Release(gdk.KEY_Super_L, 133)
	w.Release(gdk.KEY_t, 28)
	names := layout.Names()
	var titles []string
	for _, n := range names {
		l, _ := layout.Builtin(n)
		titles = append(titles, l.Name)
	}
	w.Close()
	l65, _ := layout.Builtin("iso-65")
	data, _ := os.ReadFile("../../testdata/binds.json")
	binds, _ := hypr.ParseBinds(data)
	w = New(win, model.Build(binds, l65.Has), l65)
	w.AddPicker(names, titles, "iso-65", func(string) {})
	shot("iso-65")
}
