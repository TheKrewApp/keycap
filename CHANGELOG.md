# Changelog

Releases are tagged `vX.Y.Z`; each has a GitHub release with the `keycap-linux-x64` binary, and the AUR packages
`keycap-bin` / `keycap-git` follow.

## 0.1.2 — 2026-12-08

- A search no longer widens the window off the screen. The status above the keyboard lists the other layers a
  search found binds on, and a short search finds them on many; that line is now cut short with "…", the whole of
  it shown when pointed at, and the window stays as wide as the keyboard. (#1)

## 0.1.1 — 2026-12-07

- Keyboards of every size: tenkeyless (80%), 75%, 65% and 60%, ISO and ANSI, beside the full ones. A picker beside
  the search draws another, and keycap keeps it for the keyboards plugged in (`~/.config/keycap/keyboards.toml`):
  a keyboard plugged in gets its own, and a YubiKey or a mouse plugged in as well changes nothing. Until picked the
  keyboard is a full ISO one: few keyboards say which keys they really have (a laptop's says it has them all), so
  keycap guesses only for one reporting no numpad. `--layout` still chooses one for that time.
- No more layer buttons: the keyboard shows the SUPER layer, and the layer of the modifiers held while they are.
- A key pressed shows what it does; keys type into the search only once it is clicked into (it took every key,
  digits too, before). Esc clears the search, then leaves it, then closes keycap.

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
