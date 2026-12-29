import { computed, nextTick, reactive, type Ref } from 'vue'
import type { PaletteEntry } from '../components/modals/CommandPalette.types'
import { commandRegistry } from '../menus/commands'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import { noteStatuses } from '../types/library'
import { parsePaletteQuery } from '../utils/commandPalettePrefix'
import {
  commandEntries,
  headingEntries,
  noteEntries,
  notebookEntries,
  statusEntries,
  tagEntries,
  themeEntries,
  todoEntries,
} from '../utils/commandPaletteProviders'
import { rankAllSources, rankSource } from '../utils/commandPaletteRanking'
import { getEditorBridge, useCommands } from './useCommands'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'
import { useNoteSave } from './useNoteSave'
import { useSettings } from './useSettings'
import { useTheme } from './useTheme'

export function useCommandPaletteEntries(query: Ref<string>) {
  const store = reactive({
    ...useLibrary(),
    ...useNoteSave(),
    ...useNoteList(),
  })
  const modal = useModalStore()
  const ui = useUiStore()
  const { setTheme } = useTheme()
  const preferences = reactive(useSettings())
  const { run } = useCommands()

  const prefix = computed(() => parsePaletteQuery(query.value))

  function noteLines() {
    const body = store.selectedNote?.body ?? ''
    return body.split('\n')
  }

  function toggleTodoLine(lineNumber: number) {
    const note = store.selectedNote
    if (!note) return
    const lines = note.body.split('\n')
    const current = lines[lineNumber - 1] ?? ''
    const match = /^(\s*[-*+]\s+\[)([ xX])(\]\s+.*)$/.exec(current)
    if (!match) return
    const next = `${match[1]}${match[2].trim() ? ' ' : 'x'}${match[3]}`
    lines[lineNumber - 1] = next
    store.editBody(note.id, lines.join('\n'))
    ui.requestEditorReload()
  }

  const commandShortcut = (command: (typeof commandRegistry)[number]) =>
    preferences.shortcuts[command.id]?.keys ?? command.shortcut ?? ''

  function goToLine(line: number) {
    modal.closeQuick()
    ui.view = ui.view === 'preview' ? 'edit' : ui.view
    void nextTick(() => getEditorBridge()?.goToLine(line))
  }

  function closeThen(action: () => void) {
    modal.closeQuick()
    action()
  }

  function moveOpenNote(notebookId: string) {
    const note = store.selectedNote
    if (!note || note.deletedAt !== undefined) return false
    if (store.collection || store.selection.length > 1) return false
    closeThen(
      () =>
        void store
          .moveNoteKeepingItOpen(note.id, notebookId)
          .catch(() => undefined),
    )
    return true
  }

  const notebookActions = {
    open: (id: string) => closeThen(() => void store.openNotebook(id)),
    openAsWorkspace: (id: string) =>
      closeThen(() => void store.enterWorkspace(id)),
    moveOpenNote,
  }

  const openNote = (id: string) => closeThen(() => void store.openNote(id))
  const runCommand = (id: string) => closeThen(() => void run(id))

  const providers = computed<Record<string, PaletteEntry[]>>(() => {
    const commands = commandEntries(
      commandRegistry.filter(
        (command) => command.id !== 'leaveWorkspace' || store.workspaceId,
      ),
      'Commands',
      commandShortcut,
      runCommand,
    )
    return {
      commands,
      notes: noteEntries(
        store.activeNotes,
        'Notes',
        store.notebookName,
        openNote,
      ),
      notebooks: notebookEntries(
        store.notebooks,
        store.notebookPath,
        store.notebookCounts,
        notebookActions,
      ),
      tags: tagEntries(store.activeNotes, (tag) =>
        closeThen(() => void store.openTag(tag)),
      ),
      statuses: statusEntries(noteStatuses, (status) =>
        closeThen(() => void store.showStatus(status)),
      ),
      themes: themeEntries((theme) => closeThen(() => setTheme(theme))),
      headings: headingEntries(noteLines(), goToLine),
      todos: todoEntries(noteLines(), goToLine, (line) =>
        closeThen(() => toggleTodoLine(line)),
      ),
    }
  })

  function recentEntries(): PaletteEntry[] {
    const commands = ui.recentCommands
      .map((id) => commandRegistry.find((command) => command.id === id))
      .filter((command): command is (typeof commandRegistry)[number] =>
        Boolean(command),
      )
    const notes = ui.recentNotes
      .map((id) => store.activeNotes.find((note) => note.id === id))
      .filter((note): note is NonNullable<typeof note> => Boolean(note))
    return [
      ...commandEntries(
        commands,
        'Recent commands',
        commandShortcut,
        runCommand,
      ),
      ...noteEntries(notes, 'Recent notes', store.notebookName, openNote),
    ]
  }

  const visible = computed<PaletteEntry[]>(() => {
    const { source, text } = prefix.value
    if (source !== 'all') return rankSource(providers.value[source] ?? [], text)
    if (!text) return recentEntries()
    return rankAllSources(providers.value, text)
  })

  const showsNotebooks = computed(() => prefix.value.source === 'notebooks')

  return { visible, showsNotebooks, completeGoal: preferences.completeGoal }
}
