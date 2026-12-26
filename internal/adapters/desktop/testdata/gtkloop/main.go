//go:build linux && cgo

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>

static gint running;

static gboolean mark_running(gpointer data) {
    g_atomic_int_set(&running, 1);
    return G_SOURCE_REMOVE;
}
static void watch_loop(void) { g_idle_add(mark_running, NULL); }
static int loop_runs(void) { return g_atomic_int_get(&running); }
static gboolean quit(gpointer data) {
    gtk_main_quit();
    return G_SOURCE_REMOVE;
}
static void quit_loop(void) { g_idle_add(quit, NULL); }
static int start_gtk(void) { return gtk_init_check(NULL, NULL); }
*/
import "C"

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"dotnote/internal/adapters/desktop"
)

func init() { runtime.LockOSThread() }

func main() {
	if C.start_gtk() == 0 {
		os.Exit(1)
	}
	C.watch_loop()
	var failure error
	go func() {
		defer C.quit_loop()
		for C.loop_runs() == 0 {
			time.Sleep(time.Millisecond)
		}
		for _, path := range os.Args[1:] {
			if failure = desktop.PrintHTMLToPDF("<h1>Hello</h1>", path, "A4"); failure != nil {
				return
			}
		}
	}()
	C.gtk_main()
	if failure != nil {
		fmt.Fprintln(os.Stderr, failure)
		os.Exit(1)
	}
}
