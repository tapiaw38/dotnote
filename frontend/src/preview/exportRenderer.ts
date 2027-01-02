import { codeService } from './codeService'
import { diagramService } from './diagramService'
import { renderSwatches } from './swatchService'
import type { ExportPage } from '../types/export'
import type { Note } from '../types/library'

function mermaidWidth(value: string | null) {
  if (!value || !/^[1-9]\d{0,3}%?$/.test(value)) return ''
  if (value.endsWith('%') && Number(value.slice(0, -1)) > 100) return ''
  return value
}

function applyMermaidWidth(node: HTMLElement, width: string) {
  if (!width) return
  node.dataset.width = width
  node.style.width = width.endsWith('%') ? width : `${width}px`
  node.style.maxWidth = '100%'
}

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
    const width = mermaidWidth(pre.getAttribute('data-width'))
    try {
      const svg = await diagramService.renderSvg(code.textContent ?? '', false)
      const box = document.createElement('div')
      box.className = 'mermaid-diagram'
      box.innerHTML = svg
      applyMermaidWidth(box, width)
      const drawing = box.querySelector<SVGElement>('svg')
      if (width && drawing) {
        drawing.style.width = '100%'
        drawing.style.maxWidth = '100%'
        drawing.style.height = 'auto'
      }
      pre.replaceWith(box)
    } catch {
      applyMermaidWidth(pre, width)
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
