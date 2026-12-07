package ui

import (
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
)

// AppID names keycap to the desktop: it is the window's class (app_id) that a
// window rule matches.
const AppID = "app.thekrew.keycap"

// Run opens the window, and returns when it is closed. Run while one is open,
// it closes that one instead: the key that opens keycap also closes it.
func Run(load func() (*model.Model, *layout.Layout, error)) int {
	app := gtk.NewApplication(AppID, gio.ApplicationFlagsNone)
	var open *gtk.ApplicationWindow
	app.ConnectActivate(func() {
		if open != nil {
			open.Close()
			return
		}
		Style()
		win := gtk.NewApplicationWindow(app)
		win.SetTitle("Keybinds")
		win.SetDecorated(false) // a floating panel: Esc closes it, as does its key
		open = win
		m, l, err := load()
		if err != nil {
			msg := gtk.NewLabel("keycap: " + err.Error())
			msg.SetWrap(true)
			msg.SetMarginTop(24)
			msg.SetMarginBottom(24)
			msg.SetMarginStart(24)
			msg.SetMarginEnd(24)
			win.SetChild(msg)
		} else {
			New(&win.Window, m, l)
		}
		win.Present()
	})
	return app.Run(nil)
}
