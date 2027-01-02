import { isolateHistory } from '@codemirror/commands'
import { StateField, type EditorState } from '@codemirror/state'
import { EditorView, showTooltip, type Tooltip } from '@codemirror/view'
import {
  imageAtPosition,
  imageAtWidget,
  resizeImage,
  withSize,
} from './imageSize'
import { sizeControls } from '../preview/sizeControls'

const presets = [
  { label: 'Auto', width: '' },
  { label: 'Small', width: 'w:240' },
  { label: 'Half', width: 'w:50%' },
  { label: 'Full', width: 'w:100%' },
]

export function imageToolbar() {
  const resume = EditorView.domEventHandlers({
    pointerdown(event, view) {
      if (
        event.target instanceof Element &&
        !event.target.closest('.cm-image-widget')
      )
        view.dom.classList.remove('dn-image-interacting')
    },
    keydown(event, view) {
      if (event.key !== 'Escape')
        view.dom.classList.remove('dn-image-interacting')
    },
  })
  if (import.meta.env.MODE === 'mobile') return resume
  const tooltip = (state: EditorState): Tooltip | null => {
    if (state.readOnly) return null
    const hit = imageAtPosition(state, state.selection.main.head)
    if (!hit) return null
    return {
      pos: hit.from,
      above: true,
      create(view) {
        const dom = document.createElement('div')
        dom.className = 'dn-image-toolbar'
        dom.setAttribute('role', 'toolbar')
        dom.setAttribute('aria-label', 'Image size')
        dom.addEventListener('mousedown', (event) => event.preventDefault())
        for (const preset of presets) {
          const button = document.createElement('button')
          button.type = 'button'
          button.textContent = preset.label
          button.addEventListener('click', () => {
            const current = imageAtPosition(
              view.state,
              view.state.selection.main.head,
            )
            if (!current || view.state.readOnly) return
            const replacement = `![${withSize(current.alt, preset.width)}]${current.raw.slice(current.alt.length + 3)}`
            view.dispatch({
              changes: {
                from: current.from,
                to: current.to,
                insert: replacement,
              },
              selection: { anchor: current.from + replacement.length },
              userEvent: 'input',
              annotations: isolateHistory.of('full'),
            })
            view.focus()
          })
          dom.append(button)
        }
        return { dom }
      },
    }
  }
  const field = StateField.define<Tooltip | null>({
    create: tooltip,
    update(current, transaction) {
      if (
        transaction.docChanged ||
        !transaction.startState.selection.eq(transaction.state.selection)
      )
        return tooltip(transaction.state)
      return current
    },
    provide: (field) => showTooltip.from(field),
  })
  return [resume, field]
}

export function imageControls(
  view: EditorView,
  widget: HTMLElement,
  ordinal: number,
  expected: string,
  open?: (src: string, alt: string) => void,
) {
  let cleanup: (() => void) | null = null
  const close = () => {
    const stop = cleanup
    cleanup = null
    stop?.()
  }
  const show = (image: HTMLImageElement) => {
    close()
    if (view.state.readOnly || !imageAtWidget(view, widget, ordinal, expected))
      return
    view.dom.classList.add('dn-image-interacting')
    cleanup = sizeControls({
      host: widget,
      target: image,
      openLabel: 'Open image',
      resizable: import.meta.env.MODE !== 'mobile',
      onSize: (width) => {
        resizeImage(view, widget, ordinal, expected, width)
      },
      onOpen: () => open?.(image.getAttribute('src') ?? '', image.alt),
      onClose: () => {
        cleanup = null
      },
    })
  }
  const select = (event: MouseEvent) => {
    if (!(event.target instanceof HTMLImageElement)) return
    event.preventDefault()
    event.stopPropagation()
    show(event.target)
  }
  const prevent = (event: MouseEvent) => {
    if (event.target instanceof HTMLImageElement) event.preventDefault()
  }
  widget.addEventListener('mousedown', prevent)
  widget.addEventListener('click', select)
  widget.addEventListener('contextmenu', select)
  return () => {
    close()
    widget.removeEventListener('mousedown', prevent)
    widget.removeEventListener('click', select)
    widget.removeEventListener('contextmenu', select)
  }
}
