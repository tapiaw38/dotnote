//go:build linux && cgo

package desktop

/*
#cgo pkg-config: webkit2gtk-4.1 gtk+-3.0
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <string.h>
#include <stdio.h>

typedef struct {
    const char *html;
    const char *path;
    const char *page_size;
    GtkWidget *window;
    GtkWidget *view;
    WebKitPrintOperation *operation;
    guint timeout;
    gboolean closing;
    gboolean failed;
    gboolean done;
    GMutex mutex;
    GCond finished;
} PrintJob;

static gboolean close_job(gpointer data) {
    PrintJob *job = data;
    if (job->timeout) g_source_remove(job->timeout);
    g_signal_handlers_disconnect_by_data(job->view, job);
    if (job->operation) {
        g_signal_handlers_disconnect_by_data(job->operation, job);
        g_object_unref(job->operation);
    }
    gtk_widget_destroy(job->window);
    g_object_unref(job->view);
    g_object_unref(job->window);
    g_mutex_lock(&job->mutex);
    job->done = TRUE;
    g_cond_signal(&job->finished);
    g_mutex_unlock(&job->mutex);
    return G_SOURCE_REMOVE;
}

static void schedule_close(PrintJob *job) {
    if (job->closing) return;
    job->closing = TRUE;
    g_idle_add(close_job, job);
}

static void on_print_finished(WebKitPrintOperation *operation, gpointer data) {
    schedule_close(data);
}

static void on_print_failed(WebKitPrintOperation *operation, GError *err, gpointer data) {
    PrintJob *job = data;
    if (err) fprintf(stderr, "dotnote pdf: %s\n", err->message);
    job->failed = TRUE;
    schedule_close(job);
}

static gboolean on_timeout(gpointer data) {
    PrintJob *job = data;
    job->timeout = 0;
    if (!job->closing) job->failed = TRUE;
    schedule_close(job);
    return G_SOURCE_REMOVE;
}

static void on_load_changed(WebKitWebView *view, WebKitLoadEvent event, gpointer data) {
    PrintJob *job = data;
    if (event != WEBKIT_LOAD_FINISHED || job->operation || job->closing) return;
    GtkPrintSettings *settings = gtk_print_settings_new();
    char *uri = g_filename_to_uri(job->path, NULL, NULL);
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_PRINTER, "Print to File");
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_URI, uri);
    gtk_print_settings_set(settings, GTK_PRINT_SETTINGS_OUTPUT_FILE_FORMAT, "pdf");
    g_free(uri);
    GtkPageSetup *setup = gtk_page_setup_new();
    GtkPaperSize *paper = gtk_paper_size_new(strcmp(job->page_size, "Letter") == 0 ? "na_letter" : "iso_a4");
    gtk_page_setup_set_paper_size(setup, paper);
    gtk_paper_size_free(paper);
    gtk_page_setup_set_orientation(setup, GTK_PAGE_ORIENTATION_PORTRAIT);
    job->operation = webkit_print_operation_new(view);
    webkit_print_operation_set_print_settings(job->operation, settings);
    webkit_print_operation_set_page_setup(job->operation, setup);
    g_object_unref(settings);
    g_object_unref(setup);
    g_signal_connect(job->operation, "finished", G_CALLBACK(on_print_finished), job);
    g_signal_connect(job->operation, "failed", G_CALLBACK(on_print_failed), job);
    webkit_print_operation_print(job->operation);
}

static gboolean start_job(gpointer data) {
    PrintJob *job = data;
    job->window = g_object_ref(gtk_window_new(GTK_WINDOW_TOPLEVEL));
    gtk_window_set_default_size(GTK_WINDOW(job->window), 800, 1000);
    job->view = g_object_ref_sink(webkit_web_view_new());
    gtk_container_add(GTK_CONTAINER(job->window), job->view);
    gtk_widget_show_all(job->window);
    g_signal_connect(job->view, "load-changed", G_CALLBACK(on_load_changed), job);
    job->timeout = g_timeout_add_seconds(30, on_timeout, job);
    webkit_web_view_load_html(WEBKIT_WEB_VIEW(job->view), job->html, "file:///");
    return G_SOURCE_REMOVE;
}

static int dotnote_print_pdf(const char *html, const char *path, const char *page_size) {
    PrintJob job = { .html = html, .path = path, .page_size = page_size };
    g_mutex_init(&job.mutex);
    g_cond_init(&job.finished);
    if (g_main_context_acquire(NULL)) {
        if (gtk_init_check(NULL, NULL)) {
            start_job(&job);
            while (!job.done) g_main_context_iteration(NULL, TRUE);
        } else {
            job.failed = TRUE;
        }
        g_main_context_release(NULL);
    } else {
        g_idle_add(start_job, &job);
        g_mutex_lock(&job.mutex);
        while (!job.done) g_cond_wait(&job.finished, &job.mutex);
        g_mutex_unlock(&job.mutex);
    }
    g_cond_clear(&job.finished);
    g_mutex_clear(&job.mutex);
    return !job.failed;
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
