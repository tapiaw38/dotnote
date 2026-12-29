import type { EditorView } from '@codemirror/view'

export function createVimIndicator(
  vimModule: () => typeof import('@replit/codemirror-vim') | undefined,
) {
  let element: HTMLDivElement | undefined

  const watch = (view: EditorView) => {
    const cm = vimModule()?.getCM(view)
    if (!cm || !element) return
    const update = () => {
      if (!element) return
      const vim = cm.state.vim
      const mode = vim?.insertMode
        ? 'INSERT'
        : vim?.visualMode
          ? 'VISUAL'
          : 'NORMAL'
      element.textContent = mode
      element.dataset.vimMode = mode.toLowerCase()
      element.hidden = false
    }
    cm.on('vim-mode-change', update)
    update()
  }

  return {
    watch,
    attach(view: EditorView) {
      if (element) return
      element = document.createElement('div')
      element.className = 'vim-mode-indicator'
      view.dom.append(element)
    },
    hide() {
      if (element) element.hidden = true
    },
    remove() {
      element?.remove()
    },
  }
}
