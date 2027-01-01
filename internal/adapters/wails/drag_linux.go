//go:build !android && !ios

package wailsadapter

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <stdlib.h>
#include <string.h>

static char *dn_drag_text = NULL;

static void dn_provide_utf8(GtkWidget *widget, GdkDragContext *context, GtkSelectionData *data, guint info, guint time, gpointer user) {
	GdkAtom target = gtk_selection_data_get_target(data);
	if (!dn_drag_text || !*dn_drag_text)
		return;
	if (target == gdk_atom_intern_static_string("text/plain") || target == GDK_SELECTION_TYPE_STRING || target == gdk_atom_intern_static_string("TEXT"))
		gtk_selection_data_set(data, gdk_atom_intern_static_string("UTF8_STRING"), 8, (const guchar *)dn_drag_text, (gint)strlen(dn_drag_text));
}

static void dn_hook(GtkWidget *widget, gpointer user) {
	if (strcmp(G_OBJECT_TYPE_NAME(widget), "WebKitWebView") == 0) {
		if (!g_object_get_data(G_OBJECT(widget), "dn-drag-hooked")) {
			g_signal_connect_after(widget, "drag-data-get", G_CALLBACK(dn_provide_utf8), NULL);
			g_object_set_data(G_OBJECT(widget), "dn-drag-hooked", GINT_TO_POINTER(1));
		}
	} else if (GTK_IS_CONTAINER(widget)) {
		gtk_container_forall(GTK_CONTAINER(widget), dn_hook, NULL);
	}
}

static gboolean dn_apply(gpointer text) {
	g_free(dn_drag_text);
	dn_drag_text = text;
	GList *windows = gtk_window_list_toplevels();
	for (GList *item = windows; item; item = item->next)
		dn_hook(GTK_WIDGET(item->data), NULL);
	g_list_free(windows);
	return G_SOURCE_REMOVE;
}

static void dn_set_drag_text(const char *text) {
	g_idle_add(dn_apply, g_strdup(text));
}
*/
import "C"

import "unsafe"

func (a *App) SetDragText(request SetDragTextRequest) {
	value := C.CString(request.Text)
	defer C.free(unsafe.Pointer(value))
	C.dn_set_drag_text(value)
}
