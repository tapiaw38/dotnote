# Terminal rendering

`show` uses a small renderer over the same Goldmark parser as the preview. It strips C0 and C1 controls from each rendered text after resolving Markdown entities, before adding its own styles, and wraps prose by grapheme display width. Tables, tasks, images, fenced code, Mermaid source and TeX source remain readable as text. Long output goes to the user's `PAGER` only when standard output is a terminal; redirected output is neither colored nor paged. `NO_COLOR` and `TERM=dumb` disable styles.

## Renderer decision

Glamour 1.0.1 and Goldmark 1.8.8 have MIT licenses; the existing `uniseg` 0.4.7 dependency is also MIT licensed. In an isolated evaluation, Glamour rendered tables and tasks, gave image names and preserved Mermaid and TeX source. Its `notty` style nevertheless passed an OSC sequence from the input and emitted an ANSI reset. A production integration would therefore need input sanitization and explicit control of its output even without a terminal. The chosen renderer sanitizes the resolved content and adds only its own terminal styles when appropriate.

On Linux, using `go build -trimpath -ldflags='-s -w' -tags production,webkit2_41`, the application at `d26c6c9` was 31,322,656 bytes. In a temporary copy, linking and calling Glamour increased it to 36,788,960 bytes, an increase of 5,466,304 bytes. The chosen implementation built to 31,716,736 bytes, an increase of 394,080 bytes. Glamour added 11 modules to that temporary build. These are measurements of this toolchain and build, not portable size guarantees. No Glamour dependency is added to Dotnote.

The renderer intentionally does not fetch images, execute Mermaid, evaluate TeX or preserve arbitrary terminal styling from note content. It displays their names or source instead.
