//go:build linux && cgo

package desktop

/*
#cgo pkg-config: webkit2gtk-4.1 gtk+-3.0
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <string.h>
#include <stdio.h>

typedef struct {
    GMainLoop *loop;
    int ok;
    const char *path;
    const char *page_size;
} PrintCtx;

static void on_print_finished(WebKitPrintOperation *op, gpointer data) {
    PrintCtx *ctx = (PrintCtx *)data;
    ctx->ok = 1;
    g_main_loop_quit(ctx->loop);
}
static void on_print_failed(WebKitPrintOperation *op, GError *err, gpointer data) {
    PrintCtx *ctx = (PrintCtx *)data;
    if (err) fprintf(stderr, "dotnote pdf: %s\n", err->message);
    ctx->ok = 0;
    g_main_loop_quit(ctx->loop);
}
static gboolean on_timeout(gpointer data) {
    PrintCtx *ctx = (PrintCtx *)data;
    ctx->ok = 0;
    g_main_loop_quit(ctx->loop);
    return FALSE;
}
static void on_load_changed(WebKitWebView *view, WebKitLoadEvent event, gpointer data) {
    if (event != WEBKIT_LOAD_FINISHED) return;
    PrintCtx *ctx = (PrintCtx *)data;
    GtkPrintSettings *settings = gtk_print_settings_new();
    char *uri = g_filename_to_uri(ctx->path, NULL, NULL);
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_PRINTER, "Print to File");
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_URI, uri);
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_FILE_FORMAT, "pdf");
    g_free(uri);
    GtkPageSetup *setup = gtk_page_setup_new();
    const char *paper = (ctx->page_size && strcmp(ctx->page_size, "Letter") == 0) ? "na_letter" : "iso_a4";
    gtk_page_setup_set_paper_size(setup, gtk_paper_size_new(paper));
    gtk_page_setup_set_orientation(setup, GTK_PAGE_ORIENTATION_PORTRAIT);
    WebKitPrintOperation *op = webkit_print_operation_new(view);
    webkit_print_operation_set_print_settings(op, settings);
    webkit_print_operation_set_page_setup(op, setup);
    g_signal_connect(op, "finished", G_CALLBACK(on_print_finished), ctx);
    g_signal_connect(op, "failed", G_CALLBACK(on_print_failed), ctx);
    webkit_print_operation_print(op);
}

static int dotnote_print_pdf(const char *html, const char *path, const char *page_size) {
    if (!gtk_init_check(NULL, NULL)) return 0;
    GtkWidget *window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_default_size(GTK_WINDOW(window), 800, 1000);
    GtkWidget *view = webkit_web_view_new();
    gtk_container_add(GTK_CONTAINER(window), view);
    gtk_widget_show_all(window);
    GMainLoop *loop = g_main_loop_new(NULL, FALSE);
    PrintCtx ctx;
    ctx.loop = loop;
    ctx.ok = 0;
    ctx.path = path;
    ctx.page_size = page_size;
    g_signal_connect(view, "load-changed", G_CALLBACK(on_load_changed), &ctx);
    g_timeout_add_seconds(30, on_timeout, &ctx);
    webkit_web_view_load_html(WEBKIT_WEB_VIEW(view), html, "file:///");
    g_main_loop_run(loop);
    gtk_widget_destroy(window);
    g_main_loop_unref(loop);
    return ctx.ok;
}
*/
import "C"

import (
	"errors"
	"os"
	"unsafe"
)

func PrintHTMLToPDF(html, path, pageSize string) error {
	if html == "" || path == "" {
		return errors.New("html and path are required")
	}
	if pageSize != "Letter" {
		pageSize = "A4"
	}
	cHTML := C.CString(html)
	defer C.free(unsafe.Pointer(cHTML))
	cPath := C.CString(path)
	defer C.free(unsafe.Pointer(cPath))
	cSize := C.CString(pageSize)
	defer C.free(unsafe.Pointer(cSize))
	ok := C.dotnote_print_pdf(cHTML, cPath, cSize)
	if ok == 0 {
		return errors.New("WebKitGTK could not render the PDF")
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() == 0 {
		return errors.New("PDF was not written")
	}
	return nil
}
