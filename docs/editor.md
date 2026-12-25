# Editor constraints

## CodeMirror and DOM selection

- Dragging a selection from the editor when focus previously lived in another input requires moving the DOM selection back to the editor before `dragstart` finishes; otherwise WebKitGTK finds nothing to drag.
- Dragging selected text onto another input inside the same window would cut the text from the note by default. Temporarily marking the drag source read-only forces a copy operation, and a fallback cleanup runs even if the dragged DOM node unmounts before `dragend`.
- Dropping files onto the editor creates note attachments and suppresses the browser's default text/URI insertion.
- When `copyLink` opens its single-item context menu, `mousedown` must not dismiss the menu before the `click` event arrives on the menu item.

## Autocomplete and tables

- CodeMirror's completion plugin briefly queries sources after keystrokes even when no popup is visible. Binding `Escape` unconditionally to close completion would swallow `Escape` before Vim can leave insert mode, so `Escape` only closes completion when the popup is actually open.
- CodeMirror only activates completion on typed input, so a menu closed for lack of matches would stay closed while the typo is erased. An update listener restarts completion after `delete.backward`; `dismissedCompletion` remembers an `Escape` until the next typing or cursor move so erasing does not undo it.
- Pending attachment insertion positions live inside the `EditorState` field (`attachmentTarget`) so concurrent edits map the offset forward and switching notes discards stale targets automatically.
- Markdown table keybindings (`Tab`, `Shift-Tab`, `Enter`) inspect the Lezer syntax tree rather than raw pipe characters so pipe text inside fenced code blocks keeps normal editing keys. `Enter` on an empty trailing row exits the table and reuses an existing blank line below instead of inserting duplicates.

## Vim integration

- `@replit/codemirror-vim` shares a global `RegisterController` across editor instances. `vimClipboard.ts` patches it only while Vim mode is active, serializes async clipboard reads so an older read never clobbers a newer yank/delete, bounds paste waiting time, and restores the original controller method on disposal.
- Mapped key sequences (`imap`, `nmap`, `vmap`) execute inside Vim without dispatching DOM keyboard events. `vimEx.ts` intercepts `openNotification`/`openPrompt` on the Vim adapter so mapped `:w`/`:q` commands behave identically to typed ex prompts, then restores the original method when disposed.
- User Vim mappings (`vimMappings.ts`) accept key-to-key remaps (`map`, `nmap`, `imap`, `vmap`, `noremap`, `nnoremap`, `inoremap`, `vnoremap`, `unmap`) and reject arbitrary Ex commands or scripts.
- Outside Vim insert mode, `Ctrl+D` and `Ctrl+U` belong to Vim half-page scrolling (and preview scrolling), whereas editor formatting shortcuts yield to Vim normal/visual bindings.
- In Vim mode the block cursor indicates normal mode, so insert mode always renders a thin bar cursor above the text layer (`z-index` above opaque active-line and code-block backgrounds).

## Inline widgets and theme overrides

- Linked-folder image URLs include a version token from file mtime and size; refreshing after a folder link pauses, resumes, or relinks forces failed image widgets to recreate cleanly.
- Image dimensions written as `w:`/`h:` rely on CSS (`max-width: 100%; height: auto` and `aspect-ratio` when both pixel dimensions are given) rather than DOM measurement so resizing the pane reflows without layout thrashing. Percentage heights have no reference container height and are ignored.
- CodeMirror ships light-mode defaults for tooltips, search/ex panels, and completion menus; `styles/app.css` overrides them with theme CSS variables at matching selector specificity.
