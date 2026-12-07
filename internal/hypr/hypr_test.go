package hypr

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fake serves answers on a socket of its own, as Hyprland does: read one
// request, write the answer, close. It never touches the real Hyprland.
func fake(t *testing.T, answer func(req string) string) *Client {
	t.Helper()
	dir, err := os.MkdirTemp("", "kc") // short: a socket path is at most 107 bytes
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "s")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			buf := make([]byte, 1024)
			n, _ := c.Read(buf)
			c.Write([]byte(answer(string(buf[:n]))))
			c.Close()
		}
	}()
	return &Client{Path: path, Timeout: 2 * time.Second}
}

func recorded(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestBindsFromTheSocket(t *testing.T) {
	binds := recorded(t, "binds.json")
	var asked []string
	c := fake(t, func(req string) string {
		asked = append(asked, req)
		if req == "j/binds" {
			return binds
		}
		return "unknown request"
	})
	got, err := c.Binds()
	if err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 || asked[0] != "j/binds" {
		t.Fatalf("asked %q, want j/binds", asked)
	}
	if len(got) < 100 {
		t.Fatalf("%d binds, the recording has more", len(got))
	}
	var vol *Bind
	for i := range got {
		if got[i].Key == "XF86AudioRaiseVolume" && got[i].Modmask == 0 {
			vol = &got[i]
		}
	}
	if vol == nil || vol.Description != "Volume up" || !vol.Locked || !vol.Repeat || !vol.HasDescription {
		t.Fatalf("volume up read as %+v", vol)
	}
}

func TestKeyboardsFromTheSocket(t *testing.T) {
	devices := recorded(t, "devices.json")
	c := fake(t, func(req string) string { return devices })
	kbs, err := c.Keyboards()
	if err != nil {
		t.Fatal(err)
	}
	m := MainKeyboard(kbs)
	if m == nil || m.Layout != "us,cz" || !m.Main {
		t.Fatalf("main keyboard %+v of %d", m, len(kbs))
	}
}

func TestWhatHyprlandSaysWhenItIsNotJSON(t *testing.T) {
	c := fake(t, func(string) string { return "unknown request" })
	_, err := c.Binds()
	if err == nil || !strings.Contains(err.Error(), `"unknown request"`) {
		t.Fatalf("error %v, want it to quote what Hyprland said", err)
	}
}

func TestASocketThatNeverAnswers(t *testing.T) {
	dir, _ := os.MkdirTemp("", "kc")
	defer os.RemoveAll(dir)
	l, err := net.Listen("unix", filepath.Join(dir, "s"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	go func() {
		c, err := l.Accept()
		if err == nil {
			time.Sleep(2 * time.Second)
			c.Close()
		}
	}()
	c := &Client{Path: filepath.Join(dir, "s"), Timeout: 200 * time.Millisecond}
	start := time.Now()
	if _, err := c.Binds(); err == nil {
		t.Fatal("no error from a socket that never answered")
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("waited %v, the timeout is 200ms", d)
	}
}

func TestNoSocket(t *testing.T) {
	c := &Client{Path: filepath.Join(t.TempDir(), "none"), Timeout: time.Second}
	if _, err := c.Binds(); err == nil {
		t.Fatal("no error without a socket")
	}
}

func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", "/run/user/7")
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "abc_1")
	c, err := Default()
	if err != nil || c.Path != "/run/user/7/hypr/abc_1/.socket.sock" {
		t.Fatalf("%v %v", c, err)
	}
	t.Setenv("XDG_RUNTIME_DIR", "")
	if c, err := Default(); err != nil || c.Path != fmt.Sprintf("/run/user/%d/hypr/abc_1/.socket.sock", os.Getuid()) {
		t.Fatalf("without XDG_RUNTIME_DIR: %v %v", c, err)
	}
	for _, bad := range []string{"", "../x", "a/b", "..", "."} {
		t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", bad)
		if _, err := Default(); err == nil {
			t.Errorf("signature %q accepted", bad)
		}
	}
}

func TestSubmaps(t *testing.T) {
	var asked []string
	current := "default"
	c := fake(t, func(req string) string {
		asked = append(asked, req)
		switch {
		case req == "/submap":
			return current + "\n"
		case req == `/dispatch hl.dsp.submap("keycap")`:
			current = "keycap"
			return "ok"
		case req == `/dispatch hl.dsp.submap("reset")`:
			current = "default"
			return "ok"
		case strings.HasPrefix(req, "/dispatch "):
			return "Cannot set submap nope, submap doesn't exist (wasn't registered!)"
		}
		return "unknown request"
	})
	if s, err := c.Submap(); err != nil || s != "default" {
		t.Fatalf("%q %v", s, err)
	}
	if err := c.SetSubmap("keycap"); err != nil {
		t.Fatal(err)
	}
	if s, _ := c.Submap(); s != "keycap" {
		t.Fatalf("in %q", s)
	}
	if err := c.SetSubmap("reset"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetSubmap("nope"); err == nil || !strings.Contains(err.Error(), "doesn't exist") {
		t.Fatalf("an unknown submap: %v", err)
	}
	n := len(asked)
	if err := c.SetSubmap(`x"); hl.dsp.exit(); ("`); err == nil || len(asked) != n {
		t.Fatal("a name that is Lua went to Hyprland")
	}
}
