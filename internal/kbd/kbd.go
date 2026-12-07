// Package kbd finds the keyboards plugged in and which layout to draw for them:
// the one picked last for the same keyboards, else a guess from the keys a
// keyboard says it has, which only a keyboard reporting fewer than all is
// trusted for (a laptop's says it has them all, numpad and all).
package kbd

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// Keyboard is an input device that types: it has the letters and a space bar.
type Keyboard struct {
	Name string
	keys *big.Int // the KEY bitmap the kernel gives, by evdev code
}

// Has says the keyboard says it has the key (an evdev code).
func (k Keyboard) Has(code int) bool { return k.keys != nil && k.keys.Bit(code) == 1 }

// notKeyboards are names of devices that report letters without being what
// one types on: a mouse's keyboard part, a security key typing its codes.
var notKeyboards = []string{"virtual", "mouse", "yubikey", "receiver"}

// Parse reads /proc/bus/input/devices: the keyboards in it, by name. A virtual
// one (an input method's, a remapper's) is left out: no keys of its own.
func Parse(text string) []Keyboard {
	var out []Keyboard
	for _, block := range strings.Split(strings.TrimSpace(text), "\n\n") {
		var name, bits string
		for _, line := range strings.Split(block, "\n") {
			if v, ok := strings.CutPrefix(line, "N: Name="); ok {
				name = strings.Trim(v, `"`)
			}
			if v, ok := strings.CutPrefix(line, "B: KEY="); ok {
				bits = v
			}
		}
		lower := strings.ToLower(name)
		if name == "" || bits == "" || slices.ContainsFunc(notKeyboards, func(n string) bool { return strings.Contains(lower, n) }) {
			continue
		}
		keys := new(big.Int)
		for _, word := range strings.Fields(bits) { // most significant word first
			w, ok := new(big.Int).SetString(word, 16)
			if !ok {
				keys = nil
				break
			}
			keys.Lsh(keys, 64).Or(keys, w)
		}
		k := Keyboard{Name: name, keys: keys}
		if keys == nil || !k.Has(30) || !k.Has(44) || !k.Has(57) { // A, Z, Space
			continue
		}
		if !slices.ContainsFunc(out, func(o Keyboard) bool { return o.Name == name }) {
			out = append(out, k) // a keyboard often comes as several devices
		}
	}
	return out
}

// Find reads the keyboards plugged in now.
func Find() ([]Keyboard, error) {
	data, err := os.ReadFile("/proc/bus/input/devices")
	if err != nil {
		return nil, err
	}
	return Parse(string(data)), nil
}

// ID names a set of keyboards, for the layout picked for them: plugging one
// in is another set, and pulling it out again the first.
func ID(kbs []Keyboard) string {
	var names []string
	for _, k := range kbs {
		names = append(names, k.Name)
	}
	slices.Sort(names)
	return strings.Join(names, " + ")
}

// keypad keys: Num Lock, the digits, the operators, Enter and the point.
var keypad = []int{69, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 96, 98, 55}

// Guess is the layout for a set of keyboards from the keys they report, or ""
// when that says nothing, which is most of the time: a laptop's keyboard says
// it has every key there is, and a USB one every key its descriptor's range
// spans, numpad and all. One reporting no numpad is believed: a smaller keyboard.
// Of several keyboards it is not known which is used.
func Guess(kbs []Keyboard) string {
	if len(kbs) != 1 {
		return ""
	}
	k := kbs[0]
	family := "ansi"
	if k.Has(86) { // the key beside the left Shift
		family = "iso"
	}
	pad := 0
	for _, c := range keypad {
		if k.Has(c) {
			pad++
		}
	}
	switch {
	case pad > len(keypad)/2:
		return "" // a full keyboard, or one saying so
	case !k.Has(59): // F1
		if k.Has(103) { // Up
			return family + "-65"
		}
		return family + "-60"
	case k.Has(70) && k.Has(119): // Scroll Lock and Pause: a tenkeyless
		return family + "-tkl"
	default:
		return family + "-75"
	}
}

// Picks are the layouts picked, by keyboard set (ID): keycap's own file in
// $XDG_CONFIG_HOME (~/.config/keycap/keyboards.toml).
type Picks struct {
	Path    string
	Layouts map[string]string
}

// LoadPicks reads the picks; no file yet is none picked. A file that does not
// read gives its error and no picks, kept at the same place: the next pick
// writes it anew.
func LoadPicks() (*Picks, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(home, ".config")
	}
	return Load(filepath.Join(dir, "keycap", "keyboards.toml"))
}

// Load reads picks from a file.
func Load(path string) (*Picks, error) {
	p := &Picks{Path: path, Layouts: map[string]string{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Layouts map[string]string `toml:"layouts"`
	}
	if err := toml.Unmarshal(data, &f); err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	if f.Layouts != nil {
		p.Layouts = f.Layouts
	}
	return p, nil
}

// Save keeps a pick: written whole to a file beside, then put in place, so a
// crash never leaves half a file.
func (p *Picks) Save(id, layout string) error {
	layouts := maps.Clone(p.Layouts)
	layouts[id] = layout
	var buf bytes.Buffer
	buf.WriteString("# The keyboard keycap draws for each set of keyboards plugged in (its picker\n# writes this file).\n")
	data, err := toml.Marshal(struct {
		Layouts map[string]string `toml:"layouts"`
	}{layouts})
	if err != nil {
		return err
	}
	buf.Write(data)
	if err := os.MkdirAll(filepath.Dir(p.Path), 0o755); err != nil {
		return err
	}
	tmp := p.Path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p.Path); err != nil {
		return err
	}
	p.Layouts = layouts
	return nil
}

// pick is the layout picked for the keyboards present: for these very ones,
// else for the most of them picked together (the laptop's pick holds with a
// YubiKey or a mouse plugged in as well).
func (p *Picks) pick(kbs []Keyboard, has func(string) bool) string {
	if l := p.Layouts[ID(kbs)]; l != "" && has(l) {
		return l
	}
	present := map[string]bool{}
	for _, k := range kbs {
		present[k.Name] = true
	}
	best, most := "", 0
	for _, id := range slices.Sorted(maps.Keys(p.Layouts)) {
		names := strings.Split(id, " + ")
		if len(names) <= most || !has(p.Layouts[id]) {
			continue
		}
		if !slices.ContainsFunc(names, func(n string) bool { return !present[n] }) {
			best, most = p.Layouts[id], len(names)
		}
	}
	return best
}

// Choose is the layout to draw: given (--layout), else picked for these
// keyboards, else guessed, else the fallback.
func Choose(given string, picks *Picks, kbs []Keyboard, fallback string, has func(string) bool) string {
	if given != "" {
		return given
	}
	if picks != nil {
		if l := picks.pick(kbs, has); l != "" {
			return l
		}
	}
	if l := Guess(kbs); l != "" && has(l) {
		return l
	}
	return fallback
}
