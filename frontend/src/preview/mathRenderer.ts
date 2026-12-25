import { diagnosticText } from '../utils/errors'
import katex from 'katex'
import 'katex/dist/katex.min.css'

export function renderMath(root: HTMLElement) {
  const nodes = root.querySelectorAll<HTMLElement>('.math[data-tex]')
  let displayNumber = 0
  for (const node of nodes) {
    const raw = node.getAttribute('data-tex') ?? ''
    const display = node.classList.contains('display')
    try {
      let tex = raw
      if (display) {
        displayNumber++
        if (!/\\tag\*?\{/.test(tex)) tex = `${tex}\\tag{${displayNumber}}`
      }
      node.classList.remove('math-error')
      node.removeAttribute('title')
      katex.render(tex, node, {
        displayMode: display,
        throwOnError: true,
        strict: false,
        trust: false,
      })
    } catch (error) {
      node.classList.add('math-error')
      node.textContent = display ? `$$${raw}$$` : `$${raw}$`
      node.title = diagnosticText(error)
    }
  }
}
