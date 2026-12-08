// Package ui is keycap's window: the keyboard with what each
// key does in the layer chosen, the details of a key, and search.
package ui

import (
	"fmt"
	"slices"
	"strings"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/keys"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
)

// unit is one key's width in pixels, gap the space between keys.
const (
	unit = 62
	gap  = 4
)

// modKeys are the keys of each modifier: drawn lit when their layer is shown.
// Only the left Alt: with a layout like cz the right one is AltGr, not ALT.
var modKeys = map[uint32][]int{
	hypr.Super: {125, 126}, hypr.Shift: {42, 54}, hypr.Ctrl: {29, 97}, hypr.Alt: {56},
}

// Grabber takes the keyboard from Hyprland's binds while keycap has it (the
// keycap submap) and gives it back.
type Grabber interface {
	Enter()
	Leave()
}

// Window is keycap's window, built into a gtk.Window.
type Window struct {
	// Grab, when set, is entered while the window is active and left when it
	// is not: Hyprland's binds then rest, and every key comes to keycap.
	Grab Grabber

	Root    *gtk.Box
	win     *gtk.Window
	picker  *gtk.DropDown           // the keyboard picker, if there is one
	top     *gtk.Box                // the bar above the keyboard: status, picker, search
	keysCtl *gtk.EventControllerKey // on the window, taken off by Close
	active  coreglib.SignalHandle   // the window's is-active, told to this one until Close
	m       *model.Model
	l       *layout.Layout
	mods    uint32          // the layer shown when no modifier is held: SUPER's
	held    map[uint]uint32 // modifier keys held down now, by keycode: their layer is shown instead
	down    map[int]bool    // keys held down now (evdev codes): drawn pressed
	status  *gtk.Label
	search  *gtk.SearchEntry
	keys    map[int]*keyView
	order   []int // codes, in the layout's order

	selected int // the key clicked or entered: its details stay
	hovered  int // the key under the pointer
	board    *gtk.Fixed

	details  *gtk.Box
	other    []*stripItem // binds listed below the keyboard: in submaps, of the mouse
	q        string       // the search last run: what query and matching are of
	query    []*model.Entry
	matching map[*model.Entry]bool
}

type keyView struct {
	code int
	btn  *gtk.Button
	cap  *gtk.Label
	what *gtk.Label
}

type stripItem struct {
	e     *model.Entry
	child *gtk.FlowBoxChild
	strip *gtk.Box
}

// New fills win with the window for m drawn on l.
func New(win *gtk.Window, m *model.Model, l *layout.Layout) *Window {
	w := &Window{win: win, m: m, l: l, mods: hypr.Super, held: map[uint]uint32{}, down: map[int]bool{}, keys: map[int]*keyView{}}
	win.AddCSSClass("keycap")
	w.Root = gtk.NewBox(gtk.OrientationVertical, 10)
	w.Root.AddCSSClass("kc-root")

	top := gtk.NewBox(gtk.OrientationHorizontal, 6)
	w.status = gtk.NewLabel("")
	w.status.AddCSSClass("kc-status")
	w.status.SetHExpand(true)
	w.status.SetXAlign(0)
	// Cut short, not wider than the keyboard: a search's list of the other
	// layers can be long, and the window would grow off the screen. Its least
	// and its natural width both stay small (the window takes the natural);
	// it fills the bar all the same.
	w.status.SetEllipsize(pango.EllipsizeEnd)
	w.status.SetMaxWidthChars(1)
	// The whole of it on pointing, only when cut short.
	w.status.SetHasTooltip(true)
	w.status.ConnectQueryTooltip(func(_, _ int, _ bool, tip *gtk.Tooltip) bool {
		if !w.status.Layout().IsEllipsized() {
			return false
		}
		tip.SetText(w.status.Text())
		return true
	})
	top.Append(w.status)
	w.search = gtk.NewSearchEntry()
	w.search.SetPlaceholderText("Search: browser, workspace 3…")
	w.search.SetWidthChars(28)
	w.search.ConnectSearchChanged(w.applySearch)
	top.Append(w.search)
	w.top = top
	w.Root.Append(top)

	board := gtk.NewFixed()
	board.AddCSSClass("kc-board")
	board.SetSizeRequest(int(l.W*unit), int(l.H*unit))
	board.SetHAlign(gtk.AlignCenter)
	board.SetVExpand(false) // the window's spare height is not the keyboard's
	// The keyboard holds the focus, not the search: GTK would give it the first
	// widget that takes it, the search box, and every key would type there.
	board.SetFocusable(true)
	w.board = board
	for _, k := range l.Keys {
		kv := w.keyView(k)
		board.Put(kv.btn, k.X*unit, k.Y*unit)
		w.keys[k.Code] = kv
		w.order = append(w.order, k.Code)
	}
	w.Root.Append(board)

	// The details keep one height, scrolling when long: the window does not
	// grow and shrink as the pointer goes over keys.
	w.details = gtk.NewBox(gtk.OrientationVertical, 4)
	detailsBox := gtk.NewScrolledWindow()
	detailsBox.AddCSSClass("kc-details")
	detailsBox.SetPolicy(gtk.PolicyNever, gtk.PolicyAutomatic)
	detailsBox.SetSizeRequest(-1, 150)
	detailsBox.SetPropagateNaturalHeight(false)
	detailsBox.SetChild(w.details)
	w.Root.Append(detailsBox)

	w.Root.Append(w.strip("In submaps", inSubmaps(m)))
	w.Root.Append(w.strip("Mouse", m.Mouse()))

	keysCtl := gtk.NewEventControllerKey()
	keysCtl.SetPropagationPhase(gtk.PhaseCapture)
	keysCtl.ConnectKeyPressed(func(keyval, keycode uint, state gdk.ModifierType) bool {
		w.Sync(state)
		return w.Press(keyval, keycode)
	})
	keysCtl.ConnectKeyReleased(func(keyval, keycode uint, state gdk.ModifierType) {
		w.Sync(state)
		w.Release(keyval, keycode)
	})
	// On the window, which gets every key even with nothing focused; Close takes
	// it off when a layout picked builds the content anew.
	win.AddController(keysCtl)
	w.keysCtl = keysCtl
	w.active = win.NotifyProperty("is-active", func() { w.Active(win.IsActive()) })

	win.SetChild(w.Root)
	board.GrabFocus() // once it is in the window
	w.refresh()
	return w
}

// Close detaches the window's content before another takes its place: the
// window's focus is no longer told to it. The grab stays as it is.
func (w *Window) Close() {
	w.win.HandlerDisconnect(w.active)
	w.win.RemoveController(w.keysCtl)
}

// Warn says something went wrong, in place of the status until it next changes.
func (w *Window) Warn(msg string) {
	w.status.SetText("⚠ " + msg)
}

// AddPicker puts the keyboard picker beside the search: names are the layouts,
// titles what it shows for them, and pick is told the one chosen.
func (w *Window) AddPicker(names, titles []string, current string, pick func(name string)) {
	dd := gtk.NewDropDownFromStrings(titles)
	dd.SetTooltipText("The keyboard drawn: kept for the keyboards plugged in now")
	dd.SetFocusOnClick(false)
	if i := slices.Index(names, current); i >= 0 {
		dd.SetSelected(uint(i))
	}
	dd.NotifyProperty("selected", func() {
		if i := int(dd.Selected()); i < len(names) && names[i] != current {
			pick(names[i])
		}
	})
	w.top.InsertChildAfter(dd, w.status)
	w.picker = dd
}

// keyView is one key: its name at the top, what it does below.
func (w *Window) keyView(k layout.Key) *keyView {
	kv := &keyView{code: k.Code, btn: gtk.NewButton()}
	kv.btn.AddCSSClass("kc-key")
	width, height := int(k.W*unit)-gap, int(k.H*unit)-gap
	kv.btn.SetSizeRequest(width, height)
	box := gtk.NewBox(gtk.OrientationVertical, 1)
	kv.cap = gtk.NewLabel(keys.Label[k.Code])
	kv.cap.AddCSSClass("kc-cap")
	kv.cap.SetXAlign(0)
	kv.what = gtk.NewLabel("")
	kv.what.AddCSSClass("kc-what")
	kv.what.SetXAlign(0)
	kv.what.SetYAlign(0)
	kv.what.SetWrap(true)
	kv.what.SetWrapMode(pango.WrapWordChar) // in a word only when it alone is too long
	noHyphens := pango.NewAttrList()
	noHyphens.Insert(pango.NewAttrInsertHyphens(false))
	kv.what.SetAttributes(noHyphens)
	kv.what.SetEllipsize(pango.EllipsizeEnd)
	// Fixed gives a key its natural size: the labels take exactly the room
	// inside the key (its width less padding and border), wrap in it, and cut
	// what does not fit with an ellipsis, so no description widens its key.
	inner := width - 10 // padding 4 + 4, border 1 + 1
	for _, l := range []*gtk.Label{kv.cap, kv.what} {
		l.SetSizeRequest(inner, -1)
		l.SetMaxWidthChars(1)
	}
	kv.cap.SetEllipsize(pango.EllipsizeEnd)
	kv.what.SetLines(max(1, (height-20)/11)) // under the name, lines of about 11 px
	kv.btn.SetOverflow(gtk.OverflowHidden)
	box.Append(kv.cap)
	box.Append(kv.what)
	kv.btn.SetChild(box)

	code := k.Code
	// Keys never take the focus (a key pressed shows itself, no moving between
	// them); clicking one leaves the search, as if the keyboard were clicked.
	kv.btn.SetFocusable(false)
	kv.btn.SetFocusOnClick(false)
	kv.btn.ConnectClicked(func() {
		w.board.GrabFocus()
		w.Select(code)
	})
	motion := gtk.NewEventControllerMotion()
	motion.ConnectEnter(func(_, _ float64) { w.hover(code) })
	motion.ConnectLeave(func() { w.hover(0) })
	kv.btn.AddController(motion)
	return kv
}

// inSubmaps are the keyboard binds of submaps: no layer shown is a submap, so
// they are listed apart rather than left out.
func inSubmaps(m *model.Model) []*model.Entry {
	var out []*model.Entry
	for _, e := range m.Entries {
		if e.Submap != "" && !e.Mouse && e.Code != 0 {
			out = append(out, e)
		}
	}
	return out
}

// strip lists binds that have no key drawn, under a heading; none: nothing.
func (w *Window) strip(title string, es []*model.Entry) *gtk.Box {
	box := gtk.NewBox(gtk.OrientationVertical, 4)
	if len(es) == 0 {
		box.SetVisible(false)
		return box
	}
	box.AddCSSClass("kc-strip")
	h := gtk.NewLabel(title)
	h.AddCSSClass("kc-heading")
	h.SetXAlign(0)
	box.Append(h)
	flow := gtk.NewFlowBox()
	flow.SetSelectionMode(gtk.SelectionNone)
	flow.SetMaxChildrenPerLine(4)
	flow.SetColumnSpacing(16)
	for _, e := range es {
		text := e.Combo() + "  " + e.Label()
		if e.Submap != "" {
			text = e.Submap + ": " + text
		}
		lbl := gtk.NewLabel(text)
		lbl.SetXAlign(0)
		lbl.AddCSSClass("kc-strip-item")
		child := gtk.NewFlowBoxChild()
		child.SetChild(lbl)
		child.SetFocusable(false)
		flow.Insert(child, -1)
		w.other = append(w.other, &stripItem{e: e, child: child, strip: box})
	}
	box.Append(flow)
	return box
}

// heldMods are the modifiers of the keys held.
func (w *Window) heldMods() uint32 {
	var m uint32
	for _, mod := range w.held {
		m |= mod
	}
	return m
}

// Layer is the layer shown: the modifiers held, else SUPER's.
func (w *Window) Layer() model.Layer {
	if m := w.heldMods(); m != 0 {
		return model.Layer{Mods: m}
	}
	return model.Layer{Mods: w.mods}
}

// modOf is the modifier a key is, or 0, as xkb maps them: Meta is Alt's (Mod1),
// and AltGr (ISO_Level3_Shift) is none of the four.
func modOf(keyval uint) uint32 {
	switch keyval {
	case gdk.KEY_Super_L, gdk.KEY_Super_R:
		return hypr.Super
	case gdk.KEY_Shift_L, gdk.KEY_Shift_R:
		return hypr.Shift
	case gdk.KEY_Control_L, gdk.KEY_Control_R:
		return hypr.Ctrl
	case gdk.KEY_Alt_L, gdk.KEY_Alt_R, gdk.KEY_Meta_L, gdk.KEY_Meta_R:
		return hypr.Alt
	}
	return 0
}

// masks are GDK's modifier states for the modifiers keycap shows. AltGr is
// Mod5, not ALT, so it is not among them.
var masks = []struct {
	gdk gdk.ModifierType
	mod uint32
}{
	{gdk.SuperMask, hypr.Super}, {gdk.ShiftMask, hypr.Shift},
	{gdk.ControlMask, hypr.Ctrl}, {gdk.AltMask, hypr.Alt},
}

// heldElsewhere keys a modifier GDK says is held whose press keycap never saw:
// held when keycap got the keyboard (SUPER kept down from SUPER+F1).
const heldElsewhere = 1 << 16

// Sync makes the modifiers held what GDK says they are, as a key event comes
// (the state from before it): one held since before keycap had the keyboard is
// added, one let go of unseen (its release went elsewhere) is dropped.
func (w *Window) Sync(state gdk.ModifierType) {
	changed := false
	for _, m := range masks {
		on := state&m.gdk != 0
		has := false
		for k, held := range w.held {
			if held != m.mod {
				continue
			}
			if !on {
				delete(w.held, k)
				changed = true
			}
			has = true
		}
		if on && !has {
			w.held[heldElsewhere+uint(m.mod)] = m.mod
			changed = true
		}
	}
	if changed {
		w.refresh()
	}
}

// Active is told when the window gains or loses the keyboard: keycap takes it
// from Hyprland's binds only while it has it. A key let go of in another window
// never comes back released here, so none is held after.
func (w *Window) Active(on bool) {
	if on {
		if w.Grab != nil {
			w.Grab.Enter()
		}
		return
	}
	if w.Grab != nil {
		w.Grab.Leave()
	}
	if len(w.held) > 0 || len(w.down) > 0 {
		clear(w.held)
		clear(w.down)
		w.refresh()
	}
}

// searchFocused says the search box was clicked into: keys type there.
func (w *Window) searchFocused() bool { return w.focusIn(w.search) }

// focusIn says the focus is in a widget, or in what it opened (a popover).
func (w *Window) focusIn(in gtk.Widgetter) bool {
	f := w.win.Focus()
	if f == nil || in == nil {
		return false
	}
	// The same widget (one GObject), or one inside it: the entry's text, as a rule.
	if coreglib.InternObject(f).Native() == coreglib.InternObject(in).Native() {
		return true
	}
	return gtk.BaseWidget(f).IsAncestor(in)
}

// Press handles a key pressed in the window. Every key is drawn pressed while
// held; a modifier shows its layer while held; a key pressed with SUPER, CTRL or
// ALT held shows what that combination does; Esc clears the search or closes.
// Anything else goes on (typing, to the search). Keys are told apart by
// keycode: both Shifts held, one let go, is still SHIFT.
func (w *Window) Press(keyval, keycode uint) bool {
	if w.picker != nil && w.focusIn(w.picker) {
		return false // the picker's list, open: its arrows, Enter and Esc
	}
	code := int(keycode) - 8 // XKB keycodes are evdev's + 8
	if _, drawn := w.keys[code]; drawn {
		w.down[code] = true
	}
	if m := modOf(keyval); m != 0 {
		w.held[keycode] = m
		w.refresh()
		return false
	}
	// Keys go to the search only once it is clicked into (CTRL+A and the like
	// too); SUPER or ALT held still shows the combination. Else a key pressed
	// shows what it does.
	typing := w.searchFocused() && w.heldMods()&(hypr.Super|hypr.Alt) == 0
	if _, drawn := w.keys[code]; drawn && !typing && keyval != gdk.KEY_Escape {
		w.selected = code
		w.hovered = 0 // the key pressed is shown, not the one pointed at
		w.refresh()
		return true
	}
	if keyval == gdk.KEY_Escape {
		// Esc clears the search, then leaves it, then closes keycap.
		if w.search.Text() != "" {
			w.search.SetText("")
			w.applySearch()
		} else if w.searchFocused() {
			w.board.GrabFocus() // keys show the keyboard again
		} else {
			w.win.Close()
		}
		return true
	}
	w.refresh()
	return false
}

// Release handles a key let go of.
func (w *Window) Release(keyval, keycode uint) {
	code := int(keycode) - 8
	_, held := w.held[keycode]
	m := modOf(keyval)
	_, before := w.held[heldElsewhere+uint(m)]
	if held || w.down[code] || m != 0 && before {
		delete(w.held, keycode)
		if m != 0 {
			delete(w.held, heldElsewhere+uint(m))
		}
		delete(w.down, code)
		w.refresh()
	}
}

// Select pins a key's details; selecting it again unpins them.
func (w *Window) Select(code int) {
	if w.selected == code {
		w.selected = 0
	} else {
		w.selected = code
	}
	w.refresh()
}

func (w *Window) hover(code int) {
	if w.hovered != code {
		w.hovered = code
		w.showDetails()
	}
}

// applySearch marks what the search finds.
func (w *Window) applySearch() {
	w.q = w.search.Text()
	// Binds on keys not drawn (the media keys: their icons are on the keys)
	// are not shown, so not found either.
	w.query = slices.DeleteFunc(w.m.Search(w.q), func(e *model.Entry) bool {
		return !e.Mouse && e.Submap == "" && !(e.Code != 0 && w.l.Has(e.Code))
	})
	w.matching = map[*model.Entry]bool{}
	for _, e := range w.query {
		w.matching[e] = true
	}
	w.refresh()
}

// searching says whether a search is shown: the one last run, not the text
// typed since (search-changed comes a moment after the typing).
func (w *Window) searching() bool { return strings.TrimSpace(w.q) != "" }

// refresh draws the layer shown: keys, status, the strips, details.
func (w *Window) refresh() {
	layer := w.Layer()
	lit := map[int]bool{}
	for mask, codes := range modKeys {
		if layer.Mods&mask != 0 {
			for _, c := range codes {
				lit[c] = true
			}
		}
	}
	bound, here := 0, 0
	for _, code := range w.order {
		kv := w.keys[code]
		es := w.m.On(layer, code)
		for _, c := range []string{"kc-bound", "kc-shared", "kc-mod", "kc-match", "kc-dim", "kc-selected", "kc-reach", "kc-down"} {
			kv.btn.RemoveCSSClass(c)
		}
		text, tip := "", ""
		if len(es) > 0 {
			bound++
			kv.btn.AddCSSClass("kc-bound")
			text = es[0].Label()
			if len(es) > 1 {
				text = fmt.Sprintf("%s (+%d)", text, len(es)-1)
			}
			var lines []string
			for _, e := range es {
				lines = append(lines, e.Combo()+": "+e.Label())
				if w.m.Shared(e) {
					kv.btn.AddCSSClass("kc-shared")
				}
			}
			tip = strings.Join(lines, "\n")
		}
		if lit[code] {
			kv.btn.AddCSSClass("kc-mod")
		}
		if w.searching() {
			hit := false
			for _, e := range es {
				if w.matching[e] {
					hit = true
					here++ // binds, as the search counts them
				}
			}
			if hit {
				kv.btn.AddCSSClass("kc-match")
			} else {
				kv.btn.AddCSSClass("kc-dim")
			}
		}
		if !w.searching() && w.heldMods() != 0 && !lit[code] {
			// Held: what can be pressed with it stands out, the rest steps back.
			if len(es) > 0 {
				kv.btn.AddCSSClass("kc-reach")
			} else {
				kv.btn.AddCSSClass("kc-dim")
			}
		}
		if code == w.selected {
			kv.btn.AddCSSClass("kc-selected")
		}
		if w.down[code] {
			kv.btn.AddCSSClass("kc-down")
		}
		kv.what.SetText(text)
		kv.btn.SetTooltipText(tip)
	}
	// What the search does not find is hidden, and so is a strip left empty.
	shown := map[*gtk.Box]bool{}
	for _, it := range w.other {
		v := !w.searching() || w.matching[it.e]
		it.child.SetVisible(v)
		shown[it.strip] = shown[it.strip] || v
	}
	for _, it := range w.other {
		it.strip.SetVisible(shown[it.strip])
	}

	name := layer.String()
	status := fmt.Sprintf("%s · %d %s bound", name, bound, plural(bound, "key", "keys"))
	if w.heldMods() != 0 {
		status = fmt.Sprintf("%s held · %d %s go with it: press one to see it", name, bound, plural(bound, "key", "keys"))
	}
	if w.searching() {
		status = fmt.Sprintf("%s · %d found, %d on this layer", name, len(w.query), here)
		if len(w.query) > here {
			status += " (" + w.elsewhere() + ")"
		}
	}
	w.status.SetText(status)
	w.showDetails()
}

// elsewhere says on which other layers the search found binds: "SUPER + SHIFT 3, …".
func (w *Window) elsewhere() string {
	count := map[model.Layer]int{}
	for _, e := range w.query {
		if !e.Mouse && e.Code != 0 && w.l.Has(e.Code) && e.Layer != w.Layer() {
			count[e.Layer]++
		}
	}
	var parts []string
	for _, lc := range w.m.Layers(w.l.Has) {
		if n := count[lc.Layer]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", lc.Layer, n))
		}
	}
	if len(parts) == 0 {
		return "the rest listed below"
	}
	return strings.Join(parts, ", ")
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// showDetails fills the details of the key hovered, else the one selected.
func (w *Window) showDetails() {
	for c := w.details.FirstChild(); c != nil; c = w.details.FirstChild() {
		w.details.Remove(c)
	}
	code := w.hovered
	if code == 0 {
		code = w.selected
	}
	if code == 0 {
		hint := gtk.NewLabel("Press a key, or point at one, to see what it does. Hold SUPER, SHIFT, CTRL or ALT to see that layer. Click the search box to search.")
		hint.AddCSSClass("kc-hint")
		hint.SetXAlign(0)
		hint.SetWrap(true)
		w.details.Append(hint)
		return
	}
	layer := w.Layer()
	title := keys.Label[code]
	if m := model.Mods(layer.Mods); m != "" {
		title = m + " + " + title
	}
	head := gtk.NewLabel(title)
	head.AddCSSClass("kc-title")
	head.SetXAlign(0)
	w.details.Append(head)
	es := w.m.On(layer, code)
	if len(es) == 0 {
		free := gtk.NewLabel("Nothing bound: free.")
		free.AddCSSClass("kc-hint")
		free.SetXAlign(0)
		w.details.Append(free)
	}
	for _, e := range es {
		w.details.Append(w.entryRow(e))
	}
	var other []*model.Entry
	for _, e := range w.m.Everywhere(code) {
		if e.Layer != layer {
			other = append(other, e)
		}
	}
	if len(other) > 0 {
		h := gtk.NewLabel("The same key in other layers")
		h.AddCSSClass("kc-heading")
		h.SetXAlign(0)
		w.details.Append(h)
		for _, e := range other {
			l := gtk.NewLabel(e.Combo() + "  " + e.Label())
			l.SetXAlign(0)
			l.AddCSSClass("kc-other")
			w.details.Append(l)
		}
	}
}

// entryRow is one bind in the details: what it does, then how.
func (w *Window) entryRow(e *model.Entry) *gtk.Box {
	box := gtk.NewBox(gtk.OrientationVertical, 0)
	what := gtk.NewLabel(e.Label())
	what.AddCSSClass("kc-what-big")
	what.SetXAlign(0)
	what.SetWrap(true)
	box.Append(what)
	var how []string
	if e.Description != "" && e.Dispatcher != "" {
		d := e.Dispatcher
		if name, ok := strings.CutPrefix(d, "HL.Dispatcher("); ok {
			d = strings.TrimSuffix(name, ")")
		} else if e.Arg != "" {
			d += " " + e.Arg
		}
		how = append(how, d)
	}
	for _, f := range []struct {
		on   bool
		name string
	}{{e.Locked, "also when locked"}, {e.Repeat, "repeats while held"}, {e.Release, "on release"}, {e.LongPress, "on a long press"}, {e.NonConsuming, "the key goes on to the window too"}} {
		if f.on {
			how = append(how, f.name)
		}
	}
	if w.m.Shared(e) {
		how = append(how, "⚠ another bind is on the same combination: one press sets off both")
	}
	if len(how) > 0 {
		l := gtk.NewLabel(strings.Join(how, " · "))
		l.AddCSSClass("kc-how")
		l.SetXAlign(0)
		l.SetWrap(true)
		box.Append(l)
	}
	return box
}
