// Package layout is where the keys of a keyboard are: rows of keys, read from a
// small text format (see layouts/ansi-104.toml), in units of one key's width.
package layout

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/TheKrewApp/keycap/internal/keys"
	"github.com/pelletier/go-toml/v2"
)

// Key is one key: its evdev code and where it is, in key units.
type Key struct {
	Code       int
	X, Y, W, H float64
}

// Layout is a whole keyboard.
type Layout struct {
	Name string
	Keys []Key
	W, H float64 // the size of it all
	at   map[int]int
}

// Has says whether the keyboard has the key.
func (l *Layout) Has(code int) bool {
	_, ok := l.at[code]
	return ok
}

//go:embed layouts/*.toml
var builtin embed.FS

// sizes orders the layouts from the biggest keyboard down.
var sizes = []string{"105", "104", "tkl", "75", "65", "60"}

// Names are the layouts built in: ISO first, then ANSI, each from the full
// keyboard down to 60%.
func Names() []string {
	ents, _ := fs.ReadDir(builtin, "layouts")
	var out []string
	for _, e := range ents {
		out = append(out, strings.TrimSuffix(e.Name(), ".toml"))
	}
	rank := func(n string) (int, int) {
		family, size, _ := strings.Cut(n, "-")
		f := 2
		switch family {
		case "iso":
			f = 0
		case "ansi":
			f = 1
		}
		r := slices.Index(sizes, size)
		if r < 0 {
			r = len(sizes)
		}
		return f, r
	}
	sort.SliceStable(out, func(i, j int) bool {
		fi, ri := rank(out[i])
		fj, rj := rank(out[j])
		if fi != fj {
			return fi < fj
		}
		if ri != rj {
			return ri < rj
		}
		return out[i] < out[j]
	})
	return out
}

// Has says a layout of that name is built in.
func Has(name string) bool { return slices.Contains(Names(), name) }

// Builtin is a layout built in, by name ("ansi-104").
func Builtin(name string) (*Layout, error) {
	data, err := builtin.ReadFile("layouts/" + name + ".toml")
	if err != nil || strings.ContainsAny(name, "/.") {
		return nil, fmt.Errorf("no layout %q (there are: %s)", name, strings.Join(Names(), ", "))
	}
	l, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("layout %s: %w", name, err)
	}
	return l, nil
}

// Parse reads a layout file.
func Parse(data []byte) (*Layout, error) {
	var f struct {
		Name string   `toml:"name"`
		Rows []string `toml:"rows"`
	}
	dec := toml.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		var unknown *toml.StrictMissingError
		if errors.As(err, &unknown) {
			var names []string
			for _, e := range unknown.Errors {
				names = append(names, strings.Join(e.Key(), "."))
			}
			return nil, fmt.Errorf("unknown setting %s (a layout has name and rows)", strings.Join(names, ", "))
		}
		return nil, err
	}
	l := &Layout{Name: f.Name, at: map[int]int{}}
	y := 0.0
	for r, row := range f.Rows {
		if strings.TrimSpace(row) == "" {
			y += 0.5
			continue
		}
		x := 0.0
		for _, tok := range strings.Fields(row) {
			if gap, ok := strings.CutPrefix(tok, "_"); ok {
				w, err := size(gap)
				if err != nil {
					return nil, fmt.Errorf("row %d: %q: %w", r+1, tok, err)
				}
				x += w
				continue
			}
			k, err := key(tok)
			if err != nil {
				return nil, fmt.Errorf("row %d: %w", r+1, err)
			}
			if _, dup := l.at[k.Code]; dup {
				return nil, fmt.Errorf("row %d: %q: that key is already on the keyboard", r+1, tok)
			}
			k.X, k.Y = x, y
			x += k.W
			l.at[k.Code] = len(l.Keys)
			l.Keys = append(l.Keys, k)
			l.W = math.Max(l.W, x)
			l.H = math.Max(l.H, y+k.H)
		}
		y++
	}
	if len(l.Keys) == 0 {
		return nil, fmt.Errorf("no keys")
	}
	if err := l.overlaps(); err != nil {
		return nil, err
	}
	return l, nil
}

// key reads NAME, #N, NAME:W or NAME:WxH.
func key(tok string) (Key, error) {
	name, dims, _ := strings.Cut(tok, ":")
	k := Key{W: 1, H: 1}
	if n, ok := strings.CutPrefix(name, "#"); ok {
		code, err := strconv.Atoi(n)
		if err != nil || code <= 0 || code > 0x2ff {
			return k, fmt.Errorf("%q: not a key code", tok)
		}
		k.Code = code
	} else {
		code, ok := keys.Code(name, 0)
		if !ok {
			return k, fmt.Errorf("%q: no key types %s on a US layout (write #N for its evdev code)", tok, name)
		}
		k.Code = code
	}
	if dims != "" {
		w, h, tall := strings.Cut(dims, "x")
		var err error
		if k.W, err = size(w); err != nil {
			return k, fmt.Errorf("%q: %w", tok, err)
		}
		if tall {
			if k.H, err = size(h); err != nil {
				return k, fmt.Errorf("%q: %w", tok, err)
			}
		}
	}
	return k, nil
}

func size(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 || v > 30 || math.IsNaN(v) {
		return 0, fmt.Errorf("%q is not a size (a number of key units, above 0)", s)
	}
	return v, nil
}

// overlaps says which two keys cover the same place: a tall key reaching into
// the next row needs a gap there.
func (l *Layout) overlaps() error {
	const e = 1e-9
	for i, a := range l.Keys {
		for _, b := range l.Keys[i+1:] {
			if a.X < b.X+b.W-e && b.X < a.X+a.W-e && a.Y < b.Y+b.H-e && b.Y < a.Y+a.H-e {
				return fmt.Errorf("keys %s and %s overlap", name(a.Code), name(b.Code))
			}
		}
	}
	return nil
}

func name(code int) string {
	if l := keys.Label[code]; l != "" {
		return fmt.Sprintf("%s (#%d)", l, code)
	}
	return fmt.Sprintf("#%d", code)
}
