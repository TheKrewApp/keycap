// Package model sorts Hyprland's binds the way keycap shows them: by layer (a
// submap and a combination of SUPER, SHIFT, CTRL and ALT), and in a layer by key.
package model

import (
	"math/bits"
	"sort"
	"strings"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/keys"
)

// Other are the modifiers besides the four of a layer, named in a combination.
var Other = []struct {
	Mask uint32
	Name string
}{{hypr.Caps, "CAPS"}, {hypr.Mod2, "MOD2"}, {hypr.Mod3, "MOD3"}, {hypr.Mod5, "MOD5"}}

// Shown are the modifiers that make a layer, in the order they are named.
var Shown = []struct {
	Mask uint32
	Name string
}{{hypr.Super, "SUPER"}, {hypr.Shift, "SHIFT"}, {hypr.Ctrl, "CTRL"}, {hypr.Alt, "ALT"}}

const shownMask = hypr.Super | hypr.Shift | hypr.Ctrl | hypr.Alt

// Layer is what has to be held for a bind: its submap ("" for none) and modifiers.
type Layer struct {
	Submap string
	Mods   uint32 // of SUPER, SHIFT, CTRL and ALT only
}

// Mods names a set of modifiers: "SUPER + SHIFT", or "" for none.
func Mods(m uint32) string {
	var names []string
	for _, s := range Shown {
		if m&s.Mask != 0 {
			names = append(names, s.Name)
		}
	}
	return strings.Join(names, " + ")
}

// String is "SUPER + SHIFT", "no modifier", or with its submap, "resize: SUPER".
func (l Layer) String() string {
	s := Mods(l.Mods)
	if s == "" {
		s = "no modifier"
	}
	if l.Submap != "" {
		s = l.Submap + ": " + s
	}
	return s
}

// Entry is one bind, with the key it is on.
type Entry struct {
	hypr.Bind
	Layer Layer
	Code  int    // the evdev key; 0 when not known (a mouse button, an unknown keysym)
	Extra uint32 // modifier bits besides the four of a layer (Caps, Mod2, Mod3, Mod5)
	Mouse bool   // a mouse button or the wheel
}

// Label is what the bind does: its description, else its dispatcher.
func (e *Entry) Label() string {
	if d := strings.TrimSpace(e.Description); d != "" {
		return d
	}
	if name, ok := strings.CutPrefix(e.Dispatcher, "HL.Dispatcher("); ok {
		// A Lua bind: its arg is an id, not the command.
		return strings.TrimSuffix(name, ")")
	}
	return strings.TrimSpace(e.Dispatcher + " " + e.Arg)
}

// Combo is the whole key combination, as a person writes it: "SUPER + SHIFT + W".
func (e *Entry) Combo() string {
	key := e.Key
	if e.Code != 0 && !e.Mouse && keys.Names(e.Code) {
		key = keys.Label[e.Code]
	}
	if e.CatchAll {
		key = "any key"
	}
	if name, ok := wheel[strings.ToLower(e.Key)]; ok {
		key = name
	} else if name, ok := buttons[strings.ToLower(e.Key)]; ok {
		if e.Bind.Mouse {
			key = name + " drag" // bindm: held and moved
		} else {
			key = name + " click"
		}
	}
	var parts []string
	if m := Mods(e.Layer.Mods); m != "" {
		parts = append(parts, m)
	}
	for _, o := range Other {
		if e.Extra&o.Mask != 0 {
			parts = append(parts, o.Name)
		}
	}
	return strings.Join(append(parts, key), " + ")
}

// buttons and wheel are the mouse as a person says it.
var (
	buttons = map[string]string{"mouse:272": "left", "mouse:273": "right", "mouse:274": "middle", "mouse:275": "back", "mouse:276": "forward"}
	wheel   = map[string]string{"mouse_down": "wheel down", "mouse_up": "wheel up", "mouse_left": "wheel left", "mouse_right": "wheel right"}
)

// Model is a set of binds sorted for showing.
type Model struct {
	Entries []*Entry
	on      map[Layer]map[int][]*Entry
}

// Build sorts binds for a keyboard that has the keys has says (nil: any): a
// keysym some keys type goes on the first of them the keyboard has.
func Build(binds []hypr.Bind, has func(code int) bool) *Model {
	m := &Model{on: map[Layer]map[int][]*Entry{}}
	for _, b := range binds {
		e := &Entry{Bind: b, Layer: Layer{Submap: b.Submap, Mods: b.Modmask & shownMask}, Extra: b.Modmask &^ shownMask}
		e.Mouse = b.Mouse || keys.Mouse(b.Key)
		if !e.Mouse && !b.CatchAll {
			codes := keys.Codes(b.Key, b.Keycode)
			for _, c := range codes {
				if has == nil || has(c) {
					e.Code = c
					break
				}
			}
			if e.Code == 0 && len(codes) > 0 {
				e.Code = codes[0] // not on this keyboard: it goes in Unplaced
			}
		}
		m.Entries = append(m.Entries, e)
		if e.Code != 0 {
			if m.on[e.Layer] == nil {
				m.on[e.Layer] = map[int][]*Entry{}
			}
			m.on[e.Layer][e.Code] = append(m.on[e.Layer][e.Code], e)
		}
	}
	return m
}

// On are the binds on a key in a layer.
func (m *Model) On(l Layer, code int) []*Entry { return m.on[l][code] }

// Everywhere are the binds on a key in every layer, in layer order.
func (m *Model) Everywhere(code int) []*Entry {
	var out []*Entry
	for _, lc := range m.Layers(nil) {
		out = append(out, m.on[lc.Layer][code]...)
	}
	return out
}

// LayerCount is a layer and how many of its keys are bound, of those drawn.
type LayerCount struct {
	Layer
	Keys int
}

// Layers are the layers that have keys bound: no submap first, and within a
// submap fewer modifiers first (none, SUPER, SHIFT, …, SUPER + SHIFT, …). Keys
// counts those the keyboard has (has; nil counts all); a layer whose keys are
// all elsewhere is still a layer, with 0.
func (m *Model) Layers(has func(code int) bool) []LayerCount {
	var out []LayerCount
	for l, ks := range m.on {
		n := 0
		for code := range ks {
			if has == nil || has(code) {
				n++
			}
		}
		out = append(out, LayerCount{l, n})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Layer, out[j].Layer
		if a.Submap != b.Submap {
			return a.Submap < b.Submap // "" first
		}
		if na, nb := bits.OnesCount32(a.Mods), bits.OnesCount32(b.Mods); na != nb {
			return na < nb
		}
		return order(a.Mods) < order(b.Mods)
	})
	return out
}

// order ranks a set of modifiers by the order they are named in: SUPER before SHIFT.
func order(m uint32) int {
	r := 0
	for i, s := range Shown {
		if m&s.Mask != 0 {
			r += 1 << (len(Shown) - 1 - i)
		}
	}
	return -r
}

// Shared says whether another bind is on the same key in the same layer with
// the same other modifiers, both on press or both on release: one key press
// then sets off both.
func (m *Model) Shared(e *Entry) bool {
	for _, o := range m.on[e.Layer][e.Code] {
		if o != e && o.Release == e.Release && o.Extra == e.Extra {
			return true
		}
	}
	return false
}

// Mouse are the binds on mouse buttons and the wheel.
func (m *Model) Mouse() []*Entry {
	var out []*Entry
	for _, e := range m.Entries {
		if e.Mouse {
			out = append(out, e)
		}
	}
	return out
}

// Unplaced are the keyboard binds whose key has no place on the keyboard drawn
// (has says which keys it has): an unknown keysym, a key it lacks, a catch-all.
func (m *Model) Unplaced(has func(code int) bool) []*Entry {
	var out []*Entry
	for _, e := range m.Entries {
		if !e.Mouse && (e.Code == 0 || !has(e.Code)) {
			out = append(out, e)
		}
	}
	return out
}

// Search are the binds every word of q is found in: what it does, its keys
// ("super", "w"), dispatcher and arg, and submap. Case is ignored. A Lua bind's
// arg is an id, not the command, and is not searched.
func (m *Model) Search(q string) []*Entry {
	words := strings.Fields(strings.ToLower(q))
	if len(words) == 0 {
		return nil
	}
	var out []*Entry
	for _, e := range m.Entries {
		arg := e.Arg
		if strings.HasPrefix(e.Dispatcher, "HL.Dispatcher(") {
			arg = ""
		}
		hay := strings.ToLower(strings.Join([]string{e.Label(), e.Description, e.Combo(), e.Key, e.Dispatcher, arg, e.Submap}, " "))
		hit := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				hit = false
				break
			}
		}
		if hit {
			out = append(out, e)
		}
	}
	return out
}
