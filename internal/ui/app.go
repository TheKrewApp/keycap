package ui

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
)

// AppID names keycap to the desktop: it is the window's class (app_id) that a
// window rule matches.
const AppID = "app.thekrew.keycap"

// Run opens the window, and returns when it is closed. Run while one is open,
// it closes that one instead: the key that opens keycap also closes it. grab,
// if not nil, takes the keyboard from Hyprland's binds while the window has it;
// it is given back however keycap ends: closed, its key, a signal.
//
// The keyboard drawn is board.Layout; picking another in the window draws that
// one, and board.Save is told it (kept for the keyboards plugged in).
func Run(load func() ([]hypr.Bind, error), board Board, grab Grabber) int {
	app := gtk.NewApplication(AppID, gio.ApplicationFlagsNone)
	leave := func() {
		if grab != nil {
			grab.Leave()
		}
	}
	app.ConnectShutdown(leave)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	go func() {
		<-stop
		signal.Reset(syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP) // a second one ends keycap however stuck
		glib.IdleAdd(func() {
			leave()
			app.Quit()
		})
	}()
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
		binds, err := load()
		var w *Window
		var draw func(name string) error
		draw = func(name string) error {
			l, err := layout.Builtin(name)
			if err != nil {
				return err
			}
			if w != nil {
				w.Close()
			}
			w = New(&win.Window, model.Build(binds, l.Has), l)
			w.Grab = grab
			var titles []string
			for _, n := range layout.Names() {
				lt, _ := layout.Builtin(n)
				titles = append(titles, lt.Name)
			}
			w.AddPicker(layout.Names(), titles, name, func(picked string) {
				// Not from inside the picker's own signal: it is replaced.
				glib.IdleAdd(func() {
					if err := draw(picked); err != nil {
						board.log(err)
						return
					}
					if board.Save == nil {
						w.Warn("not kept for next time: keycap's keyboards file did not read")
					} else if err := board.Save(picked); err != nil {
						board.log(err)
						w.Warn("not kept for next time: " + err.Error())
					}
				})
			})
			return nil
		}
		if err == nil {
			err = draw(board.Layout)
		}
		if err != nil {
			msg := gtk.NewLabel("keycap: " + err.Error())
			msg.SetWrap(true)
			msg.SetMarginTop(24)
			msg.SetMarginBottom(24)
			msg.SetMarginStart(24)
			msg.SetMarginEnd(24)
			win.SetChild(msg)
		}
		win.ConnectCloseRequest(func() bool {
			leave()
			return false
		})
		win.Present()
	})
	return app.Run(nil)
}

// Board is the keyboard drawn and where a pick of another goes.
type Board struct {
	Layout string             // the layout drawn first
	Save   func(string) error // keeps the layout picked; nil: kept nowhere
	Log    func(error)        // told what went wrong; nil: nothing
}

func (b Board) log(err error) {
	if b.Log != nil {
		b.Log(err)
	}
}
