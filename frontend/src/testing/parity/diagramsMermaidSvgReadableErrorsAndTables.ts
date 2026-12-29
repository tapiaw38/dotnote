import { getEditorBridge } from '../../composables/useCommands'
import { q, qa, text, until } from './dom'
import type { ParityContext } from './context'

export const diagramsMermaidSvgReadableErrorsAndTables = {
  name: 'diagrams: Mermaid SVG, readable errors and tables',
  run: async ({ ui }: ParityContext) => {
    getEditorBridge()?.insertBlock(
      '```mermaid\ngraph TD\n  A[Login] --> B[Home]\n```\n\n```mermaid\nnot a diagram\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |',
    )
    ui.view = 'preview'
    const svg = await until(
      () =>
        (q('#preview .mermaid-diagram')?.dataset.mermaidSource ?? '').includes(
          'Login',
        ) &&
        Boolean(
          q('#preview .mermaid-diagram iframe, #preview .mermaid-diagram svg'),
        ),
      15000,
    )
    const error = await until(
      () =>
        text('#preview .mermaid-error').startsWith('Diagram error') &&
        qa('#preview pre code.language-mermaid').length === 1,
      15000,
    )
    const table = Boolean(q('#preview table'))
    ui.view = 'edit'
    return (svg && error && table) || `${svg}/${error}/${table}`
  },
}
