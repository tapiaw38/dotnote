# Preview and rendering constraints

## Mermaid sandboxing

- Mermaid diagrams render inside an isolated `<iframe srcdoc>` with a strict Content Security Policy (`default-src 'none'; style-src 'unsafe-inline'`) so SVG payloads cannot initiate network requests under WebKitGTK's `wails://` scheme.
- Standalone HTML/PDF export (`preview/exportRenderer.ts`) falls back to the original fenced `mermaid` code block if a diagram fails to compile to SVG, and falls back to raw TeX delimiters (`$...$` / `$$...$$`) with `.math-error` when KaTeX rejects an expression.

## Remote images

- External `http://` and `https://` images are never fetched automatically. Both the editor widget and the preview render an opt-in card showing the parsed target hostname from `new URL(...)` so the displayed host matches what the webview will contact.
- Allowed image URLs are remembered in memory only, scoped per `(noteId, url)` and shared between editor and preview for the current session.
- `img.referrerPolicy = 'no-referrer'` is assigned before `img.src` so WebKitGTK never sends a `Referer` header on the initial request.

## Code blocks

- `preview/codeService.ts` highlights with the CodeMirror parsers of `@codemirror/language-data`, shared with the editor. A language loads the first time it is used; once loaded, the block is highlighted before the browser paints, so split view does not flicker while typing.
- Line numbers are CSS counters. They must never become text, or they would be copied and found by the preview search.
- Each line is a `.md-code-row`. `findService.ts` joins the coloured fragments of a row before searching; text outside code is still searched node by node.
- Go writes the `filename`, `line` and `title` of a fence as `data-*` attributes of the `pre`. Any other attribute is dropped. Inside a quoted value, `\"` is a quote and any other backslash is literal, so Windows paths work.
- Exports use the same renderer without the copy button. Their colours are fixed in `htmlexport/render.go`, because an exported page has no theme variables.

## Footnotes

- Footnote links carry `dn-fn:` and `dn-fnref:` ids and are resolved inside the preview. They must not go through heading navigation, which reports an unknown heading.

## Raw tags, comments and bare links

- Raw HTML is never rendered. The only tags honored are `<mark>`, `<sub>` and `<sup>`, lowercase, without attributes and balanced among siblings of the same block. An inline parser recognizes them; rendered HTML is never sanitized after the fact. They do not take part in heading anchors, and neither do hidden comments.
- Closed HTML comments are hidden. As in GitHub, an open comment ends at the next `-->` of the same container, even one inside what would otherwise be a fenced block; without any closer the text stays visible. A comment inside code stays visible.
- Only bare `http://` and `https://` URLs become links.

## Links

- A middle click pastes wherever the document selection is, which is still the hidden or unfocused editor after clicking a link. The preview pane prevents the middle button except on its text fields; the editor keeps the native paste.
- The Wails window does not restrict navigation, so every link click in a rendered note is intercepted. The preview opens `http`, `https` and `mailto` with `BrowserOpenURL`; `MarkdownView` only blocks. Middle click, link dragging and the link context menu are held too.
- Wails 2.15 silently drops URLs that contain shell metacharacters such as `()`, `~` or `!`, so the desktop service percent-encodes them after the origin. IPv6 literal hosts are still rejected by Wails.
- Mermaid keeps `click` links even with `securityLevel: 'strict'`. They are unreachable in the app because the diagram frame takes neither pointer nor keyboard input; exported pages keep them.
- `dotnote://<id>/` addresses in a note are the same link as `dotnote:<id>`. The renderer writes the short form, so the preview, backlinks, exported pages and agent references agree. `testdata/note-links.json` is checked against every parser.

## Local code links

- Clicking a relative Markdown link to a project file opens it in the editor chosen in Preferences; a `#L42-L60` fragment opens at line 42. Clicking a code block filename uses its `filename` and `line` attributes. Links to notes, web pages and attachments keep their existing behavior.
- If no editor is selected, the click opens the Code Links section in Preferences. If no code folder is available, Dotnote asks for one on the first click and remembers a successful choice for this device. Cancelling does not save a folder or open a file. A note without a notebook has no project folder, so its code links show a notice instead.
- The backend confines the resolved file to the selected project root, including after resolving symbolic links, and invokes the editor with argument lists rather than a shell. See `code-links-manual-test.md` for the manual editor matrix.

## Note list and backlinks

- The task count of a card is computed in the webview (`utils/taskProgress.ts`) and must agree with the checkboxes the Go renderer draws. `testdata/task-progress.json` is checked against both.
- Highlights map the search fold (NFKC and lower case) back to the original text grapheme by grapheme, because folding changes lengths.
- Cards use `contain: content` and only the visible ones are measured; without both, scrolling a list of thousands of notes stalls.
- Backlinks are not stored. The repository returns candidates by substring, from the search index or from `body_fold`, and the Markdown parser confirms real links, so code and comments never count.
