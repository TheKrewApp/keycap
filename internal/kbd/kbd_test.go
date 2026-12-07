package kbd

import (
	"math/big"
	"os"
	"path/filepath"
	"testing"
)

func kb(name string, codes ...int) Keyboard {
	k := Keyboard{Name: name, keys: new(big.Int)}
	for _, c := range codes {
		k.keys.SetBit(k.keys, c, 1)
	}
	return k
}

// The keys of a main block: letters, digits, Esc, Space and the rest.
func main(codes ...int) []int {
	var out []int
	for c := 1; c <= 58; c++ {
		out = append(out, c)
	}
	return append(out, codes...)
}

var (
	fkeys = []int{59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 87, 88}
	nav   = []int{110, 102, 104, 111, 107, 109, 103, 105, 106, 108} // Ins Home PgUp Del End PgDn, arrows
)

func TestParse(t *testing.T) {
	data, err := os.ReadFile("../../testdata/input-devices")
	if err != nil {
		t.Fatal(err)
	}
	kbs := Parse(string(data))
	if len(kbs) != 1 || kbs[0].Name != "AT Translated Set 2 keyboard" {
		t.Fatalf("keyboards %v", kbs)
	}
	// A laptop's keyboard says it has a numpad, ISO key and all.
	if !kbs[0].Has(79) || !kbs[0].Has(86) || kbs[0].Has(240) {
		t.Fatal("bits read wrong")
	}
	if g := Guess(kbs); g != "" {
		t.Fatalf("guessed %q from a keyboard saying it has everything", g)
	}
	virtual := "N: Name=\"keyd virtual keyboard\"\nB: KEY=" + kbs[0].keys.Text(16) + "\n"
	if len(Parse(virtual)) != 0 {
		t.Fatal("a virtual keyboard counted")
	}
}

func TestGuess(t *testing.T) {
	both := append(append([]int{}, fkeys...), nav...)
	for _, c := range []struct {
		k    Keyboard
		want string
	}{
		{kb("tkl", main(append(both, 70, 119)...)...), "ansi-tkl"},
		{kb("tkl iso", main(append(both, 70, 119, 86)...)...), "iso-tkl"},
		{kb("75", main(both...)...), "ansi-75"},
		{kb("65", main(nav...)...), "ansi-65"},
		{kb("60 iso", main(86)...), "iso-60"},
		{kb("full", main(append(both, keypad...)...)...), ""},
	} {
		if g := Guess([]Keyboard{c.k}); g != c.want {
			t.Errorf("%s: guessed %q, want %q", c.k.Name, g, c.want)
		}
	}
	if g := Guess([]Keyboard{kb("a", main()...), kb("b", main()...)}); g != "" {
		t.Errorf("two keyboards: guessed %q", g)
	}
}

func TestPicks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keycap", "keyboards.toml")
	p, err := Load(path)
	if err != nil || len(p.Layouts) != 0 {
		t.Fatal(p, err)
	}
	laptop := []Keyboard{kb("AT Translated Set 2 keyboard", main()...)}
	docked := []Keyboard{kb("Keychron K2", main()...), laptop[0]}
	if ID(docked) != "AT Translated Set 2 keyboard + Keychron K2" {
		t.Fatalf("id %q", ID(docked))
	}
	if err := p.Save(ID(laptop), "iso-tkl"); err != nil {
		t.Fatal(err)
	}
	if err := p.Save(ID(docked), "ansi-75"); err != nil {
		t.Fatal(err)
	}
	p, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	all := func(string) bool { return true }
	if l := Choose("", p, laptop, "iso-105", all); l != "iso-tkl" {
		t.Fatalf("laptop: %q", l)
	}
	if l := Choose("", p, docked, "iso-105", all); l != "ansi-75" {
		t.Fatalf("docked: %q", l)
	}
	if l := Choose("iso-60", p, laptop, "iso-105", all); l != "iso-60" {
		t.Fatalf("--layout not first: %q", l)
	}
	none := func(string) bool { return false }
	if l := Choose("", p, laptop, "iso-105", none); l != "iso-105" {
		t.Fatalf("a pick of a layout gone: %q", l)
	}
	if err := os.WriteFile(path, []byte("layouts = 3"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err = Load(path)
	if err == nil || p == nil || len(p.Layouts) != 0 {
		t.Fatal("a broken file read, or gave no picks to write anew")
	}
	if err := p.Save(ID(laptop), "iso-65"); err != nil {
		t.Fatal(err)
	}
	if p, err = Load(path); err != nil || p.Layouts[ID(laptop)] != "iso-65" {
		t.Fatal("not written anew", err)
	}
}

// A YubiKey or a mouse plugged in as well: the laptop's pick holds. A docked
// keyboard's pick (more of those present) wins over it.
func TestPickOfTheMost(t *testing.T) {
	p, _ := Load(filepath.Join(t.TempDir(), "k.toml"))
	all := func(string) bool { return true }
	p.Layouts = map[string]string{"AT": "iso-tkl", "AT + K2": "ansi-75"}
	full := main(append(append(append([]int{}, fkeys...), nav...), keypad...)...) // says it has all: no guess
	at, k2, other := kb("AT", full...), kb("K2", full...), kb("Some keypad", full...)
	for _, c := range []struct {
		kbs  []Keyboard
		want string
	}{
		{[]Keyboard{at, other}, "iso-tkl"},
		{[]Keyboard{at, k2, other}, "ansi-75"},
		{[]Keyboard{k2}, "iso-105"},
	} {
		if l := Choose("", p, c.kbs, "iso-105", all); l != c.want {
			t.Errorf("%s: %q, want %q", ID(c.kbs), l, c.want)
		}
	}
	if (Keyboard{}).Has(30) {
		t.Fatal("a keyboard of nothing has A")
	}
	if len(Parse("N: Name=\"Razer Mouse Keyboard\"\nB: KEY="+at.keys.Text(16)+"\n")) != 0 {
		t.Fatal("a mouse's keyboard part counted")
	}
}
