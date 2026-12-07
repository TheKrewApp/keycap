//go:build gui

package ui

import (
	"os"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"testing"
	"time"

	"github.com/TheKrewApp/keycap/internal/hypr"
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
	w.chips[hypr.Shift].SetActive(true)
	w.Select(2)
	shot("super-shift")
	w.chips[hypr.Shift].SetActive(false)
	w.Select(2)
	w.search.SetText("volume")
	w.applySearch()
	shot("search")
	w.search.SetText("")
	w.applySearch()
	w.Press(gdk.KEY_Super_L, 133)
	w.Press(gdk.KEY_t, 28)
	shot("held-super-t")
}
