package htmlexport

const baseCSS = `
:root { color-scheme: light; --ink:#202124; --muted:#61646a; --line:#e1e2e5; --paper:#fff; --code:#f6f8fa; --link:#087f77; }
* { box-sizing: border-box; }
body { margin: 0; background: var(--paper); color: var(--ink); font: 15px/1.55 Arial, "Liberation Sans", sans-serif; }
main.markdown { max-width: 860px; margin: 0 auto; padding: 32px 24px 64px; overflow-wrap: anywhere; }
h1,h2,h3,h4 { line-height: 1.25; margin-bottom: .55em; }
h1,h2 { border-bottom: 1px solid var(--line); padding-bottom: .3em; }
a { color: var(--link); }
sub, sup { line-height: 0; }
code { font: .91em "SFMono-Regular", Consolas, "Liberation Mono", Menlo, monospace; background: var(--code); border-radius: 3px; padding: 1px 3px; }
pre { background: var(--code); border: 1px solid var(--line); border-radius: 5px; padding: 10px; overflow: auto; white-space: pre-wrap; word-break: break-word; }
pre code { background: transparent; padding: 0; border-radius: 0; }
blockquote { border-left: 3px solid #9bb1c6; margin-left: 0; padding-left: 12px; color: var(--muted); }
table { border-collapse: collapse; }
th, td { border: 1px solid var(--line); padding: 4px 8px; }
img { max-width: 100%; height: auto; }
.img { max-width: 100%; height: auto; }
.math.display { display: block; overflow-x: auto; margin: .8em 0; text-align: center; }
.math-error { color: #8c1f36; background: #ffe5e9; border-radius: 3px; padding: 0 3px; font-family: monospace; }
.color-swatch { display: inline-block; width: 1em; height: 1em; vertical-align: middle; margin-left: 4px; border-radius: 3px; border: 1px solid var(--line); }
.mermaid-diagram svg { max-width: 100%; height: auto; }
.mermaid-diagram { overflow-x: auto; }
.md-task-done { text-decoration: line-through; }
.markdown li:has(> input.md-task-check) { list-style: none; }
.md-code { margin: 1em 0; border: 1px solid var(--line); border-radius: 5px; background: var(--code); overflow: hidden; }
.md-code pre { margin: 0; border: 0; border-radius: 0; tab-size: 4; }
.md-code-head { display: flex; gap: 10px; align-items: baseline; padding: 5px 10px; border-bottom: 1px solid var(--line); font-size: 12px; color: var(--muted); }
.md-code-file { font-family: "SFMono-Regular", Consolas, "Liberation Mono", Menlo, monospace; color: var(--ink); }
.md-code-language { margin-left: auto; white-space: nowrap; }
.md-code-language:first-child { margin-left: 0; }
.md-code-row { display: block; min-height: 1.55em; }
.md-code-numbered { counter-reset: md-line var(--md-first-line, 0); }
.md-code-numbered .md-code-row { counter-increment: md-line; padding-left: calc(var(--md-line-digits, 1ch) + 1.4em); text-indent: calc(-1 * (var(--md-line-digits, 1ch) + 1.4em)); }
.md-code-numbered .md-code-row::before { content: counter(md-line); display: inline-block; width: var(--md-line-digits, 1ch); margin-right: 1.4em; text-align: right; text-indent: 0; color: var(--muted); }
.tok-keyword, .tok-operatorKeyword { color: #7c3aed; }
.tok-string, .tok-string2, .tok-inserted { color: #178449; }
.tok-number, .tok-bool, .tok-atom, .tok-literal, .tok-deleted { color: #b34423; }
.tok-typeName, .tok-className, .tok-namespace, .tok-macroName, .tok-link, .tok-url { color: #087f77; }
.tok-heading { color: #be185d; font-weight: bold; }
.tok-meta { color: #285cbb; }
.tok-comment { color: var(--muted); font-style: italic; }
.tok-emphasis { font-style: italic; }
.tok-strong { font-weight: bold; }
.md-alert { --alert: #0969da; margin: 1em 0; padding: 8px 14px; border-left: 3px solid var(--alert); background: #f0f6fd; break-inside: avoid; }
.md-alert > :last-child { margin-bottom: 0; }
.md-alert-title + * { margin-top: 0; }
.md-alert-title { margin: 0 0 4px; font-weight: bold; color: var(--alert); }
.md-alert-tip { --alert: #1a7f37; background: #eff7f1; }
.md-alert-important { --alert: #8250df; background: #f6f2fd; }
.md-alert-warning { --alert: #9a6700; background: #faf6ee; }
.md-alert-caution { --alert: #cf222e; background: #fcf0f1; }
.footnotes { margin-top: 2em; font-size: .9em; color: var(--muted); }
.footnotes hr { border: 0; border-top: 1px solid var(--line); }
`
