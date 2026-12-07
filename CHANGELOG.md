# Changelog

Releases are tagged `vX.Y.Z`; each has a GitHub release with the `keycap-linux-x64` binary, and the AUR packages
`keycap-bin` / `keycap-git` follow.

## 0.1.0 — 2026-12-07

The first release: Hyprland's keybinds drawn on a keyboard, in a GTK4 window of its own.

- The binds come from the running Hyprland (its socket), so they are always the ones in force; a Lua config works as
  well as hyprland.conf.
- A full ISO (105 keys) or ANSI (104 keys) keyboard (`--layout`). Each key shows what it does on the layer shown:
  SUPER first, or chosen with the chips, or by holding the modifiers.
- The key you press lights up. Holding SUPER, SHIFT, CTRL or ALT marks the keys that go with it and dims the rest;
  pressing one then shows what that combination does, instead of running it.
- While keycap has the keyboard, Hyprland is in the `keycap` submap: its binds rest, and SUPER+W (bound in the
  submap by your config) closes keycap. keycap leaves the submap when it closes, loses the focus or is killed; without
  the submap in the config it does without.
- Pointing at a key, or picking one with the arrows, shows its binds, the same key on the other layers, and a warning
  when two binds share a combination. Typing searches the binds. Binds in submaps and of the mouse are listed below
  the keyboard.
- `keycap --list` prints the binds by layer, for a terminal. Esc, or starting keycap again, closes it.
