// Package hypr asks Hyprland for its binds and keyboards over its request
// socket: the same answers as hyprctl binds -j and hyprctl devices -j. It only
// ever reads.
package hypr

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The modifier bits of a bind's modmask, as Hyprland numbers them.
const (
	Shift uint32 = 1 << iota
	Caps
	Ctrl
	Alt
	Mod2
	Mod3
	Super
	Mod5
)

// Bind is one entry of j/binds.
type Bind struct {
	Locked         bool   `json:"locked"`
	Mouse          bool   `json:"mouse"`
	Release        bool   `json:"release"`
	Repeat         bool   `json:"repeat"`
	LongPress      bool   `json:"longPress"`
	NonConsuming   bool   `json:"non_consuming"`
	Modmask        uint32 `json:"modmask"`
	Submap         string `json:"submap"`
	Key            string `json:"key"`     // a keysym name, any case ("Delete", "DELETE")
	Keycode        int    `json:"keycode"` // an XKB keycode (evdev + 8) for code:NN binds, else 0
	CatchAll       bool   `json:"catch_all"`
	HasDescription bool   `json:"has_description"`
	Description    string `json:"description"`
	Dispatcher     string `json:"dispatcher"`
	Arg            string `json:"arg"`
}

// Keyboard is one keyboard of j/devices.
type Keyboard struct {
	Name         string `json:"name"`
	Layout       string `json:"layout"`  // "us,cz"
	Variant      string `json:"variant"` // ",qwerty"
	ActiveKeymap string `json:"active_keymap"`
	ActiveIndex  int    `json:"active_layout_index"`
	Main         bool   `json:"main"`
}

// Client talks to one Hyprland instance.
type Client struct {
	Path    string        // the request socket, .socket.sock
	Timeout time.Duration // for a whole request; 0 means 3 s
}

// ErrNoHyprland is returned by Default outside a Hyprland session.
var ErrNoHyprland = errors.New("not in a Hyprland session (HYPRLAND_INSTANCE_SIGNATURE is not set)")

// Default is the client of the Hyprland this process runs under.
func Default() (*Client, error) {
	sig := os.Getenv("HYPRLAND_INSTANCE_SIGNATURE")
	if sig == "" || sig != filepath.Base(sig) || sig == "." || sig == ".." {
		return nil, ErrNoHyprland
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = fmt.Sprintf("/run/user/%d", os.Getuid()) // as hyprctl does without it
	}
	return &Client{Path: filepath.Join(dir, "hypr", sig, ".socket.sock")}, nil
}

// maxAnswer bounds what is read: a config with thousands of binds is a few MB.
const maxAnswer = 32 << 20

// Request sends one request and returns the whole answer.
func (c *Client) Request(req string) ([]byte, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	deadline := time.Now().Add(timeout) // for all of it: connecting, asking, reading
	conn, err := (&net.Dialer{Deadline: deadline}).Dial("unix", c.Path)
	if err != nil {
		return nil, fmt.Errorf("hyprland: %w", err)
	}
	defer conn.Close()
	conn.SetDeadline(deadline)
	if _, err := io.WriteString(conn, req); err != nil {
		return nil, fmt.Errorf("hyprland: %s: %w", req, err)
	}
	data, err := io.ReadAll(io.LimitReader(conn, maxAnswer+1))
	if err != nil {
		return nil, fmt.Errorf("hyprland: %s: %w", req, err)
	}
	if len(data) > maxAnswer {
		return nil, fmt.Errorf("hyprland: %s: the answer is over %d bytes", req, maxAnswer)
	}
	return data, nil
}

// decode reads a JSON answer, saying what Hyprland said when it is not JSON
// ("unknown request", an old Hyprland).
func decode(req string, data []byte, v any) error {
	if err := json.Unmarshal(data, v); err != nil {
		said := bytes.TrimSpace(data)
		if len(said) > 120 {
			said = append(said[:120:120], "…"...)
		}
		return fmt.Errorf("hyprland: %s: not the JSON expected (%v); it said %q", req, err, said)
	}
	return nil
}

// Binds are Hyprland's binds, as it has them now.
func (c *Client) Binds() ([]Bind, error) {
	data, err := c.Request("j/binds")
	if err != nil {
		return nil, err
	}
	return ParseBinds(data)
}

// ParseBinds reads the answer to j/binds.
func ParseBinds(data []byte) ([]Bind, error) {
	var binds []Bind
	if err := decode("j/binds", data, &binds); err != nil {
		return nil, err
	}
	return binds, nil
}

// Keyboards are the keyboards Hyprland knows.
func (c *Client) Keyboards() ([]Keyboard, error) {
	data, err := c.Request("j/devices")
	if err != nil {
		return nil, err
	}
	return ParseKeyboards(data)
}

// ParseKeyboards reads the answer to j/devices.
func ParseKeyboards(data []byte) ([]Keyboard, error) {
	var d struct {
		Keyboards []Keyboard `json:"keyboards"`
	}
	if err := decode("j/devices", data, &d); err != nil {
		return nil, err
	}
	return d.Keyboards, nil
}

// MainKeyboard is the keyboard Hyprland marks main, else the last one (the
// last plugged in), else nil.
func MainKeyboard(kbs []Keyboard) *Keyboard {
	for i := range kbs {
		if kbs[i].Main {
			return &kbs[i]
		}
	}
	if len(kbs) > 0 {
		return &kbs[len(kbs)-1]
	}
	return nil
}

// Submap is the submap Hyprland is in: "default" when none.
func (c *Client) Submap() (string, error) {
	data, err := c.Request("/submap")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// SetSubmap puts Hyprland in a submap, or with "reset" out of any. The name is
// one of keycap's own (letters only): it goes into a Lua call.
func (c *Client) SetSubmap(name string) error {
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return fmt.Errorf("hyprland: submap %q: not a plain name", name)
		}
	}
	return c.dispatch(`hl.dsp.submap("` + name + `")`)
}

// dispatch runs a dispatcher, as hyprctl dispatch does: Hyprland answers "ok",
// or says what is wrong.
func (c *Client) dispatch(lua string) error {
	data, err := c.Request("/dispatch " + lua)
	if err != nil {
		return err
	}
	if said := strings.TrimSpace(string(data)); said != "ok" {
		return fmt.Errorf("hyprland: dispatch %s: %s", lua, said)
	}
	return nil
}
