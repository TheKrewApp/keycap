//go:build gui

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
)

// These tests open real windows. They must never do so on somebody's desktop:
// they get a display of their own, one without a screen (broadway), and where
// that cannot be had they do not run. They never talk to Hyprland either: the
// binds are the ones recorded in testdata/.
func TestMain(m *testing.M) {
	for _, name := range []string{"WAYLAND_DISPLAY", "WAYLAND_SOCKET", "DISPLAY", "HYPRLAND_INSTANCE_SIGNATURE", "SWAYSOCK"} {
		os.Unsetenv(name)
	}
	number := 100 + os.Getpid()%800
	server := exec.Command("gtk4-broadwayd", "--address", "127.0.0.1", ":"+strconv.Itoa(number))
	if err := server.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "gui tests need gtk4-broadwayd, and never use your desktop:", err)
		os.Exit(1)
	}
	done := make(chan struct{})
	go func() { server.Wait(); close(done) }()
	select {
	case <-done:
		fmt.Fprintln(os.Stderr, "gui tests: gtk4-broadwayd did not stay up")
		os.Exit(1)
	case <-time.After(700 * time.Millisecond):
	}
	os.Setenv("GDK_BACKEND", "broadway")
	os.Setenv("BROADWAY_DISPLAY", ":"+strconv.Itoa(number))
	gtk.Init()
	code := m.Run()
	server.Process.Kill()
	<-done
	os.Exit(code)
}

func TestNeverOnADesktop(t *testing.T) {
	d := gdk.DisplayGetDefault()
	if d == nil || !strings.EqualFold(d.Name(), "broadway") {
		t.Fatalf("the tests would draw on a real display")
	}
}

// XKB keycodes of the modifiers (evdev + 8), as GTK passes them.
const (
	codeShiftL = 50
	codeShiftR = 62
	codeCtrlL  = 37
	codeAltL   = 64
)

func window(t *testing.T, extra ...hypr.Bind) (*Window, *gtk.Window) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/binds.json")
	if err != nil {
		t.Fatal(err)
	}
	binds, err := hypr.ParseBinds(data)
	if err != nil {
		t.Fatal(err)
	}
	binds = append(binds, extra...)
	l, err := layout.Builtin("iso-105")
	if err != nil {
		t.Fatal(err)
	}
	Style()
	win := gtk.NewWindow()
	w := New(win, model.Build(binds, l.Has), l)
	win.Present()
	t.Cleanup(win.Destroy)
	return w, win
}

func has(w *Window, code int, class string) bool { return w.keys[code].btn.HasCSSClass(class) }

func TestSuperLayerFirst(t *testing.T) {
	w, _ := window(t)
	if w.Layer() != (model.Layer{Mods: hypr.Super}) {
		t.Fatalf("starts on %v", w.Layer())
	}
	if !has(w, 17, "kc-bound") || w.keys[17].what.Text() != "Close (or dismiss a spot dialog)" {
		t.Fatalf("SUPER + W shows %q", w.keys[17].what.Text())
	}
	if has(w, 21, "kc-bound") { // Y: free with SUPER
		t.Fatal("SUPER + Y drawn bound")
	}
	if !has(w, 125, "kc-mod") || has(w, 42, "kc-mod") {
		t.Fatal("the SUPER key should be lit, Shift not")
	}
	if !strings.HasPrefix(w.status.Text(), "SUPER · ") {
		t.Fatalf("status %q", w.status.Text())
	}
}

// No buttons choose the layer: SUPER's shows, else the modifiers held.
func TestNoChips(t *testing.T) {
	w, _ := window(t)
	if w.Layer().Mods != hypr.Super {
		t.Fatalf("layer %v", w.Layer())
	}
	w.Press(gdk.KEY_Shift_L, codeShiftL)
	if w.Layer().Mods != hypr.Shift || !has(w, 42, "kc-mod") {
		t.Fatalf("layer %v", w.Layer())
	}
}

// A key pressed with the search not clicked into shows what it does; it does
// not type. Clicked into, it types; Esc leaves the search, then closes.
func TestKeysTypeOnlyIntoAClickedSearch(t *testing.T) {
	w, _ := window(t)
	if !w.Press(gdk.KEY_3, 12) { // 3: evdev 4
		t.Fatal("3 went on to the search")
	}
	if w.selected != 4 || !strings.Contains(labels(w.details), "Switch to workspace 3") {
		t.Fatalf("details: %q", labels(w.details))
	}
	w.search.GrabFocus()
	if !w.searchFocused() {
		t.Skip("no focus on this display")
	}
	if w.Press(gdk.KEY_3, 12) {
		t.Fatal("3 kept from the search clicked into")
	}
	w.Press(gdk.KEY_Super_L, 133)
	if !w.Press(gdk.KEY_t, 28) || w.selected != 20 {
		t.Fatal("SUPER + T in the search not shown")
	}
	w.Release(gdk.KEY_Super_L, 133)
	w.Press(gdk.KEY_Escape, 9)
	if w.searchFocused() {
		t.Fatal("Esc did not leave the search")
	}
}

func TestHeldModifiersShowTheirLayer(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_Control_L, codeCtrlL)
	w.Press(gdk.KEY_Alt_L, codeAltL)
	if w.Layer().Mods != hypr.Ctrl|hypr.Alt || !has(w, 111, "kc-bound") { // CTRL + ALT + Delete
		t.Fatalf("held: %v", w.Layer())
	}
	if !strings.Contains(w.status.Text(), "CTRL + ALT held") {
		t.Fatalf("status %q", w.status.Text())
	}
	w.Release(gdk.KEY_Control_L, codeCtrlL)
	w.Release(gdk.KEY_Alt_L, codeAltL)
	if w.Layer().Mods != hypr.Super {
		t.Fatalf("after letting go: %v", w.Layer())
	}
}

// Both Shifts held, one let go: SHIFT is still held.
func TestBothShifts(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_Shift_L, codeShiftL)
	w.Press(gdk.KEY_Shift_R, codeShiftR)
	w.Release(gdk.KEY_Shift_L, codeShiftL)
	if w.Layer().Mods != hypr.Shift {
		t.Fatalf("one Shift still held, layer %v", w.Layer())
	}
	w.Release(gdk.KEY_Shift_R, codeShiftR)
	if w.Layer().Mods != hypr.Super {
		t.Fatalf("none held, layer %v", w.Layer())
	}
}

// AltGr is not ALT: holding it does not show the ALT layer.
func TestAltGrIsNotAlt(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_ISO_Level3_Shift, 108)
	if w.Layer().Mods != hypr.Super {
		t.Fatalf("AltGr shows %v", w.Layer())
	}
}

// Text typed but not yet searched (search-changed comes later) dims nothing.
func TestTypedButNotYetSearched(t *testing.T) {
	w, _ := window(t)
	w.search.SetText("W")
	w.Press(gdk.KEY_Shift_L, codeShiftL)
	w.Release(gdk.KEY_Shift_L, codeShiftL)
	if has(w, 17, "kc-dim") || strings.Contains(w.status.Text(), "found") {
		t.Fatalf("the window shows a search not run: %q", w.status.Text())
	}
}

// Binds in a submap have no chip yet: they are listed, not left out.
func TestSubmapBindsAreListed(t *testing.T) {
	w, _ := window(t, hypr.Bind{Key: "H", Submap: "resize", Description: "Shrink left"})
	found := false
	for _, it := range w.other {
		if it.e.Submap == "resize" && it.child.Visible() && it.strip.Visible() {
			found = true
		}
	}
	if !found {
		t.Fatal("the resize submap's bind is not listed")
	}
}

func TestSearch(t *testing.T) {
	w, _ := window(t)
	w.search.SetText("workspace 3")
	w.applySearch()
	if !has(w, 4, "kc-match") || !has(w, 17, "kc-dim") { // SUPER + 3; W is not found
		t.Fatal("the search did not mark SUPER + 3 alone")
	}
	if !strings.Contains(w.status.Text(), "SUPER + SHIFT 1") {
		t.Fatalf("status does not say where else: %q", w.status.Text())
	}
	w.Press(gdk.KEY_Escape, 9)
	if w.search.Text() != "" || has(w, 17, "kc-dim") {
		t.Fatal("Esc did not clear the search")
	}
}

// A search finding binds on many layers lists them all in the status; the
// window does not grow wider for it (it went off the screen).
// Both widths count: an unresized window takes the natural one.
func TestSearchKeepsTheWidth(t *testing.T) {
	w, win := window(t)
	settle := func() {
		for range 50 {
			glibIterate()
		}
	}
	settle()
	if w.status.Layout().IsEllipsized() {
		t.Fatalf("the status is cut short with room for it: %q", w.status.Text())
	}
	least, natural, _, _ := w.Root.Measure(gtk.OrientationHorizontal, -1)
	wide := win.Width()
	w.search.SetText("e") // found on a dozen layers
	w.applySearch()
	if !strings.Contains(w.status.Text(), "SHIFT + CTRL + ALT") {
		t.Fatalf("the status does not list the many layers: %q", w.status.Text())
	}
	l, n, _, _ := w.Root.Measure(gtk.OrientationHorizontal, -1)
	if l != least || n != natural {
		t.Fatalf("searching made the window %d (least) and %d (natural) wide, %d and %d before", l, n, least, natural)
	}
	settle()
	if win.Width() != wide {
		t.Fatalf("searching made the window %d wide, %d before", win.Width(), wide)
	}
	if !w.status.Layout().IsEllipsized() {
		t.Fatalf("the long status is not cut short (so no tooltip has it): %q", w.status.Text())
	}
}

func TestSearchFiltersTheMouse(t *testing.T) {
	w, _ := window(t)
	w.search.SetText("scroll")
	w.applySearch()
	shown := 0
	for _, it := range w.other {
		if it.child.Visible() {
			shown++
			if !strings.Contains(strings.ToLower(it.e.Label()), "scroll") {
				t.Errorf("%s shown", it.e.Label())
			}
		}
	}
	if shown == 0 {
		t.Fatal("no scroll binds among the mouse's")
	}
	w.search.SetText("workspace 3")
	w.applySearch()
	for _, it := range w.other {
		if it.strip.Visible() {
			t.Fatal("the mouse strip is shown, nothing in it found")
		}
	}
}

// The media keys are not drawn (their icons are on the keys): not listed, and
// not found.
func TestNoOtherKeys(t *testing.T) {
	w, _ := window(t)
	for _, it := range w.other {
		if !it.e.Mouse && it.e.Submap == "" {
			t.Fatalf("%s listed", it.e.Label())
		}
	}
	w.search.SetText("brightness")
	w.applySearch()
	if len(w.query) != 0 || !strings.Contains(w.status.Text(), "0 found") {
		t.Fatalf("found %d: %q", len(w.query), w.status.Text())
	}
}

func TestDetails(t *testing.T) {
	w, _ := window(t)
	w.Select(17)
	text := labels(w.details)
	if !strings.Contains(text, "SUPER + W") || !strings.Contains(text, "Close (or dismiss a spot dialog)") {
		t.Fatalf("details: %q", text)
	}
	if !strings.Contains(text, "SUPER + CTRL + W  Wifi controls") {
		t.Fatalf("other layers missing: %q", text)
	}
	if !has(w, 17, "kc-selected") {
		t.Fatal("not marked selected")
	}
	w.Select(17)
	if w.selected != 0 || !strings.Contains(labels(w.details), "Press a key") {
		t.Fatal("selecting again did not unpin")
	}
}

func TestEscCloses(t *testing.T) {
	w, win := window(t)
	closed := false
	win.ConnectCloseRequest(func() bool { closed = true; return false })
	w.Press(gdk.KEY_Escape, 9)
	if !closed {
		t.Fatal("Esc with no search did not close")
	}
}

// Keys keep their size, border and all: a long description is cut, a found or
// shared key's edge is drawn inside it, nothing widens a key.
func TestKeysKeepTheirSize(t *testing.T) {
	w, win := window(t, hypr.Bind{Key: "W", Modmask: hypr.Super, Description: "a second bind on SUPER + W"})
	check := func(state string) {
		t.Helper()
		for i := 0; i < 100; i++ {
			glibIterate()
		}
		for code, kv := range w.keys {
			wantW, wantH := kv.btn.SizeRequest()
			a := kv.btn.Allocation()
			if a.Width() != wantW || a.Height() != wantH {
				t.Errorf("%s: key %d (%q) is %dx%d, made %dx%d", state, code, kv.what.Text(), a.Width(), a.Height(), wantW, wantH)
			}
		}
	}
	if !has(w, 17, "kc-shared") {
		t.Fatal("SUPER + W not drawn shared")
	}
	for _, layer := range []uint32{hypr.Super, hypr.Super | hypr.Shift, hypr.Super | hypr.Ctrl, hypr.Super | hypr.Alt} {
		w.mods = layer
		w.refresh()
		check(model.Mods(layer))
	}
	w.mods = hypr.Super
	w.search.SetText("workspace")
	w.applySearch()
	check("searching")

	// The details keep one height, however much a key has to say.
	before := win.Height()
	w.Select(2)
	check("selected")
	if win.Height() != before {
		t.Errorf("the window went from %d to %d tall with a key selected", before, win.Height())
	}
}

func labels(w gtk.Widgetter) string {
	var out []string
	var walk func(gtk.Widgetter)
	walk = func(x gtk.Widgetter) {
		base := gtk.BaseWidget(x)
		if l, ok := x.(*gtk.Label); ok {
			out = append(out, l.Text())
		}
		for c := base.FirstChild(); c != nil; c = gtk.BaseWidget(c).NextSibling() {
			walk(c)
		}
	}
	walk(w)
	return strings.Join(out, "\n")
}

func glibIterate() { glib.MainContextDefault().Iteration(false) }

// Every key pressed is drawn pressed while held.
func TestAPressedKeyLightsUp(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_y, 29) // Y: evdev 21
	if !has(w, 21, "kc-down") {
		t.Fatal("Y not drawn pressed")
	}
	w.Release(gdk.KEY_y, 29)
	if has(w, 21, "kc-down") {
		t.Fatal("Y still drawn pressed")
	}
}

// Holding SUPER: the keys that go with it stand out, the rest step back.
func TestHeldSuperShowsWhatGoesWithIt(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_Super_L, 133)
	if !has(w, 17, "kc-reach") || !has(w, 21, "kc-dim") || has(w, 125, "kc-dim") {
		t.Fatalf("W reach %v, Y dim %v, Super dim %v", has(w, 17, "kc-reach"), has(w, 21, "kc-dim"), has(w, 125, "kc-dim"))
	}
	if !strings.Contains(w.status.Text(), "SUPER held · 42 keys go with it") {
		t.Fatalf("status %q", w.status.Text())
	}
	w.Release(gdk.KEY_Super_L, 133)
	if has(w, 17, "kc-reach") || has(w, 21, "kc-dim") {
		t.Fatal("still marked after letting go")
	}
}

// SUPER + T held: keycap shows what it does (Hyprland, in keycap's submap, does
// not run it), and the key does not go on to the search.
func TestACombinationShowsWhatItDoes(t *testing.T) {
	w, _ := window(t)
	w.Press(gdk.KEY_Super_L, 133)
	if !w.Press(gdk.KEY_t, 28) { // T: evdev 20
		t.Fatal("SUPER + T went on to the search")
	}
	if w.selected != 20 || !strings.Contains(labels(w.details), "SUPER + T") || !strings.Contains(labels(w.details), "Terminal") {
		t.Fatalf("details: %q", labels(w.details))
	}
	if w.search.Text() != "" {
		t.Fatal("typed into the search")
	}
}

type grabCalls struct{ calls []string }

func (g *grabCalls) Enter() { g.calls = append(g.calls, "enter") }
func (g *grabCalls) Leave() { g.calls = append(g.calls, "leave") }

// The keyboard is taken from Hyprland's binds only while keycap has it.
func TestGrabFollowsTheFocus(t *testing.T) {
	w, _ := window(t)
	g := &grabCalls{}
	w.Grab = g
	w.Active(true)
	w.Press(gdk.KEY_Super_L, 133)
	w.Active(false)
	if strings.Join(g.calls, ",") != "enter,leave" {
		t.Fatalf("calls %v", g.calls)
	}
	if w.heldMods() != 0 || len(w.down) != 0 {
		t.Fatal("keys still held after losing the focus")
	}
}

// SUPER kept down from SUPER+F1: its press went to the window before, yet a key
// pressed with it is a combination (GDK says SUPER is held).
func TestSuperHeldFromBefore(t *testing.T) {
	w, _ := window(t)
	w.Sync(gdk.SuperMask)
	if !w.Press(gdk.KEY_t, 28) || w.selected != 20 {
		t.Fatal("SUPER + T not shown")
	}
	w.Sync(gdk.SuperMask)
	w.Release(gdk.KEY_Super_L, 133)
	if w.heldMods() != 0 {
		t.Fatal("SUPER still held after its release")
	}
	// A release that went elsewhere: GDK says nothing is held.
	w.Press(gdk.KEY_Super_L, 133)
	w.Sync(0)
	if w.heldMods() != 0 || w.Layer().Mods != hypr.Super {
		t.Fatal("a SUPER let go of unseen is still held")
	}
}

// The key pressed is shown, also with the pointer on another.
func TestThePressedKeyBeatsThePointer(t *testing.T) {
	w, _ := window(t)
	w.hover(30) // A
	w.Press(gdk.KEY_Super_L, 133)
	w.Press(gdk.KEY_t, 28)
	if !strings.Contains(labels(w.details), "Terminal") {
		t.Fatalf("details: %q", labels(w.details))
	}
}

// The picker says which keyboard was picked; the window then drawn for it
// takes the focus, and the one before is no longer told of it.
func TestPicker(t *testing.T) {
	w, win := window(t)
	var picked []string
	w.AddPicker([]string{"iso-105", "iso-tkl"}, []string{"ISO, 105 keys", "ISO TKL"}, "iso-105", func(n string) { picked = append(picked, n) })
	if w.picker.Selected() != 0 {
		t.Fatal("the layout drawn is not the one shown picked")
	}
	w.picker.SetSelected(1)
	if len(picked) != 1 || picked[0] != "iso-tkl" {
		t.Fatalf("picked %v", picked)
	}
	l, _ := layout.Builtin("iso-tkl")
	g := &grabCalls{}
	w.Grab = g
	w.Close()
	w2 := New(win, model.Build(nil, l.Has), l)
	if _, ok := w2.keys[79]; ok { // KP_1
		t.Fatal("the TKL has a numpad")
	}
	w.Active(false) // what the window would tell it, were it still told
	g.calls = nil
	win.Present()
	if w2.searchFocused() {
		t.Fatal("the new window's search took the focus")
	}
	if !w2.Press(gdk.KEY_3, 12) || w2.selected != 4 {
		t.Fatal("keys do not reach the new window")
	}
}

// Esc out of the search gives the keys back to the keyboard: the focus goes to
// it, not nowhere (where a key would reach no handler of the content).
func TestEscOutOfTheSearchFocusesTheKeyboard(t *testing.T) {
	w, win := window(t)
	w.search.GrabFocus()
	if !w.searchFocused() {
		t.Skip("no focus on this display")
	}
	w.Press(gdk.KEY_Escape, 9)
	if !w.board.IsFocus() || w.searchFocused() {
		t.Fatal("the keyboard does not have the focus")
	}
	_ = win
}

// Keys in the picker are its own: Esc closes its list, not keycap.
func TestPickerKeepsItsKeys(t *testing.T) {
	w, win := window(t)
	closed := false
	win.ConnectCloseRequest(func() bool { closed = true; return false })
	w.AddPicker([]string{"iso-105"}, []string{"ISO"}, "iso-105", func(string) {})
	w.picker.GrabFocus()
	if !w.focusIn(w.picker) {
		t.Skip("no focus on this display")
	}
	if w.Press(gdk.KEY_Escape, 9) || w.Press(gdk.KEY_Down, 116) || closed {
		t.Fatal("keycap took the picker's keys")
	}
}
