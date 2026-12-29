# Desktop shell constraints

## Drag and drop

- The webview must stay a GTK drop target. Reordering notebooks and notes uses HTML5 drops, so `DragAndDrop.DisableWebViewDrop` stays off.
- WebKitGTK offers `text/plain` before `text/plain;charset=utf-8` and fills it in Latin-1 with `\U` escapes. Terminals that ask for it, such as Terminator, then paste nothing or garbage. `drag_linux.go` rewrites `text/plain`, `STRING` and `TEXT` with the UTF-8 text the frontend passed to `SetDragText`. An empty text leaves the drag as WebKit built it.
- WebKitGTK reads drag data as soon as the native drag begins and GDK caches that target list, so the desktop drag hook must already be installed before the first drag and the window `dragstart` listener in `utils/dragText.ts` runs in the bubble phase after the source fills `dataTransfer`.
- Custom drag labels (`utils/dragLabel.ts`) stay in the DOM until the next frame because WebKitGTK snapshots the drag element immediately after `dragstart` returns.
- The GTK work runs on the GTK thread through `g_idle_add`, so `SetDragText` is safe from any goroutine.

## Native modal dialogs and overlays

- A native `<dialog>` opened with `showModal()` promotes itself to the browser top layer and marks everything outside it `inert`. Floating menus (`DnMenu.vue`) therefore `Teleport` into their owning `<dialog>` when anchored inside a modal, and into `document.body` otherwise.
- For notices, neither a higher `z-index` nor a popover outside the dialog works: the first stays underneath and the second is visible but inert. `NoticeToast` is teleported into the open dialog and back when it closes.
- `useOpenDialogHost` watches only the direct children of `body`, so every dialog must be teleported to `body` and call `showModal()` in the same flush that inserts it. With more than one, the last in the DOM wins.
- A dialog with `transform`, `filter` or `contain` would become the containing block of the notices and move or clip them.
- The proposal notice shares the notice stack but never appears inside a dialog. It waits for the dialog to close and then announces only proposals that are still pending and not already visible in a pane.
- WebKitGTK paints wide GTK overlay scrollbars over narrow panes by default; `styles/app.css` normalizes scrollbar width and colors to match the active theme.

## Cgo preambles

The comment block before `import "C"` is C source, not a comment. `scripts/commentscan` allows it and still reports comments written inside it.

## Sounds

- Agent notices play through the system audio server (PipeWire, PulseAudio, then ALSA), outside the webview, where WebKitGTK refuses to play anything without a previous click.
- Every player method returns at once and does nothing without audio.
- Agents usually propose right after connecting, so the connection notice waits briefly for the proposal notice to replace it. Notices never overlap.

## Launch arguments

`--quick-note` and `--toggle-window` are handled by the live instance through Wails single-instance forwarding.

## Binding generation

The `bindings` build tag only lets Wails inspect method signatures. It must not start services that open a library or touch a profile.

## MCP

- The 2026 protocol carries `clientInfo` per request, so the session is introduced to Dotnote on the first request that has it, once, with the client's own name.
- The MCP server can run over an injected transport, which the integration tests use.
