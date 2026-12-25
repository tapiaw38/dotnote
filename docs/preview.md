# Preview and rendering constraints

## Mermaid sandboxing

- Mermaid diagrams render inside an isolated `<iframe srcdoc>` with a strict Content Security Policy (`default-src 'none'; style-src 'unsafe-inline'`) so SVG payloads cannot initiate network requests under WebKitGTK's `wails://` scheme.
- Standalone HTML/PDF export (`preview/exportRenderer.ts`) falls back to the original fenced `mermaid` code block if a diagram fails to compile to SVG, and falls back to raw TeX delimiters (`$...$` / `$$...$$`) with `.math-error` when KaTeX rejects an expression.

## Remote images

- External `http://` and `https://` images are never fetched automatically. Both the editor widget and the preview render an opt-in card showing the parsed target hostname from `new URL(...)` so the displayed host matches what the webview will contact.
- Allowed image URLs are remembered in memory only, scoped per `(noteId, url)` and shared between editor and preview for the current session.
- `img.referrerPolicy = 'no-referrer'` is assigned before `img.src` so WebKitGTK never sends a `Referer` header on the initial request.
