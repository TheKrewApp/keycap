# keycap

Hyprland's keybinds drawn on a keyboard, in a native GTK4 window. It asks Hyprland
itself for its binds (its request socket, as `hyprctl binds -j`), so the config format
doesn't matter (`hyprland.lua` or `hyprland.conf`), and it never edits anything.

```sh
just build
./keycap                           # the window; run it again (its key) to close it
./keycap --list                    # every bind, layer by layer, as text
./keycap --layout iso-tkl          # this keyboard, this time: iso/ansi × 105/104, tkl, 75, 65, 60
```

The keyboard drawn is picked beside the search box, and kept for the keyboards plugged
in (`~/.config/keycap/keyboards.toml`): plug another in, and it gets its own; a YubiKey
or a mouse plugged in as well changes nothing. Until picked it is a full ISO one: few
keyboards say which keys they really have (a laptop's, and most USB ones, report every
key there is), so keycap guesses only for one reporting no numpad.

In the window: the keyboard shows the SUPER layer, and holding SUPER, SHIFT, CTRL or
ALT shows theirs while held. Press a key, or point at one, for its details; click it to
keep them. Click the search box to search (keys type there only then); Esc clears the
search, then leaves it, then closes. Binds of submaps and of the mouse are listed
below the keyboard.

`just test` and `just lint` run without a display or Hyprland: the tests use answers
recorded in `testdata/`. `just gui-test` opens the window on a display of its own
(gtk4-broadwayd), never yours; with `KEYCAP_SHOT=<folder>` it also saves pictures of it.

## Layouts

A keyboard is a small text file (`internal/layout/layouts/*.toml`): rows of keys named
the way Hyprland names them (`Tab:1.5` is a key 1.5 units wide, `Return:1.25x2` one two
rows tall, `_0.5` a gap, `#86` a key by its evdev code).

## Install

From the AUR: `keycap-bin` (the release binary) or `keycap-git` (built from main).

## CI

Jenkins, as spot's: `.jenkins/Jenkinsfile` (Script Path in the job) runs lint, the
tests and the gui tests (on gtk4-broadwayd) in the container of `.jenkins/Dockerfile`
for every branch; a tag (`v0.1.0`) also builds `dist/keycap-linux-x64` (`just package`)
and publishes it as a GitHub release (`ci/github-release.sh`, with the Jenkins
credential `keycap-github-token`), then publishes `keycap-bin` and `keycap-git` to the
AUR and commits the updated PKGBUILDs back to main (`ci/aur-release.sh`, with spot's
`aur-ssh-key`). Releasing is `just tag 0.1.0`; then `git pull` for the PKGBUILD commit.
By hand, without Jenkins: `just aur-check`, then `just aur-publish` (an AUR ssh key).

## License

BSD 3-Clause, see [LICENSE](LICENSE).
