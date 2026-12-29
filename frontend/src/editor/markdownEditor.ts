import { EditorView } from '@codemirror/view'
import type {
  EditorCallbacks,
  EditorPreferences,
  EditorSession,
  MarkdownEditor,
} from './editor.types'
import {
  clearAgentChanges,
  showAgentChanges,
  unseenBaseline,
} from './agentChanges'
import { autocompleteExtension, type AutocompleteHooks } from './autocomplete'
import { createAutocompleteSources } from './autocompleteSources'
import { enableSelectionDrag } from './dragSelection'
import { createEditorCommands } from './editorCommands'
import { createEditorState } from './editorExtensions'
import { createEditorSettings } from './editorSettings'
import { createGutterController } from './gutterController'
import { createLineLink } from './lineLinks'
import { applyRemoteBody } from './remoteBody'
import { createInlineSuggestions } from './suggestions'
import { createVimController } from './vimController'

const silentAutocomplete: AutocompleteHooks = {
  noteSuggestions: () => [],
  createNoteFromQuery: async () => null,
  openNote: () => undefined,
  noteLinkText: (note) =>
    `[${note.title || 'Untitled note'}](dotnote:${note.id})`,
}

export function createMarkdownEditor(
  parent: HTMLElement,
  callbacks: EditorCallbacks,
): MarkdownEditor {
  const session: EditorSession = { activeId: null, applyingRemote: false }
  const suggestions = createInlineSuggestions(callbacks.suggestions)
  const vim = createVimController(session, callbacks.vimEx)
  const lineLink = createLineLink(session, callbacks.resolveNoteLink)
  const gutter = createGutterController(vim, lineLink)
  const settings = createEditorSettings(session, gutter, callbacks.openImage)
  const autoExtension = autocompleteExtension(
    createAutocompleteSources(callbacks.autocomplete ?? silentAutocomplete),
  )
  const makeState = (doc: string) =>
    createEditorState(doc, {
      session,
      callbacks,
      autoExtension,
      suggestionsExtension: suggestions.extension,
      vim,
      gutter,
      settings,
      lineLink,
      view: () => view,
    })

  const view: EditorView = new EditorView({ parent, state: makeState('') })

  const disableSelectionDrag = enableSelectionDrag(view)

  return {
    ...createEditorCommands(view, session),
    setNote(id, body = '', reload = false) {
      if (session.activeId === id && !reload) return
      suggestions.invalidate()
      session.activeId = id
      view.setState(makeState(body))
      vim.watchMode(view)
      view.scrollDOM.scrollTop = 0
    },
    applyRemote: (id, body) => applyRemoteBody(view, session, id, body),
    showChanges(previous, jump = false) {
      showAgentChanges(view, previous, jump)
    },
    clearChanges() {
      clearAgentChanges(view)
    },
    pendingChanges() {
      const previous = unseenBaseline(view)
      return previous === null || session.activeId === null
        ? null
        : { id: session.activeId, previous }
    },
    setLineNumbers: (enabled) => gutter.setLineNumbers(view, enabled),
    setPreferences(preferences: EditorPreferences) {
      vim.setPreferences(
        preferences.vimSystemClipboard !== false,
        preferences.vimMappings ?? '',
      )
      gutter.setCursorScrollMargin(preferences.cursorScrollMargin)
      settings.apply(view, preferences)
    },
    refreshImages: () => settings.refreshImages(view),
    setSuggestions(enabled) {
      suggestions.setEnabled(view, enabled)
    },
    setVim: (enabled, relative = false) =>
      vim.set(view, enabled, relative, () =>
        view.dispatch({ effects: gutter.reconfigure() }),
      ),
    destroy() {
      vim.destroy(view)
      suggestions.invalidate()
      disableSelectionDrag()
      view.destroy()
    },
  }
}
