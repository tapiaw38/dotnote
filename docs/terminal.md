# Terminal commands and note links

Terminal commands on Linux are off by default. Enable them in Preferences → Integrations only if local terminal programs, including agents, may read and change every notebook. `ls` accepts the app's search filters; `cat` writes the exact note body to a pipe, while `show` formats it. `new` accepts `--notebook` and repeated `--tag`; without a notebook it uses the configured default if it still exists. `append` reads standard input and `edit` uses `VISUAL` or `EDITOR`. `ls`, `info`, `cat` and `new` support `--json`. Run `dotnote help` for the command list or `dotnote help <command>` (also `dotnote <command> --help`) for usage.

## Filter a list

```sh
dotnote ls --notebook "Team notes" --tag draft --status "On hold"
dotnote ls 'report -is:pinned' --tag draft --tag backend --limit 10 --json
```

The notebook name and tags match in full. Repeated tags must all match. The statuses are `Active`, `On hold`, `Completed` and `Dropped`. Flags combine with the positional search query; `--limit` applies after filtering and returns the most recently updated notes. See `dotnote ls --help`.

## Copy a note link or read metadata

```sh
dotnote link bbb2b78d
dotnote link bbb2b78d --copy
dotnote info bbb2b78d --field id
dotnote info bbb2b78d --field status
dotnote info bbb2b78d --json
dotnote ls --notebook Work --fields id,title,link
```

`link` prints only the `dotnote:` address. `--copy` sends it to the clipboard using `wl-copy` on Wayland or `xclip` or `xsel` on X11. A link identifies a note and does not grant MCP access; the agent still needs the notebook to be shared.

`info` shows metadata without the note body, revisions or agent origin. `--field` selects one field. `ls --fields` accepts a comma-separated list and uses full IDs, with tab-separated columns in the specified order and no header. With `--json`, it returns a `notes` array containing only the requested fields. The default `ls` table and JSON format are unchanged.

## Edit in a terminal editor

`dotnote edit` opens a private temporary file. Writing it (for example, `:w` in Neovim) syncs the note after a short pause without closing the editor. Unsaved buffer changes are not synced. If Dotnote is open, it receives a library change event through the same local connection that saved the note. Exiting successfully saves any remaining changes. Quitting without saving does not undo earlier writes. A conflict or write error pauses synchronization for that edit session; if it happens while the editor is open, the command retains the temporary file and reports its location on exit.

A note reference can be a full ID, unique prefix of at least four characters, exact title or `dotnote:` link. Errors go to standard error; exit codes are 0 for success, 1 for errors, 2 for usage, 3 for missing or ambiguous references and 4 for an edit conflict. If the app disconnects after receiving a write, its result is unknown and the command does not repeat it. A failed edit keeps its private temporary file and reports its location.

`cat` and `show` do not display agent-origin metadata, including in `cat --json`. Terminal writes are not agent bridge writes and do not record a repository or branch as an agent origin.

`dotnote open <id>` and `dotnote:<id>` links open the main window on Linux and Windows without enabling terminal commands. `dotnote://<id>/` is equivalent, and links can target `#heading`, `#L12` or `#L12-L20`. `open` accepts a title or short ID only when terminal commands are enabled. `open` exits with 3 when a title or short ID is missing or ambiguous; a full ID is checked by the window, which shows a notice. A `dotnote:` address must be the last argument: nothing after it is read as an option, because a URL handler passes text that Dotnote did not write. Put `--user-data-dir` before it. External links wait for dialogs to close and do not expose note contents to their caller.

## Rendering

`show` uses a small renderer over the same Goldmark parser as the preview. It strips C0 and C1 controls from each rendered text after resolving Markdown entities, before adding its own styles, and wraps prose by grapheme display width. Inline code is shown literally, hard line breaks are kept, footnotes are numbered and alerts show their title. Tables, tasks, images, fenced code, Mermaid source and TeX source remain readable as text. Long output goes to the user's `PAGER` only when standard output is a terminal; redirected output is neither colored nor paged. `NO_COLOR` and `TERM=dumb` disable styles.

## Renderer decision

Glamour 1.0.1 and Goldmark 1.8.8 have MIT licenses; the existing `uniseg` 0.4.7 dependency is also MIT licensed. In an isolated evaluation, Glamour rendered tables and tasks, gave image names and preserved Mermaid and TeX source. Its `notty` style nevertheless passed an OSC sequence from the input and emitted an ANSI reset. A production integration would therefore need input sanitization and explicit control of its output even without a terminal. The chosen renderer sanitizes the resolved content and adds only its own terminal styles when appropriate.

On Linux, using `go build -trimpath -ldflags='-s -w' -tags production,webkit2_41`, the application at `d26c6c9` was 31,322,656 bytes. In a temporary copy, linking and calling Glamour increased it to 36,788,960 bytes, an increase of 5,466,304 bytes. The chosen implementation built to 31,716,736 bytes, an increase of 394,080 bytes. Glamour added 11 modules to that temporary build. These are measurements of this toolchain and build, not portable size guarantees. No Glamour dependency is added to Dotnote.

Simple Mermaid flowcharts with `-->` edges are shown as rows of Unicode boxes and arrows, including edge labels. This is a compact view of the connections, not the full Mermaid layout. Unsupported diagram types, syntax and flowcharts wider than the terminal fall back to framed source with a link to the note. The renderer does not run Mermaid, fetch images, evaluate TeX or preserve arbitrary terminal styling from note content.
