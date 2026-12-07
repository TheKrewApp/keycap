//go:build gui

// Package shot draws a widget into a PNG, for the gui tests (on broadway): what
// gotk4 cannot, as a render node is no GObject for it to hold.
package shot

// #cgo pkg-config: gtk4
// #include <stdint.h>
// #include <gtk/gtk.h>
// static int kc_shot(uintptr_t widget, const char *path) {
//   GtkWidget *w = GTK_WIDGET((gpointer)widget);
//   int width = gtk_widget_get_width(w), height = gtk_widget_get_height(w);
//   if (width <= 0 || height <= 0) return 0;
//   GdkPaintable *p = gtk_widget_paintable_new(w);
//   GtkSnapshot *s = gtk_snapshot_new();
//   gdk_paintable_snapshot(p, GDK_SNAPSHOT(s), width, height);
//   GskRenderNode *n = gtk_snapshot_free_to_node(s);
//   int ok = 0;
//   if (n) {
//     GskRenderer *r = gtk_native_get_renderer(gtk_widget_get_native(w));
//     GdkTexture *t = gsk_renderer_render_texture(r, n, NULL);
//     if (t) { ok = gdk_texture_save_to_png(t, path); g_object_unref(t); }
//     gsk_render_node_unref(n);
//   }
//   g_object_unref(p);
//   return ok;
// }
import "C"

import (
	"unsafe"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
)

// Save draws widget, as it is now, into a PNG at path.
func Save(widget coreglib.Objector, path string) bool {
	p := C.CString(path)
	defer C.free(unsafe.Pointer(p))
	return C.kc_shot(C.uintptr_t(coreglib.InternObject(widget).Native()), p) != 0
}
