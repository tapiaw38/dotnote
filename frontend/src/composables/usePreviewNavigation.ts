import { nextTick, type Ref, type UnwrapNestedRefs } from 'vue'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import { useCodeLinks } from './useCodeLinks'
import { errorMessage } from '../utils/errors'
import { parseNoteLink } from '../utils/noteLinks'
import { saveAttachmentAs } from './useAttachments'
import type { useLibrary } from './useLibrary'
import type { useNoteList } from './useNoteList'
import { useNoteNavigation } from './useNoteNavigation'
import type { usePreview } from './usePreview'

type Deps = {
  article: Ref<HTMLElement | null>
  vimMode: () => boolean | undefined
  openFind: () => void
  preview: Pick<
    ReturnType<typeof usePreview>,
    'linkAt' | 'opensOutside' | 'openExternal'
  >
  library: UnwrapNestedRefs<
    ReturnType<typeof useLibrary> & ReturnType<typeof useNoteList>
  >
}

export function usePreviewNavigation(deps: Deps) {
  const { article, vimMode, openFind, library } = deps
  const { linkAt, opensOutside, openExternal } = deps.preview
  const codeLinks = useCodeLinks()
  const modal = useModalStore()
  const ui = useUiStore()
  const { revealHeading, revealLines } = useNoteNavigation()
  let previewG = false

  function resetPreviewKeys() {
    previewG = false
  }

  function onPreviewKeydown(event: KeyboardEvent) {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'f') {
      event.preventDefault()
      event.stopPropagation()
      openFind()
      return
    }
    const target = event.target as Element | null
    if (
      !vimMode() ||
      target !== article.value ||
      event.altKey ||
      event.metaKey ||
      event.isComposing ||
      document.querySelector('dialog[open], [role="dialog"], [role="menu"]')
    ) {
      previewG = false
      return
    }
    const pane = article.value
    if (!pane) return
    let top: number | undefined
    if (event.ctrlKey && !event.shiftKey && event.key.toLowerCase() === 'u')
      top = pane.scrollTop - pane.clientHeight / 2
    else if (
      event.ctrlKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === 'd'
    )
      top = pane.scrollTop + pane.clientHeight / 2
    else if (
      event.ctrlKey &&
      !event.shiftKey &&
      event.key.toLowerCase() === 'b'
    )
      top = pane.scrollTop - pane.clientHeight
    else if (!event.ctrlKey && event.key === 'j') top = pane.scrollTop + 30
    else if (!event.ctrlKey && event.key === 'k') top = pane.scrollTop - 30
    else if (!event.ctrlKey && event.key === 'G') top = pane.scrollHeight
    else if (!event.ctrlKey && event.key === 'g') {
      if (previewG) pane.scrollTop = 0
      previewG = !previewG
      event.preventDefault()
      return
    }
    previewG = false
    if (top !== undefined) {
      event.preventDefault()
      pane.scrollTop = top
    }
  }
  async function openCode(path: string, line: number) {
    const notebookId = library.selectedNote?.notebookId
    if (!notebookId) {
      ui.error = 'Move this note to a notebook to open code links.'
      return
    }
    try {
      await codeLinks.loadEditor()
      if (!codeLinks.options.value.settings.editor) {
        modal.open({ kind: 'preferences', tab: 'editor' })
        return
      }
      const { folder } = await codeLinks.getFolder(notebookId)
      if (!folder && !(await codeLinks.chooseFolder(notebookId))) return
      await codeLinks.open(notebookId, path, line)
    } catch {
      return
    }
  }

  function codeTarget(event: MouseEvent) {
    const target = event.target as Element | null
    const name = target?.closest<HTMLElement>('.md-code-file')
    if (name && article.value?.contains(name)) {
      const pre = name.closest('.md-code')?.querySelector('pre')
      const path = pre?.dataset.filename
      if (path) return { path, line: Number(pre?.dataset.line) || 1 }
    }
    const link = linkAt(event)
    const href = link?.getAttribute('href') ?? ''
    if (!link || !href || /^(?:[a-z][a-z\d+.-]*:|\/|\\|#|\?)/i.test(href))
      return null
    const [path, fragment = ''] = href.split('#', 2)
    const line = fragment.match(/^L(\d+)(?:-L?\d+)?$/i)?.[1]
    try {
      return { path: decodeURIComponent(path), line: Number(line) || 1 }
    } catch {
      return null
    }
  }

  async function follow(event: MouseEvent) {
    const target = codeTarget(event)
    if (target) {
      event.preventDefault()
      await openCode(target.path, target.line)
      return
    }
    const link = linkAt(event)
    if (!link) return
    event.preventDefault()
    const href = link.getAttribute('href') ?? ''
    if (opensOutside(href)) {
      await openExternal(href)
      return
    }
    if (href.startsWith('dotnote-asset:')) {
      try {
        await saveAttachmentAs(href, link.textContent?.trim() || 'attachment')
      } catch (error) {
        ui.error = errorMessage(error)
      }
      return
    }
    if (!(href.startsWith('#') || /^dotnote:/i.test(href))) return
    if (link.matches('.footnote-ref, .footnote-backref')) {
      article.value
        ?.querySelector(`#${CSS.escape(decodeURIComponent(href.slice(1)))}`)
        ?.scrollIntoView({ block: 'center' })
      return
    }
    try {
      if (href.startsWith('#') && library.noteId) {
        await revealHeading(library.noteId, decodeURIComponent(href.slice(1)))
        return
      }
      const destination = parseNoteLink(href)
      if (
        !destination ||
        !library.activeNotes.some((note) => note.id === destination.id)
      ) {
        ui.error = 'Linked note not found or in Trash.'
        return
      }
      if (library.noteId !== destination.id)
        await library.openNote(destination.id)
      if (destination.lines) {
        await nextTick()
        await revealLines(
          destination.id,
          destination.lines.from,
          destination.lines.to,
        )
      } else if (destination.anchor) {
        await revealHeading(destination.id, destination.anchor)
      }
    } catch (error) {
      ui.error = errorMessage(error)
    }
  }

  return { onPreviewKeydown, resetPreviewKeys, follow }
}
