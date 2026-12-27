import { useLibrary } from './useLibrary'
import { useNoteSave } from './useNoteSave'
import { useNoteList } from './useNoteList'
import { useEditorSettings } from './useEditorSettings'
import { useAi } from './useAi'
import { useFolderSync } from './useFolderSync'
import { errorMessage } from '../utils/errors'
import {
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  shallowRef,
  watch,
  type Ref,
  reactive,
} from 'vue'
import { createMarkdownEditor } from '../editor/markdownEditor'
import type { FormatKind, MarkdownEditor } from '../editor/editor.types'
import { registerEditorBridge, useCommands } from './useCommands'
import { aiService } from '../services/ai/aiService'
import { useUiStore } from '../stores/uiStore'
import { noteLinkText } from '../utils/noteLinks'
import { pickAttachment } from './useAttachments'
import { commandRegistry } from '../menus/commands'
import { useWebPage } from './useWebPage'

export function useMarkdownEditor(host: Ref<HTMLElement | null>) {
  const library = reactive({
    ...useLibrary(),
    ...useNoteSave(),
    ...useNoteList(),
  })
  const settings = reactive(useEditorSettings())
  const ui = useUiStore()
  const ai = reactive(useAi())
  const sync = reactive(useFolderSync())
  const { run } = useCommands()
  const webPage = useWebPage()
  const editor = shallowRef<MarkdownEditor | null>(null)
  const zoom = ref<{ src: string; alt: string } | null>(null)

  function revealAgentChanges(jump = false) {
    const id = library.noteId
    if (!id || !editor.value || ui.view === 'preview') return
    const previous = ui.agentChanges[id]
    if (previous === undefined) return
    if (settings.settings.hideAgentChanges) return ui.forgetAgentChange(id)
    editor.value.showChanges(previous, jump)
    ui.forgetAgentChange(id)
  }

  onMounted(() => {
    if (!host.value) return
    const created = createMarkdownEditor(host.value, {
      suggestions: {
        suggest: (context) => aiService.suggest(context),
        title: () => library.selectedNote?.title ?? '',
        linkedNoteId: () => (ai.linkedContextOn ? library.noteId : null),
        cancel: (id) => aiService.cancelSuggestion(id),
      },
      editWithAI: () => void run('inlineAi'),
      vimEx: (command, args) => {
        if (command === 'w' || command === 'write') {
          void library
            .flushSave()
            .then(() => {
              if (library.saveStatus === 'failed')
                ui.error ||= 'Could not save note.'
            })
            .catch((error) => {
              ui.error = errorMessage(error)
            })
        } else if (
          command === 'n' ||
          command === 'next' ||
          command === 'prev'
        ) {
          const ids = library.scopedNotes.map((note) => note.id)
          const index = ids.indexOf(library.noteId ?? '')
          const next = ids[index + (command === 'prev' ? -1 : 1)]
          if (next) void library.revealNote(next)
        } else if (command === 'p' || command === 'preview') {
          ui.view = ui.view === 'preview' ? 'edit' : 'preview'
          void nextTick(() => {
            if (ui.view === 'preview')
              document.querySelector<HTMLElement>('#preview')?.focus()
            else editor.value?.focus()
          })
        } else if (command === 'side' || command === 'side-by-side') {
          ui.view = ui.view === 'split' ? 'edit' : 'split'
        } else if (command === 'cmd') {
          const id = args.trim()
          if (commandRegistry.some((item) => item.id === id)) void run(id)
          else ui.notify(`Unknown command: ${id}`, 'info')
        }
      },
      resolveNoteLink: (id) => {
        const note = library.allNotes.find((item) => item.id === id)
        return note ? noteLinkText(note) : null
      },
      pasteLinks: webPage,
      openImage: (src, alt) => {
        zoom.value = { src, alt }
      },
      autocomplete: {
        noteSuggestions: (query) => {
          const text = query.toLocaleLowerCase()
          return library.activeNotes
            .filter(
              (note) =>
                !text ||
                `${note.title}\n${note.body}`
                  .toLocaleLowerCase()
                  .includes(text),
            )
            .sort((a, b) => b.updatedAt - a.updatedAt)
            .map((note) => ({
              id: note.id,
              title: note.title,
              body: note.body,
              notebook: library.notebookName(note.notebookId),
            }))
        },
        createNoteFromQuery: async (query) => {
          const created = await library.createLinkedNote(query)
          return created ? { id: created.id, title: created.title } : null
        },
        openNote: (id) => library.openNote(id),
        noteLinkText: (note) => noteLinkText(note),
        pickAttachment,
      },
      change: (id, body) => {
        if (library.noteId === id) library.editBody(id, body)
      },
    })
    editor.value = created
    registerEditorBridge({
      undo: () => created.undo(),
      redo: () => created.redo(),
      command: (name) => created.command(name),
      focus: () => created.focus(),
      goToLine: (line) => created.goToLine(line),
      selectLines: (from, to) => created.selectLines(from, to),
      insert: (text) => created.insert(text),
      insertBlock: (text) => created.insertBlock(text),
      typeText: (text) => created.typeText(text),
      reload: (id, body) => created.setNote(id, body, true),
      captureRange: () => created.captureRange(),
      applyRange: (target, text) => created.applyRange(target, text),
    })
    created.setPreferences(settings.settings)
    created.setLineNumbers(settings.lineNumbers)
    created.setSuggestions(ai.suggestionsOn)
    if (settings.settings.vimMode)
      void created.setVim(true, settings.settings.vimRelativeLineNumbers)
    created.setNote(library.noteId, library.selectedNote?.body)
    revealAgentChanges(true)
  })

  onBeforeUnmount(() => {
    registerEditorBridge(null)
    editor.value?.destroy()
  })

  watch(
    () => library.noteId,
    (id) => {
      const pending = editor.value?.pendingChanges()
      if (pending && pending.id !== id)
        ui.rememberAgentChange(pending.id, pending.previous)
      editor.value?.setNote(id, library.selectedNote?.body)
      revealAgentChanges(true)
    },
  )
  watch(
    () => sync.linkKey,
    () => editor.value?.refreshImages(),
  )
  watch(
    () => ai.suggestionsOn,
    (enabled) => editor.value?.setSuggestions(enabled),
  )
  watch(
    () => settings.settings.hideAgentChanges,
    (hidden) => {
      if (!hidden) return
      ui.forgetAgentChanges()
      editor.value?.clearChanges()
    },
  )
  watch(
    () => ui.editorFocus,
    () => editor.value?.focus(),
  )
  watch(
    () => ui.editorReload,
    () => {
      const note = library.selectedNote
      if (!note) return
      if (!editor.value?.applyRemote(note.id, note.body))
        editor.value?.setNote(note.id, note.body, true)
      revealAgentChanges()
    },
  )
  watch(
    () => ui.view,
    () => void nextTick(() => revealAgentChanges()),
  )
  watch(
    () => settings.settings,
    (value) => editor.value?.setPreferences(value),
    { deep: true },
  )
  watch(
    () => settings.lineNumbers,
    (value) => editor.value?.setLineNumbers(value),
  )
  watch(
    () =>
      [
        settings.settings.vimMode,
        settings.settings.vimRelativeLineNumbers,
      ] as const,
    ([vimMode, relative]) => {
      void editor.value?.setVim(vimMode, relative)
    },
  )

  return {
    focus: () => editor.value?.focus(),
    format: (kind: FormatKind) => editor.value?.format(kind),
    zoom,
  }
}
