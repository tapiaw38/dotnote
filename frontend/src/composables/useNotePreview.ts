import { useNoteList } from './useNoteList'
import { useEditorSettings } from './useEditorSettings'
import { useCopyCode } from './useCopyCode'
import { useFolderSync } from './useFolderSync'
import { nextTick, onBeforeUnmount, watch, type Ref, reactive } from 'vue'
import { codeService } from '../preview/codeService'
import { diagramService } from '../preview/diagramService'
import { mathService } from '../preview/mathService'
import { renderSwatches } from '../preview/swatchService'
import { useUiStore } from '../stores/uiStore'
import { markPreviewImage } from '../editor/imageRetry'
import { sizeRenderedImages } from '../editor/imageSize'
import { remoteAddress, remoteImageBox } from '../preview/remoteImages'

export function useNotePreview(target: Ref<HTMLElement | null>) {
  const library = reactive(useNoteList())
  const settings = reactive(useEditorSettings())
  const ui = useUiStore()
  const copyCode = useCopyCode()
  const sync = reactive(useFolderSync())
  let version = 0
  let timer: ReturnType<typeof setTimeout> | undefined

  function refresh(immediate: boolean) {
    clearTimeout(timer)
    if (ui.view === 'edit' || !library.selectedNote) {
      settings.clearPreview()
      return
    }
    const { id, body } = library.selectedNote
    timer = setTimeout(
      () => void settings.renderPreview(id, body),
      immediate ? 0 : 150,
    )
  }

  watch(
    () => [library.noteId, ui.view] as const,
    () => refresh(true),
    { immediate: true },
  )
  watch(
    () => library.selectedNote?.body,
    () => refresh(false),
  )
  watch(
    () => sync.linkKey,
    () => refresh(true),
  )
  watch(
    () => ui.theme,
    () => refresh(true),
  )

  watch(
    () => [settings.previewHtml, settings.previewNoteId, target.value] as const,
    async ([html, noteId, element]) => {
      const current = ++version
      if (!element) return
      element.innerHTML = html
      const highlighted = codeService.render(element, copyCode)
      for (const marker of element.querySelectorAll<HTMLElement>(
        '.md-remote-image',
      )) {
        const url = remoteAddress(marker.dataset.src ?? '')
        const alt = marker.textContent ?? ''
        marker.replaceWith(
          url
            ? remoteImageBox({
                noteId,
                url,
                alt,
                width: marker.dataset.width ?? '',
                height: marker.dataset.height ?? '',
              })
            : alt,
        )
      }
      for (const img of element.querySelectorAll<HTMLImageElement>(
        'img[src^="/linked-media"]',
      )) {
        img.addEventListener('error', () => img.replaceWith(img.alt), {
          once: true,
        })
      }
      for (const img of element.querySelectorAll<HTMLImageElement>(
        'img[src^="/media/"]',
      ))
        markPreviewImage(img)
      await nextTick()
      if (html) {
        await highlighted
        if (current !== version) return
        await mathService.render(element)
        renderSwatches(element)
        await diagramService.render(element, () => current === version)
        sizeRenderedImages(element)
      }
    },
  )

  onBeforeUnmount(() => clearTimeout(timer))
}
