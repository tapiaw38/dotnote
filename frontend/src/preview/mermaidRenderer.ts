import mermaid from 'mermaid'

let counter = 0

export function renderDiagram(source: string, dark: boolean) {
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: 'strict',
    theme: dark ? 'dark' : 'default',
    fontFamily: 'inherit',
  })
  return mermaid.render(`dn-mermaid-${++counter}`, source)
}
