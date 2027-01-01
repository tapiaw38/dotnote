import { reactive } from 'vue'
import type { EditorBridge } from '../types/menu'
import { desktopService } from '../services/desktop/desktopService'
import { attachCommands } from './useAttachments'
import { useCommandStore } from '../stores/commandStore'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import { commandRegistry } from '../menus/commands'
import { useAgent } from './useAgent'
import { useEditorSettings } from './useEditorSettings'
import { useLibrary } from './useLibrary'
import { useNoteList } from './useNoteList'
import { useSettings } from './useSettings'

export function getAiTarget() {
  return useCommandStore().aiTarget
}

export function getEditorBridge() {
  return useCommandStore().editorBridge
}

export function registerEditorBridge(bridge: EditorBridge | null) {
  useCommandStore().editorBridge = bridge
}

const pending: Readonly<Record<string, string>> = {}

export function useCommands() {
  const library = reactive({ ...useLibrary(), ...useNoteList() })
  const editor = reactive(useEditorSettings())
  const { setGuideHidden } = useSettings()
  const commands = useCommandStore()
  const { agent } = useAgent()
  const ui = useUiStore()
  const modal = useModalStore()

  async function run(id: string) {
    if (id !== 'reviewProposals') ui.notice = ''
    if (commandRegistry.some((command) => command.id === id))
      ui.rememberCommand(id)
    switch (id) {
      case 'newNote':
        if (library.collection === 'templates') {
          return modal.open({ kind: 'editTemplate', templateId: null })
        }
        return library.createNote()
      case 'newNotebook':
        return modal.open({ kind: 'notebookName', parentId: null })
      case 'openWorkspace':
        if (library.notebookId)
          return library.enterWorkspace(library.notebookId)
        ui.notify('Select a notebook to open it as a workspace.', 'info')
        return
      case 'leaveWorkspace':
        return library.leaveWorkspace()
      case 'inlineAi': {
        if (
          !library.selectedNote ||
          library.collection ||
          ui.view === 'preview'
        )
          return
        commands.aiTarget = commands.editorBridge?.captureRange() ?? null
        if (commands.aiTarget) modal.open({ kind: 'ai' })
        return
      }
      case 'attachFiles':
        return attachCommands.pick()
      case 'pasteImage':
        return attachCommands.pasteImage()
      case 'settings':
        return modal.open({ kind: 'preferences' })
      case 'integrations':
        return modal.open({ kind: 'preferences', tab: 'integrations' })
      case 'shortcuts':
        return modal.open({ kind: 'preferences', tab: 'keyboard' })
      case 'reviewProposals':
        if (modal.current || modal.quickOpen) return
        if (agent.value.pending.length)
          return modal.open({ kind: 'agentProposals' })
        ui.notify('No agent proposals are waiting.', 'info')
        return
      case 'library':
        return modal.open({ kind: 'library' })
      case 'activity':
        return modal.open({ kind: 'activity' })
      case 'importMarkdown':
      case 'importMarkdownFolder':
        return modal.open({
          kind: 'path',
          purpose: id === 'importMarkdown' ? 'importFile' : 'importFolder',
          notebookId: library.notebookId ?? library.workspaceId,
        })
      case 'export': {
        const note = library.selectedNote
        if (note)
          modal.open({ kind: 'path', purpose: 'exportNote', noteId: note.id })
        return
      }
      case 'templates':
        return modal.open({ kind: 'templatePicker' })
      case 'quick':
        return modal.openQuick()
      case 'goToNotebook':
        return modal.openQuick('/')
      case 'back':
        return library.stepNote(-1)
      case 'forward':
        return library.stepNote(1)
      case 'outline':
      case 'backlinks':
      case 'revisions':
      case 'saveTemplate':
      case 'link': {
        const note = library.selectedNote
        if (!note || library.collection) return
        const kind = id === 'link' ? 'linkPicker' : id
        return modal.open({ kind, noteId: note.id } as never)
      }
      case 'duplicate':
        return library.duplicateSelected()
      case 'pin':
        return library.togglePinSelected()
      case 'trashNote':
        return library.trashSelected()
      case 'edit':
      case 'split':
      case 'preview':
        if (library.selectedNote) {
          const vim = editor.settings.vimMode
          if (id === 'preview' && vim && ui.view === 'preview') {
            ui.view = 'edit'
            ui.requestEditorFocus()
          } else {
            ui.view = id
          }
        }
        return
      case 'sidebar':
        return ui.toggleSidebar()
      case 'focus':
        return ui.toggleFocus()
      case 'distractionFree':
        return ui.toggleDistractionFree()
      case 'tableToolbar': {
        const hide = !editor.settings.hideTableToolbar
        const error = await editor.updateSettings({ hideTableToolbar: hide })
        if (error) ui.error = error
        else ui.notify(hide ? 'Table toolbar off' : 'Table toolbar on')
        return
      }
      case 'all':
        return library.showAllNotes()
      case 'pinned':
        return library.showPinned()
      case 'unread':
        return library.showUnread()
      case 'markAllRead':
        return library.markAllRead()
      case 'browseTemplates':
        return library.showCollection('templates')
      case 'trash':
        return library.showCollection('trash')
      case 'gettingStarted':
        void setGuideHidden(false)
        return modal.open({ kind: 'guide' })
      case 'noteTools':
        if (library.selectedNote) ui.toolsOpen = true
        return
      case 'quit':
        return desktopService.quit()
      case 'fullscreen':
        return desktopService.toggleFullscreen()
      case 'undo':
        return commands.editorBridge?.undo()
      case 'redo':
        return commands.editorBridge?.redo()
      case 'cut':
      case 'copy':
      case 'paste':
      case 'delete':
      case 'selectAll':
      case 'find':
      case 'selectNextOccurrence':
      case 'selectAllOccurrences':
        return commands.editorBridge?.command(id)
      default:
        ui.notify(
          `${pending[id] ?? commandRegistry.find((command) => command.id === id)?.label ?? id} is not available in this build yet.`,
          'info',
        )
    }
  }

  return { run }
}
