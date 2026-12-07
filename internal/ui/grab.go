package ui

// SubmapClient is what a SubmapGrab needs of Hyprland (hypr.Client has it).
type SubmapClient interface {
	Submap() (string, error)
	SetSubmap(name string) error
}

// SubmapGrab is the grab by a Hyprland submap: in it Hyprland's binds rest but
// the submap's own, and keys go to the window. The submap is the config's
// (hypr-setup's "keycap" binds SUPER+W alone: it closes keycap and leaves the
// submap, the way out should keycap be gone). Without such a submap Hyprland
// refuses to enter it, and keycap does without: its binds then stay on.
type SubmapGrab struct {
	Name   string
	Client SubmapClient
	Log    func(error) // told what went wrong, once each; nil: nothing
	tried  bool        // Enter asked for the submap: Hyprland may be in it even if the answer was lost
	back   string      // the submap Hyprland was in before: left back to it
	said   string
}

// Enter puts Hyprland in the submap, from the one it is in (kept to go back to).
func (g *SubmapGrab) Enter() {
	if g.tried {
		return
	}
	g.back = "reset"
	if now, err := g.Client.Submap(); err == nil && now != "default" && now != g.Name && now != "" {
		g.back = now
	}
	g.tried = true
	if err := g.Client.SetSubmap(g.Name); err != nil {
		g.log(err)
	}
}

// Leave takes Hyprland back to the submap it was in, if it is still in keycap's:
// a submap another entered since is left alone. Should that fail, the next
// Leave tries again.
func (g *SubmapGrab) Leave() {
	if !g.tried {
		return
	}
	now, err := g.Client.Submap()
	if err != nil {
		g.log(err)
		return
	}
	if now == g.Name {
		if err := g.Client.SetSubmap(g.back); err != nil {
			if err := g.Client.SetSubmap("reset"); err != nil {
				g.log(err)
				return
			}
		}
	}
	g.tried = false
}

func (g *SubmapGrab) log(err error) {
	if g.Log != nil && err.Error() != g.said {
		g.said = err.Error()
		g.Log(err)
	}
}
