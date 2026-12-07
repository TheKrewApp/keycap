# keycap — plan

Hyprland's keybinds drawn on a keyboard, in a native window. A small app of its own,
apart from spot, so spot doesn't grow (written 2026-12-06; not started).

## Why

- SUPER+F1 shows the keybinds table (spot + the keybinds mod in hypr-setup). It is a list.
- A keyboard view was wanted. Checked and rejected:
  - hyprKCS and HyprKeys read only `hyprland.conf`. This setup is `hyprland.lua`.
  - keybind-legend reads the Lua, but it is a page in the browser. Tried and disliked.
- The keyboard view is not to go into spot either (bloat).

## Scope (v1)

- **Hyprland's binds only.** Apps show their own keys (F1 in yazi, `?` in TUIs).
  The setup's other keys stay in the table.
- **Read-only.** It never edits a config.
- **Binds come from Hyprland itself, not from parsing config files**, so the config
  format doesn't matter. Read from the IPC socket
  `$XDG_RUNTIME_DIR/hypr/$HYPRLAND_INSTANCE_SIGNATURE/.socket.sock`, command `j/binds`,
  the same JSON as `hyprctl binds -j`.
  - Fields: `modmask` (bits: 1 Shift, 4 Ctrl, 8 Alt, 64 Super; 2 Caps, 16 Mod2,
    32 Mod3, 128 Mod5), `key` (a keysym name, in mixed case: `Delete` and `DELETE`
    both occur), `keycode` (non-zero for `code:NN` binds), `description`,
    `dispatcher`, `arg`, `submap`, `mouse`, `locked`, `repeat`, `release`.
  - Mouse binds (`mouse:272`, `mouse_down`…) go in a strip below the keyboard,
    not on keys.
  - Binds on XF86 keys (media, brightness, power) go on the function-row keys that
    carry them (Fn layer), or in their own strip.

## Stack (as spot)

- Go (go 1.26), `github.com/diamondburned/gotk4/pkg` v0.4.1, GTK4. No layer-shell:
  a normal window with app-id `keycap`. hypr-setup floats and centres it with a
  window rule.
- `justfile` like spot's: `build`, `test`, `lint` (gofmt + go vet).
- GUI tests as in spot's `internal/ui/main_gui_test.go`: under `gtk4-broadwayd`,
  with `WAYLAND_DISPLAY` / `DISPLAY` / `HYPRLAND_INSTANCE_SIGNATURE` unset, and a
  test that fails if the display is not broadway. **Never the real desktop.**
- Tests feed recorded `binds -j` JSON from a fake socket. They never talk to the live
  Hyprland.

## Window

- **Top:** modifier chips SUPER · SHIFT · CTRL · ALT, toggled. The selected combination
  is the layer shown. It starts on SUPER.
  - Each chip shows how many binds use the combination.
  - Holding the real modifier keys while the window has focus switches the layer, as
    in keybind-legend. That was liked.
- **Keyboard:** keys drawn in units (1u = 1 key width). A key bound in the current
  layer is filled and labelled with a short description. Unbound keys are dim, so
  free combinations are visible.
- **Details:** hovering or selecting a key (arrows, Tab) shows the full description,
  the dispatcher and arg, and flags (locked, repeat, release). It also lists the
  same key under other modifier layers.
- **Search:** typing filters by description and highlights the matching keys across
  layers.
- **Keys:** Esc closes, and so does pressing the same Hyprland bind again (single
  instance: a second launch closes the first, like spot's `toggle`).
- **Submaps:** a chip row appears only if submaps exist.
- **Shared combinations:** two binds on one combination get a ⚠ (the keybinds mod
  already does this).
- **Theme:** colours from GTK's theme (Adwaita dark plus the setup's spot.css
  palette), no hard-coded look.

## Keyboard layout

- **Physical layout as data,** not code: `layouts/*.toml` with rows of keys
  (`code` = evdev keycode, `w` = width in units, gaps). Ship `iso-laptop` (the
  IdeaPad 5 Pro 16ACH6: check the real key rows, the arrows, Fn row, and whether it has
  a numpad, before drawing), `ansi-104` and `iso-105`. Choose with `--layout`, with a
  default in `~/.config/keycap/config.toml`.
- **Matching binds to keys:** Hyprland resolves a keysym bind against the first
  layout (`us` here: see hypr-setup's tiling.lua comment). So map
  keysym → keycode with the US keymap. `code:NN` binds use the keycode directly.
- **Labels:** the active layout's character for each key (cz: `ě š č ř`…), with the
  US symbol small in a corner where they differ. This matters on the number row,
  where SUPER+1… are bound but the keys print `+ ě š`.
  - Labels come from GDK (`gdk_display_map_keycode` → keyvals per level →
    `gdk_keyval_to_unicode`), which avoids an xkbcommon dependency.
  - The active layout comes from `j/devices` (the `main` keyboard's `active_keymap`).
    Follow layout switches from the event socket (`.socket2.sock`,
    `activelayout>>`).
- **Unmapped binds:** a bind whose key isn't on the drawn keyboard is listed in an
  "Other keys" strip, never dropped silently.

## Code layout

```
main.go                 flags (--layout, --version), single instance
internal/hypr/          IPC client: binds, devices, events; types; modmask
internal/layout/        TOML layouts + embedded defaults; keysym→keycode (US)
internal/model/         binds → per-layer key map, conflicts, search
internal/ui/            window, chips, keyboard widget, details, CSS
layouts/*.toml          embedded with go:embed
```

`model` and `layout` are plain Go with no GTK, so they're unit-tested without a
display.

## Steps

1. Repo, `go.mod`, `justfile`, CI lint as spot. Record fixture JSON from
   `hyprctl binds -j` and `hyprctl devices -j` (read-only) into `testdata/`.
2. `internal/hypr`: socket client with a timeout, decoding; tests against a fake
   socket.
3. `internal/layout`: TOML format, the three layouts, US keysym→keycode table;
   tests that every bind in the fixture finds a key or lands in "Other keys".
4. `internal/model`: layers, counts, conflicts, search; tests.
5. `internal/ui`: window, chips, keyboard drawing, details; GUI tests under
   broadway (layer switch, hover/select, search, Esc).
6. GDK labels and following the live layout.
7. hypr-setup:
   - install it, from the AUR (`keycap-bin`) or built in `bootstrap.sh`;
   - a window rule (float, centre, size);
   - SUPER+F1 → keycap, with the table on SUPER+SHIFT+F1 and a "Table" button in
     keycap that opens it (`spot ~/.config/spot/keybinds.toml`);
   - README.
8. Review on each branch, release 0.1.0, AUR packages as spot's (`keycap-bin`,
   `keycap-git`). A GitHub/GitLab repo only when asked.

## Decided

- The name is keycap: a private repo, TheKrewApp/keycap (2026-12-07).
- SUPER+F1 opens keycap, and SUPER+SHIFT+F1 the table.

## Progress

- Step 5 (the window) done, on iso-105 until the laptop's layout is known. Window
  class (app_id) `app.thekrew.keycap`, no decorations.
- Steps 1–4 done, except the laptop's own layout: `--list` prints the layers as they
  will be drawn, and ansi-104 and iso-105 are built in.
- Layouts are written by key name (`Tab:1.5`), not by code as planned above.

## Open

- The laptop's exact physical keyboard: ISO with or without a numpad, and where the Fn
  row's media keys are. Check it, or get a photo, before the `iso-laptop` layout.

## Notes (from the review of the core)

- **The main keyboard is fcitx5's virtual one,** not the physical
  `at-translated-set-2-keyboard`: Hyprland marks `hl-virtual-keyboard-fcitx5` main.
  For labels (step 6), check that its `active_keymap` follows the real layout switch,
  else take the physical keyboard's.
- **Hyprland 0.57 bind features not handled yet:**
  - chords: a display string in `key`, so they go to "Other keys", which is fine;
  - sided modifiers;
  - per-device binds;
  - `submap_universal`: a bind that fires in every submap. It is a JSON **string**
    (`"false"`), not a bool.
- **A keysym some keys type** (mic mute on 248 or on F20=190) goes on the one the
  drawn keyboard has. The laptop layout must use the codes the laptop really sends:
  check with `libinput debug-events` or `wev`, run by the user.

