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
