import { q, until } from './dom'
import { firstBodyIncludes } from './body'
import type { ParityContext } from './context'

export const attachmentsPastedImageBecomesAManagedLocal = {
  name: 'attachments: pasted image becomes a managed local image',
  run: async ({ ui, cmContent }: ParityContext) => {
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 2
    canvas.getContext('2d')!.fillRect(0, 0, 2, 2)
    const blob = await new Promise<Blob>((resolve) =>
      canvas.toBlob((value) => resolve(value!), 'image/png'),
    )
    const data = new DataTransfer()
    data.items.add(new File([blob], 'clipboard.png', { type: 'image/png' }))
    ui.view = 'split'
    cmContent().dispatchEvent(
      new ClipboardEvent('paste', {
        clipboardData: data,
        bubbles: true,
        cancelable: true,
      }),
    )
    const linked = await until(
      () => firstBodyIncludes('![clipboard.png](dotnote-asset:'),
      6000,
    )
    const loaded = await until(
      () => (q<HTMLImageElement>('#preview img')?.naturalWidth ?? 0) === 2,
      6000,
    )
    return (linked && loaded) || `${linked}/${loaded}`
  },
}
