# keycap

Hyprland's keybinds drawn on a keyboard, in a native GTK4 window. It asks Hyprland
itself for its binds (its request socket, as `hyprctl binds -j`), so the config format
doesn't matter (`hyprland.lua` or `hyprland.conf`), and it never edits anything.

Not finished: the window is still to come (see [PLAN.md](PLAN.md)). What works now:

```sh
just build
./keycap --list                    # every bind, layer by layer, as it will be drawn
./keycap --list --layout ansi-104  # on another keyboard: ansi-104, iso-105
```

`just test` and `just lint` run without a display or Hyprland: the tests use answers
recorded in `testdata/`.

## Layouts

A keyboard is a small text file (`internal/layout/layouts/*.toml`): rows of keys named
the way Hyprland names them (`Tab:1.5` is a key 1.5 units wide, `Return:1.25x2` one two
rows tall, `_0.5` a gap, `#86` a key by its evdev code).
