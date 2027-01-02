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
- The size toolbar writes only a width (`w:240`, `w:50%`) in the image text or in the opening line of a Mermaid block, as one undo step. The preview HTML carries `data-md-start` and `data-md-end`, UTF-16 positions in the note body, so a click changes the right image even when two are identical. If the text at that position has changed, nothing is written and the preview renders again. Exports do not include those positions. Images written as HTML or by reference cannot be resized.
- CodeMirror ships light-mode defaults for tooltips, search/ex panels, and completion menus; `styles/app.css` overrides them with theme CSS variables at matching selector specificity.

## Agent change marks

- Lines an agent added or removed are CodeMirror decorations, so they never enter the document, the undo history or what is saved. Removed lines are block widgets, which only a `StateField` may provide.
- Each changed block has a phase that sets a class on its decorations, instead of keyframes per line: CodeMirror recreates line elements while scrolling and typing, which would restart a keyframe animation.
- A block starts fading only once it has been visible in the editor. Until then a button offers to jump to it; the view moves on its own only when a note with pending changes is opened. Leaving the note keeps the earlier text so the marks come back.
- The text before the change is kept in memory until the note is shown in the editor. A note that stays in preview keeps it, and restarting the app drops it.
- A change counts as an agent's when it arrives on a note marked unread by an agent, or from an accepted proposal. Folder sync changes are not marked.

## Agent proposal review

- The review compares lines with the same `diffLines` and `changeHunks` as the editor marks. It shows the Markdown source and never renders it, because a rendered note can hide comments, link targets or attributes from the person approving it.
- Consecutive lines of the same kind share one element, so a note of thousands of lines adds few nodes and does not block the window.
- Each block ends with a line break, or a blank last line would not be visible.

## Multiple cursors

- Alt+drag must reach the editor as a rectangular selection even when it starts inside a selection. CodeMirror treats a press inside the selection as the start of a text drag before it looks at rectangular selection, so `dragSelection.ts` collapses the selection first.
- A normal drag of selected text is unchanged.
- The occurrence commands default to Ctrl+Shift+J and Ctrl+Shift+L, which Vim does not use.
- Inline suggestions, the selection toolbar and AI editing need a single range and are not offered with several.
- In the built app, on a compositor with no bindings of its own, Alt+drag, Ctrl+Alt+Up/Down and Ctrl+click work with both the Wayland and the X11 backend of GTK.
- Desktops may keep these gestures for themselves: several window managers move windows with Alt+drag, and use Ctrl+Alt+arrows for workspaces or resizing. Ctrl+click always adds a cursor.

## Tab in lists

- `listKeys.ts` takes Tab only when the selection is in a list item, after completion, inline suggestions and tables. An item that cannot move still consumes the key, so focus does not jump. Ctrl+M releases Tab, and stays released until it is pressed again.
- CommonMark does not let a new ordered sublist that starts above 1 interrupt a paragraph, and reads a new empty `- ` under an item as a Setext underline. The command therefore analyses a copy of the note with empty items filled in, and numbers the first item of a new sublist 1 before parsing it.
- Only the lists an item left or joined are renumbered.
- A note can be a megabyte, so only the lines around the selection that may belong to its list are parsed, and that parse is not cut short: giving up would let Tab move the focus out of a list. The syntax tree is read once into an index, because sibling and position lookups on a long list are linear and made the command quadratic.

## Pasted links

- Pasting never makes a request. `urlPaste.ts` only offers options, and nothing is fetched until one is chosen. The options do not take focus until Alt+Enter; Tab and the arrows walk them, and choosing one or Escape returns to the editor.
- The tooltip must survive transactions that do not change the text, or it is rebuilt and loses the focus.
- The pasted range follows later edits. The replacement is dropped if the address changed or another note is open.

## Moving the open note

- Shift+Enter on a notebook in the search, and the note's notebook dropdown, move the open note and keep it open, although it leaves the note list. The list is refreshed again after every autosave and would open its first note, marking it as read; with the dropdown, the next change would then move that other note. The moved note is retained until the scope or the search changes.
