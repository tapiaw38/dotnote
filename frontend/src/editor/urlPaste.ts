import { isolateHistory } from '@codemirror/commands'
import { ensureSyntaxTree } from '@codemirror/language'
import {
  Prec,
  StateEffect,
  StateField,
  type EditorState,
  type Transaction,
} from '@codemirror/state'
import { EditorView, keymap, showTooltip, type Tooltip } from '@codemirror/view'
import type { CodeSnippet } from '../types/webpage'
import type { PasteLinks } from './editor.types'
import { fileLanguage } from './fenceLanguage'

const singleURL = /^https?:\/\/[^\s<>"`]+$/i
const gitHubLines =
  /^https?:\/\/github\.com\/[^/\s]+\/[^/\s]+\/blob\/[^\s#]+#L\d+(C\d+)?(-L\d+(C\d+)?)?$/i
const literalContexts = /Code|Link|Image|Comment|HTML/
const precededByMarkup = /[(<"'![]$/
const containerPrefix =
  /^(?:[ \t]*>[ \t]?|[ \t]*(?:[-+*]|\d{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?|[ \t]+)*/
const parseBudget = 100

type Pasted = { from: number; to: number; url: string; after: string }
type Offer = Pasted & { id: object }

const closeOffer = StateEffect.define<null>()
const startRequest = StateEffect.define<{ key: symbol; pasted: Pasted }>()
const endRequest = StateEffect.define<symbol>()

function inLiteralContext(state: EditorState, from: number, to: number) {
  const tree = ensureSyntaxTree(state, to, parseBudget)
  for (let node = tree?.resolveInner(from, 1) ?? null; node; node = node.parent)
    if (literalContexts.test(node.name)) return true
  return false
}

function pastedURL(transaction: Transaction): Pasted | null {
  const { selection } = transaction.startState
  if (!transaction.isUserEvent('input.paste') || !transaction.docChanged)
    return null
  if (selection.ranges.length !== 1 || !selection.main.empty) return null
  const inserted: Pasted[] = []
  transaction.changes.iterChanges((_fromA, _toA, from, to, text) => {
    inserted.push({ from, to, url: text.toString(), after: '' })
  })
  const [change] = inserted
  if (inserted.length !== 1 || !change || !singleURL.test(change.url))
    return null
  const { state } = transaction
  const line = state.doc.lineAt(change.from)
  const before = line.text.slice(0, change.from - line.from)
  if (precededByMarkup.test(before)) return null
  if (inLiteralContext(state, change.from, change.to)) return null
  return { ...change, after: state.sliceDoc(change.to, change.to + 1) }
}

function mapped(pasted: Pasted, transaction: Transaction): Pasted {
  return {
    ...pasted,
    from: transaction.changes.mapPos(pasted.from, 1),
    to: Math.max(
      transaction.changes.mapPos(pasted.from, 1),
      transaction.changes.mapPos(pasted.to, -1),
    ),
  }
}

const requests = StateField.define<ReadonlyMap<symbol, Pasted>>({
  create: () => new Map(),
  update(value, transaction) {
    let next = value
    if (transaction.docChanged && value.size)
      next = new Map(
        [...value].map(([key, pasted]) => [key, mapped(pasted, transaction)]),
      )
    for (const effect of transaction.effects) {
      if (effect.is(startRequest))
        next = new Map(next).set(effect.value.key, effect.value.pasted)
      if (effect.is(endRequest)) {
        const remaining = new Map(next)
        remaining.delete(effect.value)
        next = remaining
      }
    }
    return next
  },
})

function unchanged(state: EditorState, { from, to, url, after }: Pasted) {
  const next = state.sliceDoc(to, to + 1)
  return (
    state.sliceDoc(from, to) === url &&
    (!next || /\s/.test(next) || next === after)
  )
}

export function titleLink(title: string, url: string) {
  const label = title.replace(/[\\`*_[\]<>~$&|]/g, '\\$&')
  const destination = /[()]/.test(url) ? `<${url}>` : url
  return `[${label}](${destination})`
}

export function snippetBlock(
  state: EditorState,
  { from, to, url }: { from: number; to: number; url: string },
  { code, fence, filename, firstLine }: CodeSnippet,
) {
  const line = state.doc.lineAt(from)
  const prefix = containerPrefix.exec(line.text)![0]
  const indent = prefix
    .replace(/\[[ xX]\][ \t]+/g, '')
    .replace(/[-+*]|\d{1,9}[.)]/g, (mark) => ' '.repeat(mark.length))
  const startsLine = from - line.from <= prefix.length
  const name = filename.replace(/\\+$/, '').replace(/"/g, '\\"')
  const block = [
    `${fence}${fileLanguage(filename)} filename="${name}" line=${firstLine}`,
    ...code.split('\n'),
    fence,
    url,
  ].join(`\n${indent}`)
  const lead = startsLine ? '' : `\n${indent}`
  const rest = state.sliceDoc(to, line.to)
  const trail = rest.trim() ? `\n${indent}` : ''
  return lead + block + trail
}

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

function options(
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

export function urlPaste(links: PasteLinks) {
  const creators = new WeakMap<object, Tooltip['create']>()
  const offer = StateField.define<Offer | null>({
    create: () => null,
    update(value, transaction) {
      if (transaction.effects.some((effect) => effect.is(closeOffer)))
        return null
      const pasted = pastedURL(transaction)
      if (pasted) return { ...pasted, id: {} }
      if (!value) return null
      if (transaction.selection || transaction.isUserEvent('input')) return null
      if (transaction.isUserEvent('delete')) return null
      if (!transaction.docChanged) return value
      const next = { ...mapped(value, transaction), id: value.id }
      return unchanged(transaction.state, next) ? next : null
    },
    provide: (field) =>
      showTooltip.computeN([field], (state): Tooltip[] => {
        const pasted = state.field(field)
        if (!pasted) return []
        const create =
          creators.get(pasted.id) ??
          ((view: EditorView) =>
            options(view, () => view.state.field(field), pasted.url, links))
        creators.set(pasted.id, create)
        return [{ pos: pasted.to, create }]
      }),
  })
  const offerKey = (key: string, run: (view: EditorView) => boolean) => ({
    key,
    run: (view: EditorView) => Boolean(view.state.field(offer)) && run(view),
  })
  return [
    requests,
    offer,
    Prec.highest(
      keymap.of([
        offerKey('Alt-Enter', (view) => {
          const first = view.dom.querySelector<HTMLElement>(
            '.dn-paste-options button',
          )
          first?.focus()
          return Boolean(first)
        }),
        offerKey('Escape', (view) => {
          view.dispatch({ effects: closeOffer.of(null) })
          return false
        }),
      ]),
    ),
  ]
}
