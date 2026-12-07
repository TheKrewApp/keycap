// keycap: Hyprland's keybinds drawn on a keyboard.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/kbd"
	"github.com/TheKrewApp/keycap/internal/keys"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
	"github.com/TheKrewApp/keycap/internal/ui"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fl := flag.NewFlagSet("keycap", flag.ContinueOnError)
	fl.SetOutput(stderr)
	list := fl.Bool("list", false, "print the binds as they would be drawn, layer by layer, and exit")
	lay := fl.String("layout", "", "the keyboard drawn: "+strings.Join(layout.Names(), ", ")+" (default: the one picked last for the keyboards plugged in, else a guess, else iso-105)")
	showVersion := fl.Bool("version", false, "print the version and exit")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() > 0 {
		fmt.Fprintf(stderr, "keycap: unexpected %q (see --help)\n", fl.Arg(0))
		return 2
	}
	if *showVersion {
		fmt.Fprintln(stdout, "keycap", version)
		return 0
	}
	if *lay != "" && !layout.Has(*lay) {
		fmt.Fprintf(stderr, "keycap: no layout %q (%s)\n", *lay, strings.Join(layout.Names(), ", "))
		return 2
	}
	// The keyboard: --layout, else the one picked for the keyboards plugged in
	// now, else a guess from them, else a full ISO one.
	kbs, err := kbd.Find()
	if err != nil {
		fmt.Fprintln(stderr, "keycap: the keyboards plugged in:", err)
	}
	picks, err := kbd.LoadPicks()
	if err != nil {
		fmt.Fprintln(stderr, "keycap:", err, "(a pick writes it anew)")
	}
	name := kbd.Choose(*lay, picks, kbs, "iso-105", layout.Has)
	l, err := layout.Builtin(name)
	if err != nil {
		fmt.Fprintln(stderr, "keycap:", err)
		return 2
	}
	if !*list {
		var grab ui.Grabber
		if c, err := hypr.Default(); err == nil {
			grab = &ui.SubmapGrab{Name: "keycap", Client: c, Log: func(err error) {
				fmt.Fprintln(stderr, "keycap: Hyprland's binds stay on:", err)
			}}
		}
		board := ui.Board{Layout: name, Log: func(err error) { fmt.Fprintln(stderr, "keycap:", err) }}
		if picks != nil {
			board.Save = func(picked string) error { return picks.Save(kbd.ID(kbs), picked) }
		}
		return ui.Run(func() ([]hypr.Bind, error) {
			c, err := hypr.Default()
			if err != nil {
				return nil, err
			}
			return c.Binds()
		}, board, grab)
	}
	c, err := hypr.Default()
	if err != nil {
		fmt.Fprintln(stderr, "keycap:", err)
		return 1
	}
	binds, err := c.Binds()
	if err != nil {
		fmt.Fprintln(stderr, "keycap:", err)
		return 1
	}
	printList(stdout, model.Build(binds, l.Has), l)
	return 0
}

// printList writes every layer and its keys, then what has no key drawn.
func printList(w io.Writer, m *model.Model, l *layout.Layout) {
	for _, lc := range m.Layers(l.Has) {
		unit := "keys"
		if lc.Keys == 1 {
			unit = "key"
		}
		fmt.Fprintf(w, "%s (%d %s)\n", lc.Layer, lc.Keys, unit)
		for _, k := range l.Keys {
			for _, e := range m.On(lc.Layer, k.Code) {
				mark := ""
				if m.Shared(e) {
					mark = "  ⚠ shared"
				}
				fmt.Fprintf(w, "  %-8s %s%s\n", keys.Label[k.Code], e.Label(), mark)
			}
		}
	}
	if un := m.Unplaced(l.Has); len(un) > 0 {
		fmt.Fprintf(w, "Other keys (not on %s)\n", l.Name)
		for _, e := range un {
			fmt.Fprintf(w, "  %-28s %s\n", e.Combo(), e.Label())
		}
	}
	if ms := m.Mouse(); len(ms) > 0 {
		fmt.Fprintln(w, "Mouse")
		for _, e := range ms {
			fmt.Fprintf(w, "  %-28s %s\n", e.Combo(), e.Label())
		}
	}
}
