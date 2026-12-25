import { Prec } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import { clipboardService } from '../services/clipboard/clipboardService'
import type * as VimModule from '@replit/codemirror-vim'

const unanswered = () =>
  new Promise<undefined>((resolve) =>
    setTimeout(() => resolve(undefined), 1000),
  )

export function installVimClipboard(
  module: typeof VimModule,
  view: EditorView,
  enabled: () => boolean,
  noteId: () => string | null,
) {
  const controller = module.Vim.getRegisterController()
  const original = controller.pushText
  let disposed = false
  let generation = 0
  let write = Promise.resolve()
  let pending: Promise<void> | undefined
  let last: { text: string; linewise: boolean; blockwise: boolean } | undefined
  let queued: KeyboardEventInit[] | undefined
  let queuedNote: string | null = null
  let replaying = false

  function replay() {
    const keys = queued
    const id = queuedNote
    queued = undefined
    if (!keys || disposed || !enabled() || id !== noteId() || !view.hasFocus)
      return
    replaying = true
    try {
      for (const key of keys) {
        const target = view.contentDOM
        const event = new KeyboardEvent('keydown', {
          ...key,
          bubbles: true,
          cancelable: true,
        })
        target.dispatchEvent(event)
        const vim = module.getCM(view)?.state.vim
        if (
          !event.defaultPrevented &&
          vim?.insertMode &&
          !key.ctrlKey &&
          !key.metaKey &&
          !key.altKey &&
          key.key &&
          [...key.key].length === 1
        ) {
          document.execCommand('insertText', false, key.key)
        }
      }
    } finally {
      replaying = false
    }
  }

  const wrapped: typeof original = function (
    name,
    operator,
    text,
    linewise,
    blockwise,
  ) {
    original.call(controller, name, operator, text, linewise, blockwise)
    if (!disposed && enabled() && !name) {
      generation++
      pending = undefined
      last = { text, linewise: !!linewise, blockwise: !!blockwise }
      write = write
        .then(() =>
          disposed || !enabled() ? undefined : clipboardService.write(text),
        )
        .then(() => undefined)
        .catch(() => undefined)
    }
  }
  controller.pushText = wrapped

  function refresh() {
    if (disposed || !enabled() || !view.hasFocus) return
    const id = noteId()
    const request = ++generation
    const read = write.then(() => clipboardService.read())
    const task = Promise.race([read, unanswered()])
      .then((text) => {
        if (text === undefined) {
          write = Promise.resolve()
          return
        }
        if (
          disposed ||
          !enabled() ||
          request !== generation ||
          id !== noteId() ||
          !view.hasFocus
        )
          return
        const same = last?.text === text
        controller.unnamedRegister.setText(
          text,
          same ? last!.linewise : text.endsWith('\n'),
          same ? last!.blockwise : false,
        )
      })
      .catch(() => undefined)
      .finally(() => {
        if (pending === task) {
          pending = undefined
          replay()
        }
      })
    pending = task
  }
  const afterCopy = () => setTimeout(refresh, 0)
  window.addEventListener('focus', refresh)
  document.addEventListener('copy', afterCopy)
  document.addEventListener('cut', afterCopy)
  window.addEventListener('dotnote:clipboard-changed', refresh)

  const extension = Prec.highest(
    EditorView.domEventHandlers({
      focus() {
        refresh()
        return false
      },
      keydown(event, current) {
        if (disposed || !enabled() || replaying || event.isComposing)
          return false
        const vim = module.getCM(current)?.state.vim
        const paste =
          vim &&
          !vim.insertMode &&
          !event.ctrlKey &&
          !event.altKey &&
          !event.metaKey &&
          (event.key === 'p' || event.key === 'P') &&
          !vim.inputState.registerName &&
          !vim.inputState.operator &&
          !vim.inputState.keyBuffer.length
        if (!queued && (!pending || !paste)) return false
        if (!queued) {
          queued = []
          queuedNote = noteId()
        }
        queued.push({
          key: event.key,
          code: event.code,
          location: event.location,
          ctrlKey: event.ctrlKey,
          shiftKey: event.shiftKey,
          altKey: event.altKey,
          metaKey: event.metaKey,
          repeat: event.repeat,
        })
        return true
      },
    }),
  )
  return {
    extension,
    dispose() {
      disposed = true
      generation++
      queued = undefined
      window.removeEventListener('focus', refresh)
      document.removeEventListener('copy', afterCopy)
      document.removeEventListener('cut', afterCopy)
      window.removeEventListener('dotnote:clipboard-changed', refresh)
      if (controller.pushText === wrapped) controller.pushText = original
    },
  }
}
