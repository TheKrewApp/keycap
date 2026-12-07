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
	Log    func(error) // told what went wrong; nil: nothing
	in     bool
}

// Enter puts Hyprland in the submap.
func (g *SubmapGrab) Enter() {
	if g.in {
		return
	}
	if err := g.Client.SetSubmap(g.Name); err != nil {
		g.log(err)
		return
	}
	g.in = true
}

// Leave takes Hyprland out of it, if it is still in it: a submap another
// entered since is left alone.
func (g *SubmapGrab) Leave() {
	if !g.in {
		return
	}
	g.in = false
	now, err := g.Client.Submap()
	if err != nil {
		g.log(err)
		return
	}
	if now != g.Name {
		return
	}
	if err := g.Client.SetSubmap("reset"); err != nil {
		g.log(err)
	}
}

func (g *SubmapGrab) log(err error) {
	if g.Log != nil {
		g.Log(err)
	}
}
