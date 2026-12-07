package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/TheKrewApp/keycap/internal/hypr"
	"github.com/TheKrewApp/keycap/internal/layout"
	"github.com/TheKrewApp/keycap/internal/model"
)

func TestList(t *testing.T) {
	data, err := os.ReadFile("testdata/binds.json")
	if err != nil {
		t.Fatal(err)
	}
	binds, _ := hypr.ParseBinds(data)
	l, _ := layout.Builtin("iso-105")
	var out bytes.Buffer
	printList(&out, model.Build(binds, l.Has), l)
	s := out.String()
	for _, want := range []string{"no modifier (1 key)\n", "SUPER (", "  W        Close (or dismiss a spot dialog)", "Other keys (not on ISO, 105 keys)", "  Vol+                         Volume up\n", "SHIFT + CTRL + ALT (1 key)\n", "Mouse\n", "SUPER + left drag"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q in:\n%s", want, s)
		}
	}
}

func TestArguments(t *testing.T) {
	var out, errOut bytes.Buffer
	if run([]string{"--version"}, &out, &errOut) != 0 || !strings.HasPrefix(out.String(), "keycap ") {
		t.Errorf("--version: %q %q", out.String(), errOut.String())
	}
	if run([]string{"--layout", "nope", "--list"}, &out, &errOut) != 2 || !strings.Contains(errOut.String(), "ansi-104") {
		t.Errorf("a bad layout: %q", errOut.String())
	}
	if run([]string{"extra"}, &out, &errOut) != 2 {
		t.Error("an extra argument accepted")
	}
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // not your keycap picks
	errOut.Reset()
	if run([]string{"--list"}, &out, &errOut) != 1 || !strings.Contains(errOut.String(), "not in a Hyprland session") {
		t.Errorf("outside Hyprland: %q", errOut.String())
	}
}
