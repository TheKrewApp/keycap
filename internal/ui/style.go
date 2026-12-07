package ui

import (
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// css is keycap's look: dark, keys like keycaps, bound ones blue, shared ones
// with an amber edge, found ones cyan.
const css = `
window.keycap { background: #15171c; color: #e5e7eb; }
.kc-root { padding: 16px 18px; }
.kc-status { opacity: 0.75; }
.kc-chip { padding: 4px 12px; font-weight: bold; border-radius: 8px; }
.kc-chip:checked { background: #3b82f6; color: white; }
.kc-key { min-width: 0; min-height: 0; padding: 3px 4px; border-radius: 7px;
  background: #22252c; border: 1px solid #30343d; box-shadow: none; color: #9ca3af; }
.kc-key:hover { background: #2a2e36; }
.kc-key:focus-visible { outline: 2px solid #e5e7eb; outline-offset: -2px; }
.kc-key .kc-cap { font-size: 0.72em; font-weight: bold; }
.kc-key .kc-what { font-size: 0.62em; }
.kc-key.kc-bound { background: #1e3a5f; border-color: #3b6ea8; color: #e5e7eb; }
.kc-key.kc-bound:hover { background: #24476f; }
.kc-key.kc-shared { border-color: #fbbf24; box-shadow: inset 0 0 0 1px #fbbf24; }
.kc-key.kc-mod { background: #3b3f17; border-color: #a3a635; color: #f5f5c5; }
.kc-key.kc-match { background: #0e4f5c; border-color: #67e8f9; box-shadow: inset 0 0 0 1px #67e8f9; color: white; }
.kc-key.kc-dim { opacity: 0.3; }
.kc-key.kc-reach { background: #1d4ed8; border-color: #93c5fd; color: white; }
.kc-key.kc-selected { outline: 2px solid #f9fafb; outline-offset: 1px; }
.kc-key.kc-down { background: #f9fafb; border-color: #f9fafb; color: #111827; }
.kc-details { padding: 10px 12px; border-radius: 8px; background: #1b1e24; }
.kc-title { font-size: 1.15em; font-weight: bold; }
.kc-what-big { font-size: 1.05em; }
.kc-how, .kc-hint, .kc-other { opacity: 0.7; font-size: 0.9em; }
.kc-heading { opacity: 0.6; font-size: 0.85em; font-weight: bold; margin-top: 4px; }
.kc-strip-item { font-size: 0.85em; opacity: 0.85; }
`

// Style puts keycap's look on the display. It is dark whatever the theme: the
// window, keys and panels have colours of their own.
func Style() {
	p := gtk.NewCSSProvider()
	p.LoadFromString(css)
	gtk.StyleContextAddProviderForDisplay(gdk.DisplayGetDefault(), p, uint(gtk.STYLE_PROVIDER_PRIORITY_APPLICATION))
}
