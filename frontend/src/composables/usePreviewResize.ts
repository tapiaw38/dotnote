import { isolateHistory } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import { onBeforeUnmount, reactive, watch, type Ref } from 'vue'
import { sizeControls } from '../preview/sizeControls'
import { useNoteList } from './useNoteList'
import { useNoteSave } from './useNoteSave'
import { replacePreviewSize } from './useNotePreview'

export function usePreviewResize(
  article: Ref<HTMLElement | null>,
  open: (target: HTMLElement) => void,
  refresh: () => void,
) {
  const library = reactive(useNoteList())
  const save = useNoteSave()
  let rendered = { id: '', body: '' }
  let dismiss: (() => void) | undefined
  let pointer: { x: number; y: number; moved: boolean } | undefined
  let longPress: ReturnType<typeof setTimeout> | undefined
  let held = false

  function close() {
    const previous = dismiss
    dismiss = undefined
    previous?.()
    clearTimeout(longPress)
  }
  function onRender(id: string, body: string) {
    close()
    rendered = { id, body }
  }

  function selected(target: EventTarget | null) {
    if (!(target instanceof Element)) return null
    const item = target.closest<HTMLElement>(
      '.mermaid-diagram[data-md-start][data-md-end], .dn-remote-image[data-md-start][data-md-end], img[data-md-start][data-md-end]',
    )
    if (!item || !article.value?.contains(item)) return null
    if (item.classList.contains('dn-remote-image'))
      return item.querySelector<HTMLImageElement>('img') ? item : null
    return item
  }

  function view() {
    const node = document.querySelector<HTMLElement>('#body .cm-editor')
    return node ? EditorView.findFromDOM(node) : null
  }

  function editable() {
    const note = library.selectedNote
    return Boolean(
      note &&
      !note.deletedAt &&
      !library.collection &&
      note.id === rendered.id &&
      !view()?.state.readOnly,
    )
  }

  function write(item: HTMLElement, width: string) {
    const note = library.selectedNote
    const start = Number(item.dataset.mdStart)
    const end = Number(item.dataset.mdEnd)
    if (
      !editable() ||
      !note ||
      !Number.isInteger(start) ||
      !Number.isInteger(end) ||
      start < 0 ||
      end <= start ||
      end > rendered.body.length
    )
      return
    const expected = rendered.body.slice(start, end)
    const next = replacePreviewSize(
      expected,
      item.classList.contains('mermaid-diagram'),
      width,
    )
    if (next === null || note.body.slice(start, end) !== expected)
      return refresh()
    if (next === expected) return
    const editor = view()
    if (editor) {
      const normalized = note.body.replace(/\r\n?/g, '\n')
      if (editor.state.readOnly || editor.state.doc.toString() !== normalized)
        return refresh()
      const from = note.body.slice(0, start).replace(/\r\n?/g, '\n').length
      const to = note.body.slice(0, end).replace(/\r\n?/g, '\n').length
      editor.dispatch({
        changes: { from, to, insert: next.replace(/\r\n?/g, '\n') },
        userEvent: 'input',
        annotations: isolateHistory.of('full'),
      })
    } else
      save.editBody(
        note.id,
        note.body.slice(0, start) + next + note.body.slice(end),
      )
  }

  function show(item: HTMLElement) {
    if (!editable()) return
    const target = item.classList.contains('dn-remote-image')
      ? item.querySelector<HTMLElement>('img')
      : item
    const parent = item.parentElement
    const host = parent?.closest('a')?.parentElement ?? parent
    if (!target || !host) return
    close()
    dismiss = sizeControls({
      host,
      target,
      openLabel: item.classList.contains('mermaid-diagram')
        ? 'Open diagram'
        : 'Open image',
      resizable: !document.documentElement.classList.contains('mobile-app'),
      onSize: (width) => write(item, width),
      onOpen: () => open(item),
      onClose: () => {
        dismiss = undefined
      },
    })
  }

  function onClick(event: MouseEvent) {
    if (held) {
      held = false
      event.preventDefault()
      event.stopPropagation()
      return
    }
    if (pointer?.moved) {
      pointer = undefined
      return
    }
    if (event.detail > 1) return
    const item = selected(event.target)
    if (!item) {
      close()
      return
    }
    if (item.closest('a')) return
    show(item)
  }

  function onContextmenu(event: MouseEvent) {
    const item = selected(event.target)
    if (!item || !editable()) return false
    event.preventDefault()
    event.stopPropagation()
    show(item)
    return true
  }

  function onPointerdown(event: PointerEvent) {
    pointer = { x: event.clientX, y: event.clientY, moved: false }
  }
  function onPointermove(event: PointerEvent) {
    if (
      pointer &&
      Math.hypot(event.clientX - pointer.x, event.clientY - pointer.y) > 8
    )
      pointer.moved = true
  }
  function onTouchstart(event: TouchEvent) {
    clearTimeout(longPress)
    held = false
    const item = selected(event.target)
    if (!item || !editable()) return
    longPress = setTimeout(() => {
      held = true
      show(item)
    }, 550)
  }
  function onTouchmove() {
    clearTimeout(longPress)
  }
  function onTouchend() {
    clearTimeout(longPress)
  }

  watch(
    () => [library.noteId, library.collection, library.selectedNote?.deletedAt],
    close,
  )
  onBeforeUnmount(close)
  return {
    onRender,
    close,
    onClick,
    onContextmenu,
    onPointerdown,
    onPointermove,
    onTouchstart,
    onTouchmove,
    onTouchend,
  }
}
