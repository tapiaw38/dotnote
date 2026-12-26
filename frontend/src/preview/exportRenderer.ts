import { codeService } from './codeService'
import { diagramService } from './diagramService'
import { renderSwatches } from './swatchService'
import type { ExportPage } from '../types/export'
import type { Note } from '../types/library'

async function renderContent(
  note: Note,
  renderMarkdown: (body: string) => Promise<string>,
) {
  const div = document.createElement('div')
  div.innerHTML = await renderMarkdown(note.body)
  const mathNodes = [...div.querySelectorAll<HTMLElement>('.math[data-tex]')]
  if (mathNodes.length) {
    const katex = (await import('katex')).default
    for (const node of mathNodes) {
      const tex = node.getAttribute('data-tex') ?? ''
      const display = node.classList.contains('display')
      try {
        node.innerHTML = katex.renderToString(tex, {
          displayMode: display,
          output: 'mathml',
          throwOnError: true,
          strict: false,
        })
      } catch {
        node.classList.add('math-error')
        node.textContent = display ? `$$${tex}$$` : `$${tex}$`
      }
    }
  }
  renderSwatches(div)
  await codeService.render(div)
  for (const code of [
    ...div.querySelectorAll<HTMLElement>('pre > code.language-mermaid'),
  ]) {
    const pre = code.parentElement
    if (!pre) continue
    try {
      const svg = await diagramService.renderSvg(code.textContent ?? '', false)
      const box = document.createElement('div')
      box.className = 'mermaid-diagram'
      box.innerHTML = svg
      pre.replaceWith(box)
    } catch {
      void 0
    }
  }
  return div.innerHTML
}

export async function renderExportPages(
  notes: Note[],
  renderMarkdown: (body: string) => Promise<string>,
): Promise<ExportPage[]> {
  const pages: ExportPage[] = []
  for (const note of notes) {
    pages.push({
      id: note.id,
      title: note.title || 'Untitled note',
      filename: '',
      html: await renderContent(note, renderMarkdown),
    })
  }
  return pages
}
