package ui

import (
	"errors"
	"testing"
)

type fakeHypr struct {
	submap string
	down   bool // the socket fails
	known  map[string]bool
	calls  []string
}

func (f *fakeHypr) Submap() (string, error) {
	if f.down {
		return "", errors.New("no answer")
	}
	return f.submap, nil
}
func (f *fakeHypr) SetSubmap(name string) error {
	f.calls = append(f.calls, name)
	if f.down {
		return errors.New("no answer")
	}
	if name == "reset" {
		f.submap = "default"
		return nil
	}
	if !f.known[name] {
		return errors.New("Cannot set submap " + name + ", submap doesn't exist")
	}
	f.submap = name
	return nil
}

func TestGrab(t *testing.T) {
	h := &fakeHypr{submap: "default", known: map[string]bool{"keycap": true}}
	g := &SubmapGrab{Name: "keycap", Client: h}
	g.Enter()
	g.Enter() // active twice: once in
	if h.submap != "keycap" || len(h.calls) != 1 {
		t.Fatalf("in %q after %v", h.submap, h.calls)
	}
	g.Leave()
	g.Leave()
	if h.submap != "default" || len(h.calls) != 2 {
		t.Fatalf("in %q after %v", h.submap, h.calls)
	}
}

// A submap entered by something else since is not left.
func TestGrabLeavesOthersAlone(t *testing.T) {
	h := &fakeHypr{submap: "default", known: map[string]bool{"keycap": true, "resize": true}}
	g := &SubmapGrab{Name: "keycap", Client: h}
	g.Enter()
	h.submap = "resize"
	g.Leave()
	if h.submap != "resize" {
		t.Fatalf("left %q", h.submap)
	}
}

// Without the submap in the config, keycap does without, and says so.
func TestGrabWithoutTheSubmap(t *testing.T) {
	h := &fakeHypr{submap: "default", known: map[string]bool{}}
	var logged []error
	g := &SubmapGrab{Name: "keycap", Client: h, Log: func(err error) { logged = append(logged, err) }}
	g.Enter()
	g.Leave()
	if h.submap != "default" || len(logged) != 1 || len(h.calls) != 1 {
		t.Fatalf("in %q, logged %v, calls %v", h.submap, logged, h.calls)
	}
}

// Entered from another submap, keycap leaves back to it.
func TestGrabGoesBack(t *testing.T) {
	h := &fakeHypr{submap: "resize", known: map[string]bool{"keycap": true, "resize": true}}
	g := &SubmapGrab{Name: "keycap", Client: h}
	g.Enter()
	g.Leave()
	if h.submap != "resize" {
		t.Fatalf("in %q", h.submap)
	}
}

// The answer to entering lost (Hyprland in it all the same), or Hyprland not
// answering when leaving: the next Leave still takes it out.
func TestGrabLostAnswers(t *testing.T) {
	h := &fakeHypr{submap: "default", known: map[string]bool{"keycap": true}}
	var logged []error
	g := &SubmapGrab{Name: "keycap", Client: h, Log: func(err error) { logged = append(logged, err) }}
	h.down = true
	g.Enter()
	h.down = false
	h.submap = "keycap" // it got there
	h.down = true
	g.Leave()
	g.Leave()
	h.down = false
	g.Leave()
	if h.submap != "default" {
		t.Fatalf("stuck in %q", h.submap)
	}
	if len(logged) != 1 {
		t.Fatalf("logged %v: the same error once", logged)
	}
}
