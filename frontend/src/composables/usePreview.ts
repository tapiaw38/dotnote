import { diagramService } from '../preview/diagramService'
import { createPreviewFind } from '../preview/findService'
import { mathService } from '../preview/mathService'
import { renderSwatches } from '../preview/swatchService'
import { markdownService } from '../services/markdown/markdownService'
import { useNotices } from './useNotices'

export function usePreview() {
  const { attempt } = useNotices()

  async function hydrate(element: HTMLElement, isCurrent: () => boolean) {
    await mathService.render(element)
    renderSwatches(element)
    await diagramService.render(element, isCurrent)
  }

  return {
    hydrate,
    createFind: createPreviewFind,
    render: (source: string) => markdownService.render(source),
    outline: (source: string) => attempt(() => markdownService.outline(source)),
  }
}
