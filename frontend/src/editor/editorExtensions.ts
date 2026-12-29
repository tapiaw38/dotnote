import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
import {
  markdown,
  markdownKeymap,
  markdownLanguage,
} from '@codemirror/lang-markdown'
import { EditorState, Prec, type Extension } from '@codemirror/state'
import {
  crosshairCursor,
  drawSelection,
  EditorView,
  keymap,
  placeholder,
  rectangularSelection,
  scrollPastEnd,
} from '@codemirror/view'
import { agentChanges } from './agentChanges'
import { mdAlerts } from './alerts'
import { copyText } from './copyLink'
import { doubleClickLine } from './lineSelection'
import type { EditorCallbacks, EditorSession } from './editor.types'
import type { createEditorSettings } from './editorSettings'
import { format } from './format'
import type { createGutterController } from './gutterController'
import { fencedLanguages, palette } from './highlight'
import { imageToolbar } from './imageToolbar'
import { selectedLines } from './lineLinks'
import { listKeys } from './listKeys'
import { noteDrop } from './noteDrop'
import { mdPresentation } from './presentation'
import { selectionToolbar } from './selectionToolbar'
import { tableKeys } from './tableKeys'
import { urlPaste } from './urlPaste'
import type { createVimController } from './vimController'

const caretBlinkFrames = {
  '40%, 90%': { opacity: '1' },
  '60%, 70%': { opacity: '0' },
}

const caretTheme = EditorView.theme({
  '&.cm-focused > .cm-scroller > .cm-cursorLayer': {
    animationTimingFunction: 'ease',
  },
  '@keyframes cm-blink': caretBlinkFrames,
  '@keyframes cm-blink2': caretBlinkFrames,
})

type Deps = {
  session: EditorSession
  callbacks: EditorCallbacks
  autoExtension: Extension
  suggestionsExtension: Extension
  vim: ReturnType<typeof createVimController>
  gutter: ReturnType<typeof createGutterController>
  settings: ReturnType<typeof createEditorSettings>
  lineLink: (from: number, to: number) => string
  view: () => EditorView
}

function extensionsFor(deps: Deps): Extension[] {
  const { session, autoExtension, vim, gutter, settings, lineLink, view } = deps
  const { change, editWithAI, resolveNoteLink, pasteLinks } = deps.callbacks
  return [
    gutter.extension(),
    ...(session.activeId === null
      ? []
      : selectionToolbar(editWithAI, (view) =>
          copyText(lineLink(...selectedLines(view.state))),
        )),
    keymap.of([
      {
        key: 'Mod-b',
        run: (view) =>
          !(vim.commands(view) && view.state.selection.main.empty) &&
          format(view, 'bold'),
      },
      { key: 'Mod-i', run: (view) => format(view, 'italic') },
      { key: 'Mod-Shift-`', run: (view) => format(view, 'code') },
      ...vim.leaveToVim(defaultKeymap),
      ...historyKeymap,
    ]),
    tableKeys((view) => !vim.commands(view)),
    listKeys((view) => !vim.commands(view)),
    Prec.high(keymap.of(vim.leaveToVim(markdownKeymap))),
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
    settings.tableBarExtension(),
    imageToolbar(),
    settings.imagesExtension(),
    vim.extension(),
    deps.suggestionsExtension,
    history(),
    drawSelection(),
    EditorState.allowMultipleSelections.of(true),
    rectangularSelection(),
    crosshairCursor(),
    doubleClickLine,
    caretTheme,
    gutter.scrollCaret(view),
    scrollPastEnd(),
    gutter.lineStyleExtension(),
    placeholder('Start writing in Markdown…'),
    settings.wrappingExtension(),
    settings.attributesExtension(),
    noteDrop(resolveNoteLink),
    EditorView.updateListener.of((update) => {
      if (
        update.docChanged &&
        session.activeId !== null &&
        !session.applyingRemote
      ) {
        change(session.activeId, update.state.doc.toString())
      }
    }),
  ]
}

export const createEditorState = (doc: string, deps: Deps) =>
  EditorState.create({ doc, extensions: extensionsFor(deps) })
