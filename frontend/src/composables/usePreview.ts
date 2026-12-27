import { codeService } from '../preview/codeService'
import { diagramService } from '../preview/diagramService'
import { createPreviewFind } from '../preview/findService'
import {
  holdLink,
  holdMiddleClick,
  linkAt,
  opensOutside,
} from '../preview/links'
import { mathService } from '../preview/mathService'
import { renderSwatches } from '../preview/swatchService'
import { desktopService } from '../services/desktop/desktopService'
import { markdownService } from '../services/markdown/markdownService'
import { useCopyCode } from './useCopyCode'
import { useNotices } from './useNotices'

export function usePreview() {
  const { attempt } = useNotices()
  const copyCode = useCopyCode()

  async function hydrate(element: HTMLElement, isCurrent: () => boolean) {
    await codeService.render(element, copyCode)
    if (!isCurrent()) return
    await mathService.render(element)
    renderSwatches(element)
    await diagramService.render(element, isCurrent)
  }

  return {
    hydrate,
    createFind: createPreviewFind,
    holdLink,
    holdMiddleClick,
    linkAt,
    opensOutside,
    openExternal: (address: string) =>
      attempt(async () => desktopService.openExternal(address)),
    render: (source: string) => markdownService.render(source),
    outline: (source: string) => attempt(() => markdownService.outline(source)),
  }
}
