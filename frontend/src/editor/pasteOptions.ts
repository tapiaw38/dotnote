import { isolateHistory } from '@codemirror/commands'
import { EditorView } from '@codemirror/view'
import type { PasteLinks } from './editor.types'
import {
  type Pasted,
  closeOffer,
  startRequest,
  requests,
  unchanged,
  endRequest,
} from './pasteOffer'
import { titleLink, snippetBlock } from './pasteText'

const gitHubLines =
  /^https?:\/\/github\.com\/[^/\s]+\/[^/\s]+\/blob\/[^\s#]+#L\d+(C\d+)?(-L\d+(C\d+)?)?$/i

function useOption(
  view: EditorView,
  pasted: Pasted,
  build: (target: Pasted) => Promise<string | null>,
) {
  const key = Symbol()
  view.dispatch({
    effects: [closeOffer.of(null), startRequest.of({ key, pasted })],
  })
  void build(pasted).then((text) => {
    if (!view.dom.isConnected) return
    const target = view.state.field(requests, false)?.get(key)
    if (!target) return
    const changes =
      text !== null && unchanged(view.state, target)
        ? { from: target.from, to: target.to, insert: text }
        : undefined
    view.dispatch({
      changes,
      effects: endRequest.of(key),
      annotations: isolateHistory.of('full'),
      userEvent: changes ? 'input.complete' : undefined,
    })
  })
}

const steps: Record<string, number> = { ArrowRight: 1, ArrowLeft: -1 }

function close(view: EditorView) {
  view.dispatch({ effects: closeOffer.of(null) })
  view.focus()
}

function navigate(view: EditorView, event: KeyboardEvent) {
  const buttons = [
    ...(event.currentTarget as HTMLElement).querySelectorAll('button'),
  ]
  const tab = event.key === 'Tab' ? (event.shiftKey ? -1 : 1) : 0
  const step = tab || steps[event.key]
  if (event.key !== 'Escape' && !step) return
  event.preventDefault()
  event.stopPropagation()
  if (!step) return close(view)
  const current = buttons.indexOf(event.target as HTMLButtonElement)
  buttons[(current + step + buttons.length) % buttons.length]!.focus()
}

export function options(
  view: EditorView,
  offered: () => Pasted | null,
  url: string,
  links: PasteLinks,
) {
  const dom = view.dom.ownerDocument.createElement('div')
  dom.className = 'dn-paste-options'
  dom.setAttribute('role', 'group')
  dom.setAttribute('aria-label', 'Pasted link')
  dom.setAttribute('aria-keyshortcuts', 'Alt+Enter')
  dom.addEventListener('mousedown', (event) => event.preventDefault())
  dom.addEventListener('keydown', (event) => navigate(view, event))
  const add = (label: string, run: (pasted: Pasted) => void) => {
    const button = view.dom.ownerDocument.createElement('button')
    button.type = 'button'
    button.textContent = label
    button.addEventListener('click', () => {
      const pasted = offered()
      if (!pasted) return
      run(pasted)
      view.focus()
    })
    dom.append(button)
  }
  add('Keep URL', () => close(view))
  add('Use page title', (pasted) =>
    useOption(view, pasted, async (target) => {
      const title = await links.title(target.url)
      return title ? titleLink(title, target.url) : null
    }),
  )
  if (gitHubLines.test(url))
    add('Insert code', (pasted) =>
      useOption(view, pasted, async (target) => {
        const snippet = await links.snippet(target.url)
        const current = view.state.doc.length >= target.to
        return snippet && current
          ? snippetBlock(view.state, target, snippet)
          : null
      }),
    )
  return { dom }
}
