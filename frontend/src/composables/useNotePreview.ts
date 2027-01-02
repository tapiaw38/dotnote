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
import { sizeRenderedImages, withSize } from '../editor/imageSize'
import { remoteAddress, remoteImageBox } from '../preview/remoteImages'

export function replacePreviewSize(
  raw: string,
  diagram: boolean,
  width: string,
) {
  if (diagram) {
    if (!/^(?:`{3,}|~{3,})[ \t]*mermaid(?:[ \t\r]|$)/i.test(raw)) return null
    const ending = raw.endsWith('\r') ? '\r' : ''
    const stripped = raw
      .slice(0, raw.length - ending.length)
      .replace(/(^|[ \t])(?:w|h):\d{1,4}%?(?=[ \t]|$)/gi, '')
      .replace(/[ \t]+$/, '')
    return `${stripped}${width ? ` ${width}` : ''}${ending}`
  }
  if (!raw.startsWith('![')) return null
  let depth = 1
  let end = 2
  for (; end < raw.length; end++) {
    if (raw[end] === '\\') {
      end++
      continue
    }
    if (raw[end] === '[') depth++
    if (raw[end] === ']' && --depth === 0) break
  }
  if (raw[end] !== ']' || raw[end + 1] !== '(' || !raw.endsWith(')'))
    return null
  return `![${withSize(raw.slice(2, end), width)}]${raw.slice(end + 1)}`
}

export function useNotePreview(
  target: Ref<HTMLElement | null>,
  onRender: (noteId: string, body: string) => void = () => undefined,
) {
  const library = reactive(useNoteList())
  const settings = reactive(useEditorSettings())
  const ui = useUiStore()
  const copyCode = useCopyCode()
  const sync = reactive(useFolderSync())
  let version = 0
  let requested = { id: '', body: '' }
  let timer: ReturnType<typeof setTimeout> | undefined

  function refresh(immediate: boolean) {
    clearTimeout(timer)
    if (ui.view === 'edit' || !library.selectedNote) {
      settings.clearPreview()
      return
    }
    const { id, body } = library.selectedNote
    timer = setTimeout(
      () => {
        requested = { id, body }
        void settings.renderPreview(id, body)
      },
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
      onRender(noteId, requested.id === noteId ? requested.body : '')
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
                marker,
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
  return {
    refresh: () => {
      settings.clearPreview()
      refresh(true)
    },
  }
}
