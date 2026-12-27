import {
  defaultKeymap,
  history,
  historyKeymap,
  isolateHistory,
  redo,
  selectAll,
  undo,
} from '@codemirror/commands'
import {
  markdown,
  markdownKeymap,
  markdownLanguage,
} from '@codemirror/lang-markdown'
import {
  Annotation,
  Compartment,
  EditorState,
  Prec,
  Transaction,
  type Extension,
} from '@codemirror/state'
import {
  selectNextOccurrence,
  selectSelectionMatches,
} from '@codemirror/search'
import {
  crosshairCursor,
  drawSelection,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
  placeholder,
  rectangularSelection,
  scrollPastEnd,
  type KeyBinding,
} from '@codemirror/view'
import type {
  CapturedRange,
  EditorCommand,
  EditorCallbacks,
  EditorPreferences,
  FormatKind,
  MarkdownEditor,
} from './editor.types'
import {
  agentChanges,
  clearAgentChanges,
  showAgentChanges,
  unseenBaseline,
} from './agentChanges'
import { copyMenu, copyText } from './copyLink'
import { format } from './format'
import { fencedLanguages, palette } from './highlight'
import { mdPresentation } from './presentation'
import { enableSelectionDrag } from './dragSelection'
import { doubleClickLine } from './lineSelection'
import { selectionToolbar } from './selectionToolbar'
import { createInlineSuggestions } from './suggestions'
import {
  autocompleteExtension,
  createAutocompleteSources,
  type AutocompleteHooks,
} from './autocomplete'
import { mdAlerts } from './alerts'
import { imageToolbar } from './imageToolbar'
import { inlineImageWidgets } from './imageWidgets'
import { installVimClipboard } from './vimClipboard'
import { installVimMappings } from './vimMappings'
import { installMappedEx, parseAppEx } from './vimEx'
import { tableKeys } from './tableKeys'
import { listKeys } from './listKeys'
import { urlPaste } from './urlPaste'
import { tableToolbar } from './tableToolbar'
import { wrappingExtensions, type WrapMode } from './wrapping'

const caretBlinkFrames = {
  '40%, 90%': { opacity: '1' },
  '60%, 70%': { opacity: '0' },
}
const remoteAnnotation = Annotation.define<boolean>()

const caretTheme = EditorView.theme({
  '&.cm-focused > .cm-scroller > .cm-cursorLayer': {
    animationTimingFunction: 'ease',
  },
  '@keyframes cm-blink': caretBlinkFrames,
  '@keyframes cm-blink2': caretBlinkFrames,
})

export function createMarkdownEditor(
  parent: HTMLElement,
  {
    change,
    suggestions: transport,
    editWithAI,
    resolveNoteLink,
    autocomplete,
    openImage,
    vimEx,
    pasteLinks,
  }: EditorCallbacks,
): MarkdownEditor {
  const suggestions = createInlineSuggestions(transport)
  const autoHooks: AutocompleteHooks = autocomplete ?? {
    noteSuggestions: () => [],
    createNoteFromQuery: async () => null,
    openNote: () => undefined,
    noteLinkText: (note) =>
      `[${note.title || 'Untitled note'}](dotnote:${note.id})`,
  }
  const autoExtension = autocompleteExtension(
    createAutocompleteSources(autoHooks),
  )
  const gutter = new Compartment()
  const wrapping = new Compartment()
  const images = new Compartment()
  const tableBar = new Compartment()
  const vimSlot = new Compartment()
  const lineStyle = new Compartment()
  const attributes = new Compartment()
  let wrapMode: WrapMode = 'unwrap-at-cursor'
  let spellcheck = true
  let vimEnabled = false
  let vimRelative = false
  let vimExtension: Extension = []
  let vimIndicator: HTMLDivElement | undefined
  let vimClipboardEnabled = true
  let vimClipboard: ReturnType<typeof installVimClipboard> | undefined
  let vimGeneration = 0
  let mappings = ''
  let removeMappings: (() => void) | undefined
  let removeMappedEx: (() => void) | undefined
  let vimModule: typeof import('@replit/codemirror-vim') | undefined
  let activeId: string | null = null
  let lines = false
  let activeLine = false
  let cursorScrollMargin = 0
  let applyingRemote = false
  let showImages = true
  let hideTableBar = false

  const scrollCaret = EditorState.transactionExtender.of((tr) => {
    if (!cursorScrollMargin || !tr.scrollIntoView || tr.effects.length)
      return null
    const yMargin = Math.min(
      cursorScrollMargin,
      view.scrollDOM.clientHeight / 3,
    )
    return yMargin > 0
      ? {
          effects: EditorView.scrollIntoView(tr.newSelection.main.head, {
            yMargin,
          }),
        }
      : null
  })

  const selectedLines = ({ doc, selection }: EditorState) => {
    const { from, to } = selection.main
    const last = doc.lineAt(to)
    return [
      doc.lineAt(from).number,
      to > from && last.from === to ? last.number - 1 : last.number,
    ] as const
  }
  const lineLink = (from: number, to: number) => {
    const base =
      (activeId && resolveNoteLink?.(activeId)) ||
      `[Note](dotnote:${activeId ?? ''})`
    const fragment = from === to ? `#L${from}` : `#L${from}-L${to}`
    return `${base.slice(0, -1)}${fragment})`
  }
  const contentAttributes = () =>
    EditorView.contentAttributes.of({
      'aria-label': 'Markdown editor',
      spellcheck: String(spellcheck),
    })
  const gutterExtensions = () => {
    if (!lines) return []
    const formatNumber = (lineNo: number, state: EditorState) => {
      if (vimEnabled && vimRelative) {
        const current = state.doc.lineAt(state.selection.main.head).number
        return String(Math.abs(lineNo - current))
      }
      return String(lineNo)
    }
    return [
      lineNumbers({
        formatNumber,
        domEventHandlers: {
          contextmenu(gutterView, block, event) {
            event.preventDefault()
            const { doc, selection } = gutterView.state
            const clicked = doc.lineAt(block.from).number
            const [from, to] = selection.main.empty
              ? [clicked, clicked]
              : selectedLines(gutterView.state)
            const range = [
              Math.min(from, clicked),
              Math.max(to, clicked),
            ] as const
            const mouse = event as MouseEvent
            copyMenu(
              mouse.clientX,
              mouse.clientY,
              range[0] === range[1]
                ? `Copy link to line ${range[0]}`
                : `Copy link to lines ${range[0]}–${range[1]}`,
              lineLink(...range),
            )
            return true
          },
        },
      }),
      ...(activeLine ? [highlightActiveLineGutter()] : []),
    ]
  }

  const vimCommands = (view: EditorView) =>
    vimEnabled && !vimModule?.getCM(view)?.state.vim?.insertMode
  const leaveToVim = (bindings: readonly KeyBinding[]) =>
    bindings.map((binding) => {
      const { run } = binding
      return run && /^(Enter|Backspace)$/.test(binding.key ?? '')
        ? {
            ...binding,
            run: (view: EditorView) => !vimCommands(view) && run(view),
          }
        : binding
    })

  const imageExtension = () =>
    showImages ? inlineImageWidgets(() => activeId, openImage) : []

  const makeState = (doc: string) =>
    EditorState.create({
      doc,
      extensions: [
        gutter.of(gutterExtensions()),
        ...(activeId === null
          ? []
          : selectionToolbar(editWithAI, (view) =>
              copyText(lineLink(...selectedLines(view.state))),
            )),
        keymap.of([
          {
            key: 'Mod-b',
            run: (view) =>
              !(vimCommands(view) && view.state.selection.main.empty) &&
              format(view, 'bold'),
          },
          { key: 'Mod-i', run: (view) => format(view, 'italic') },
          { key: 'Mod-Shift-`', run: (view) => format(view, 'code') },
          ...leaveToVim(defaultKeymap),
          ...historyKeymap,
        ]),
        tableKeys((view) => !vimCommands(view)),
        listKeys((view) => !vimCommands(view)),
        Prec.high(keymap.of(leaveToVim(markdownKeymap))),
        markdown({
          addKeymap: false,
          base: markdownLanguage,
          codeLanguages: fencedLanguages,
        }),
        palette,
        mdPresentation,
        mdAlerts,
        agentChanges,
        autoExtension,
        pasteLinks ? urlPaste(pasteLinks) : [],
        tableBar.of(hideTableBar ? [] : tableToolbar()),
        imageToolbar(),
        images.of(imageExtension()),
        vimSlot.of(vimExtension),
        suggestions.extension,
        history(),
        drawSelection(),
        EditorState.allowMultipleSelections.of(true),
        rectangularSelection(),
        crosshairCursor(),
        doubleClickLine,
        caretTheme,
        scrollCaret,
        scrollPastEnd(),
        lineStyle.of(activeLine ? highlightActiveLine() : []),
        placeholder('Start writing in Markdown…'),
        wrapping.of(
          wrappingExtensions({
            wrap: wrapMode !== 'off',
            wrapMode,
            spellcheck,
            highlightActiveLine: activeLine,
            cursorScrollMargin,
          }),
        ),
        attributes.of(contentAttributes()),
        EditorView.domEventHandlers({
          dragover(event) {
            if (
              event.dataTransfer?.types.includes('application/x-dotnote-note')
            ) {
              event.preventDefault()
              if (event.dataTransfer) event.dataTransfer.dropEffect = 'copy'
            }
            return false
          },
          drop(event, view) {
            if (event.dataTransfer?.types.includes('Files')) return true
            const id = event.dataTransfer?.getData('application/x-dotnote-note')
            if (!id) return false
            event.preventDefault()
            const pos =
              view.posAtCoords({ x: event.clientX, y: event.clientY }) ??
              view.state.selection.main.head
            const text = resolveNoteLink?.(id) ?? `[Note](dotnote:${id})`
            view.dispatch({
              changes: { from: pos, insert: text },
              selection: { anchor: pos + text.length },
              userEvent: 'input.drop',
            })
            view.focus()
            return true
          },
        }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged && activeId !== null && !applyingRemote) {
            change(activeId, update.state.doc.toString())
          }
        }),
      ],
    })

  const view: EditorView = new EditorView({ parent, state: makeState('') })

  const disableSelectionDrag = enableSelectionDrag(view)
  const handleVimEx = (event: KeyboardEvent) => {
    if (
      !vimEnabled ||
      event.key !== 'Enter' ||
      !(event.target instanceof HTMLInputElement) ||
      !event.target.closest('.cm-vim-panel')
    )
      return
    const panel = event.target.closest('.cm-vim-panel')
    if (!panel?.textContent?.startsWith(':')) return
    const match = parseAppEx(event.target.value)
    if (!match) return
    event.preventDefault()
    event.stopImmediatePropagation()
    event.target.dispatchEvent(
      new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      }),
    )
    vimEx?.(match.command, match.args)
  }

  const watchVimMode = () => {
    const cm = vimModule?.getCM(view)
    if (!cm || !vimIndicator) return
    const update = () => {
      if (!vimIndicator) return
      const vim = cm.state.vim
      const mode = vim?.insertMode
        ? 'INSERT'
        : vim?.visualMode
          ? 'VISUAL'
          : 'NORMAL'
      vimIndicator.textContent = mode
      vimIndicator.dataset.vimMode = mode.toLowerCase()
      vimIndicator.hidden = false
    }
    cm.on('vim-mode-change', update)
    update()
  }

  return {
    setNote(id, body = '', reload = false) {
      if (activeId === id && !reload) return
      suggestions.invalidate()
      activeId = id
      view.setState(makeState(body))
      watchVimMode()
      view.scrollDOM.scrollTop = 0
    },
    applyRemote(id, body) {
      if (activeId !== id || applyingRemote) return false
      const current = view.state.doc.toString()
      if (current === body) return true
      let prefix = 0
      const maxPrefix = Math.min(current.length, body.length)
      while (prefix < maxPrefix && current[prefix] === body[prefix]) prefix++
      if (prefix > 0 && prefix < current.length && prefix < body.length) {
        const code = current.charCodeAt(prefix - 1)
        if (code >= 0xd800 && code <= 0xdbff) prefix--
      }
      let suffix = 0
      const maxSuffix = Math.min(current.length - prefix, body.length - prefix)
      while (
        suffix < maxSuffix &&
        current[current.length - 1 - suffix] === body[body.length - 1 - suffix]
      )
        suffix++
      if (suffix > 0) {
        const code = body.charCodeAt(body.length - suffix)
        if (code >= 0xdc00 && code <= 0xdfff) suffix--
      }
      const from = prefix
      const to = current.length - suffix
      const insert = body.slice(prefix, body.length - suffix)
      applyingRemote = true
      try {
        view.dispatch({
          changes: { from, to, insert },
          annotations: [
            Transaction.addToHistory.of(true),
            isolateHistory.of('full'),
            remoteAnnotation.of(true),
          ],
        })
      } finally {
        applyingRemote = false
      }
      return true
    },
    showChanges(previous, jump = false) {
      showAgentChanges(view, previous, jump)
    },
    clearChanges() {
      clearAgentChanges(view)
    },
    pendingChanges() {
      const previous = unseenBaseline(view)
      return previous === null || activeId === null
        ? null
        : { id: activeId, previous }
    },
    setLineNumbers(enabled) {
      if (lines === enabled) return
      lines = enabled
      view.dispatch({ effects: gutter.reconfigure(gutterExtensions()) })
    },
    setPreferences(preferences: EditorPreferences) {
      vimClipboardEnabled = preferences.vimSystemClipboard !== false
      const nextMappings = preferences.vimMappings ?? ''
      if (mappings !== nextMappings) {
        mappings = nextMappings
        removeMappings?.()
        removeMappings =
          vimEnabled && vimModule
            ? installVimMappings(vimModule.Vim, mappings)
            : undefined
      }
      cursorScrollMargin = preferences.cursorScrollMargin
      view.requestMeasure()
      const nextImages = preferences.inlineImageWidgets !== false
      if (showImages !== nextImages) {
        showImages = nextImages
        view.dispatch({
          effects: images.reconfigure(imageExtension()),
        })
      }
      const nextHidden = preferences.hideTableToolbar === true
      if (hideTableBar !== nextHidden) {
        hideTableBar = nextHidden
        view.dispatch({
          effects: tableBar.reconfigure(hideTableBar ? [] : tableToolbar()),
        })
      }
      const nextMode: WrapMode =
        preferences.wrapMode ?? (preferences.wrap ? 'all' : 'off')
      if (
        wrapMode === nextMode &&
        spellcheck === preferences.spellcheck &&
        activeLine === preferences.highlightActiveLine
      ) {
        return
      }
      wrapMode = nextMode
      spellcheck = preferences.spellcheck
      activeLine = preferences.highlightActiveLine
      view.dispatch({
        effects: [
          wrapping.reconfigure(
            wrappingExtensions({
              wrap: wrapMode !== 'off',
              wrapMode,
              spellcheck,
              highlightActiveLine: activeLine,
              cursorScrollMargin,
            }),
          ),
          attributes.reconfigure(contentAttributes()),
          lineStyle.reconfigure(activeLine ? highlightActiveLine() : []),
          gutter.reconfigure(gutterExtensions()),
        ],
      })
    },
    refreshImages() {
      view.dispatch({ effects: images.reconfigure([]) })
      view.dispatch({ effects: images.reconfigure(imageExtension()) })
    },
    setSuggestions(enabled) {
      suggestions.setEnabled(view, enabled)
    },
    async setVim(enabled, relative = false) {
      vimRelative = relative
      const generation = ++vimGeneration
      if (enabled) {
        const module = await import('@replit/codemirror-vim')
        if (generation !== vimGeneration) return
        if (!vimEnabled) {
          view.dom.addEventListener('keydown', handleVimEx, true)
          vimModule = module
          removeMappedEx = installMappedEx(module, vimEx)
          removeMappings = installVimMappings(module.Vim, mappings)
          vimClipboard = installVimClipboard(
            module,
            view,
            () => vimClipboardEnabled,
            () => activeId,
          )
          vimExtension = [vimClipboard.extension, module.vim()]
          vimEnabled = true
          view.dispatch({ effects: vimSlot.reconfigure(vimExtension) })
          if (!vimIndicator) {
            vimIndicator = document.createElement('div')
            vimIndicator.className = 'vim-mode-indicator'
            view.dom.append(vimIndicator)
          }
          watchVimMode()
        }
      } else if (vimEnabled) {
        view.dom.removeEventListener('keydown', handleVimEx, true)
        removeMappedEx?.()
        removeMappedEx = undefined
        removeMappings?.()
        removeMappings = undefined
        vimModule = undefined
        vimClipboard?.dispose()
        vimClipboard = undefined
        vimEnabled = false
        vimExtension = []
        view.dispatch({ effects: vimSlot.reconfigure([]) })
        if (vimIndicator) vimIndicator.hidden = true
      }
      view.dispatch({ effects: gutter.reconfigure(gutterExtensions()) })
    },
    focus() {
      view.focus()
    },
    getBody() {
      return view.state.doc.toString()
    },
    goToLine(number) {
      const line = view.state.doc.line(
        Math.max(1, Math.min(number, view.state.doc.lines)),
      )
      view.dispatch({
        selection: { anchor: line.from },
        effects: EditorView.scrollIntoView(line.from, { y: 'center' }),
      })
      view.focus()
    },
    selectLines(from, to) {
      const lines = view.state.doc.lines
      const start = Math.max(1, Math.min(from, lines))
      const end = Math.max(start, Math.min(to, lines))
      const first = view.state.doc.line(start)
      const last = view.state.doc.line(end)
      view.dispatch({
        selection: { anchor: first.from, head: last.to },
        effects: EditorView.scrollIntoView(first.from, { y: 'center' }),
      })
      view.focus()
    },
    insert(text) {
      if (activeId === null) return
      view.dispatch(view.state.replaceSelection(text), { userEvent: 'input' })
      view.focus()
    },
    typeText(text) {
      if (activeId === null) return
      view.focus()
      view.dispatch({
        ...view.state.replaceSelection(text),
        userEvent: 'input.type',
      })
    },
    insertBlock(text) {
      if (activeId === null) return
      const doc = view.state.doc
      const at = doc.lineAt(view.state.selection.main.to).to
      const before = at && doc.sliceString(at - 1, at) !== '\n' ? '\n\n' : ''
      const after =
        at === doc.length || doc.sliceString(at, at + 1) !== '\n' ? '\n' : ''
      const insert = before + text + after
      view.dispatch({
        changes: { from: at, insert },
        selection: { anchor: at + insert.length },
        annotations: isolateHistory.of('full'),
        scrollIntoView: true,
        userEvent: 'input',
      })
      view.focus()
    },
    format(kind: FormatKind) {
      if (activeId !== null && format(view, kind)) view.focus()
    },
    undo() {
      undo(view)
      view.focus()
    },
    redo() {
      redo(view)
      view.focus()
    },
    command(name: EditorCommand) {
      view.focus()
      if (name === 'selectNextOccurrence') {
        selectNextOccurrence(view)
      } else if (name === 'selectAllOccurrences') {
        selectSelectionMatches(view)
      } else if (name === 'selectAll') {
        selectAll(view)
      } else if (name === 'delete') {
        view.dispatch(view.state.replaceSelection(''), {
          userEvent: 'delete.selection',
        })
      } else if (name === 'paste') {
        void navigator.clipboard
          .readText()
          .then((text) =>
            view.dispatch(view.state.replaceSelection(text), {
              userEvent: 'input.paste',
            }),
          )
          .catch(() => undefined)
      } else {
        document.execCommand(name)
      }
    },
    captureRange(): CapturedRange | null {
      if (activeId === null || view.state.selection.ranges.length !== 1)
        return null
      const { from, to } = view.state.selection.main
      const doc = view.state.doc
      return { id: activeId, doc, from, to, text: doc.sliceString(from, to) }
    },
    applyRange(target, text) {
      if (!target || target.id !== activeId || view.state.doc !== target.doc)
        return false
      view.dispatch({
        changes: { from: target.from, to: target.to, insert: text },
        selection: { anchor: target.from + text.length },
        annotations: isolateHistory.of('full'),
        scrollIntoView: true,
        userEvent: 'input',
      })
      view.focus()
      return true
    },
    destroy() {
      vimGeneration++
      removeMappedEx?.()
      removeMappings?.()
      vimClipboard?.dispose()
      view.dom.removeEventListener('keydown', handleVimEx, true)
      suggestions.invalidate()
      vimIndicator?.remove()
      disableSelectionDrag()
      view.destroy()
    },
  }
}
