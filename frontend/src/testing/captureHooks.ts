import { reactive } from 'vue'
import { useLibrary } from '../composables/useLibrary'
import { useTemplates } from '../composables/useTemplates'
import { useNoteList } from '../composables/useNoteList'
import { uiStateService } from '../services/uiState/uiStateService'
import { getEditorBridge } from '../composables/useCommands'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'

const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

function click(selector: string) {
  document.querySelector<HTMLElement>(selector)?.click()
}

function setValue(selector: string, value: string) {
  const input = document.querySelector<HTMLInputElement>(selector)
  if (!input) return
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

function contextMenu(selector: string) {
  document
    .querySelector<HTMLElement>(selector)
    ?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
}

async function run2(id: string) {
  const { useCommands } = await import('../composables/useCommands')
  return useCommands().run(id)
}

async function run(name: string) {
  const modal = useModalStore()
  const library = reactive({
    ...useLibrary(),
    ...useTemplates(),
    ...useNoteList(),
  })
  await wait(1500)
  for (let tries = 0; tries < 40 && !library.noteId; tries++) await wait(250)
  const noteId = library.noteId ?? ''
  switch (name) {
    case 'sort':
      return click('#sortNote')
    case 'filters':
      return click('#openListFilters')
    case 'notebook':
      return click('[aria-label="Note notebook"]')
    case 'status':
      return click('[aria-label="Note status"]')
    case 'tags':
      return setValue('#noteTags', 'id')
    case 'picker':
      modal.open({ kind: 'templatePicker' })
      await wait(500)
      return click('.template-picker-item')
    case 'view-templates':
      click('#openTemplates')
      await wait(500)
      return click('.collection-item')
    case 'view-trash':
      return click('#openTrash')
    case 'confirm-delete':
      click('#openTrash')
      await wait(500)
      return click('.collection-actions .danger')
    case 'quick':
      modal.openQuick()
      await wait(400)
      return setValue('#quickQuery', 'dra')
    case 'outline':
      return modal.open({ kind: 'outline', noteId })
    case 'link':
      return modal.open({ kind: 'linkPicker', noteId })
    case 'revisions':
      return modal.open({ kind: 'revisions', noteId })
    case 'revision-preview':
      return modal.open({ kind: 'revisionPreview', noteId, index: 0 })
    case 'save-template':
      return modal.open({ kind: 'saveTemplate', noteId })
    case 'flow': {
      const pause = () => wait(700)
      click('#openTrash')
      await pause()
      click('.collection-actions .primary')
      await pause()
      click('#openTemplates')
      await pause()
      click('.collection-item')
      await pause()
      click('.collection-actions .primary')
      await pause()
      modal.open({ kind: 'saveTemplate', noteId: library.noteId ?? '' })
      await pause()
      setValue('#templateName', 'Flow template')
      click('.workspace-actions .primary')
      await pause()
      modal.close()
      modal.open({
        kind: 'revisionPreview',
        noteId: library.allNotes.find((n) => n.revisions?.length)?.id ?? '',
        index: 0,
      })
      await pause()
      click('.workspace-actions .primary')
      await pause()
      click('#openTrash')
      await pause()
      click('.collection-actions .danger')
      await pause()
      click('.modal-footer .danger')
      return
    }
    case 'ctx-notebook':
      return contextMenu('.book-row')
    case 'ctx-note':
      return contextMenu('.note-item')
    case 'attach': {
      const { insertAttachments } =
        await import('../composables/useAttachments')
      const { attachmentService } =
        await import('../services/attachments/attachmentService')
      await insertAttachments(
        async () => [
          await attachmentService.attachFile('/tmp/dotnote-att.png'),
        ],
        true,
      )
      useUiStore().view = 'split'
      return
    }
    case 'agents':
    case 'agents-restore': {
      const { runAgentScenario } = await import('./agentHooks')
      await runAgentScenario(name === 'agents-restore')
      return
    }
    case 'parity': {
      const { runParity } = await import('./parityHooks')
      await runParity()
      return
    }
    case 'flow3': {
      const cafe = library.notebooks.find((book) => book.name === 'Café Ideas')
      const projects = library.notebooks.find(
        (book) => book.name === 'Projects',
      )
      if (cafe && projects) await library.moveNotebook(cafe.id, projects.id)
      const idea = library.allTemplates.find(
        (item) => item.id === 'note:template:meeting-notes',
      )
      if (idea) await library.createNote(idea)
      return
    }
    case 'prefs-integrations':
      return modal.open({ kind: 'preferences', tab: 'integrations' })
    case 'ai-modal':
      getEditorBridge()?.command('selectAll')
      return void (await run2('inlineAi'))
    case 'ai-modal-provider': {
      const { useAi } = await import('../composables/useAi')
      await useAi().save({
        provider: '__new__',
        name: 'Mock',
        url: 'http://127.0.0.1:8777/v1',
        auth: 'bearer',
        model: 'gpt-mock',
        fastModel: 'gpt-fast',
        key: 'fake-key',
      })
      getEditorBridge()?.command('selectAll')
      return void (await run2('inlineAi'))
    }
    case 'prefs':
      return modal.open({ kind: 'preferences' })
    case 'prefs-editing':
      return modal.open({ kind: 'preferences', tab: 'editor' })
    case 'prefs-keys':
      return modal.open({ kind: 'preferences', tab: 'keyboard' })
    case 'prefs-notes':
      return modal.open({ kind: 'preferences', tab: 'notes' })
    case 'prefs-backup':
      return modal.open({ kind: 'preferences', tab: 'backup' })
    case 'library':
      return modal.open({ kind: 'library' })
    case 'delete-notebook':
      return modal.open({
        kind: 'deleteNotebook',
        notebookId: library.notebooks[0]?.id ?? '',
      })
    case 'flow2': {
      const pause = () => wait(600)
      const buttonByText = (text: string) =>
        [...document.querySelectorAll<HTMLElement>('dialog button')].find(
          (b) => b.textContent?.trim() === text,
        )
      const journal = [
        ...document.querySelectorAll<HTMLElement>('.book-row'),
      ].find((row) => row.textContent?.includes('Journal'))
      journal?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
      await pause()
      buttonByText('Rename')?.click()
      await pause()
      setValue('#bookDialogName', 'Diary')
      document
        .querySelector<HTMLElement>('#bookDialog button[type=submit]')
        ?.click()
      await pause()
      const diary = [
        ...document.querySelectorAll<HTMLElement>('.book-row'),
      ].find((row) => row.textContent?.includes('Diary'))
      diary?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
      await pause()
      buttonByText('Import Markdown folder…')?.click()
      await pause()
      ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
        ['/tmp/dotnote-import-src']
      buttonByText('Choose folder…')?.click()
      await wait(1200)
      diary?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
      await pause()
      buttonByText('Enable sync…')?.click()
      await pause()
      ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
        ['/tmp/dotnote-sync-src']
      buttonByText('Choose folder…')?.click()
      await wait(5000)
      const archive = [
        ...document.querySelectorAll<HTMLElement>('.book-row'),
      ].find((row) => row.textContent?.includes('Archive'))
      archive?.dispatchEvent(
        new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
      )
      await pause()
      buttonByText('Delete notebook…')?.click()
      await pause()
      buttonByText('Delete notebook')?.click()
      await pause()
      document
        .querySelector<HTMLElement>('.note-item')
        ?.dispatchEvent(
          new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
        )
      await pause()
      buttonByText('Duplicate')?.click()
      await pause()
      document
        .querySelector<HTMLElement>('.note-item')
        ?.dispatchEvent(
          new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
        )
      await pause()
      buttonByText('Export Markdown')?.click()
      await pause()
      ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
        ['/tmp/dotnote-export-note.md']
      buttonByText('Choose destination…')?.click()
      await pause()
      modal.open({ kind: 'path', purpose: 'backupSave' })
      await pause()
      ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
        ['/tmp/dotnote-backup-test.json']
      buttonByText('Choose destination…')?.click()
      await pause()
      modal.open({ kind: 'preferences', tab: 'editor' })
      await pause()
      const size = document.querySelector<HTMLInputElement>('#editorFontSize')
      if (size) {
        size.value = '17'
        size.dispatchEvent(new Event('change', { bubbles: true }))
      }
      await pause()
      return
    }
    case 'notebook-name':
      return modal.open({ kind: 'notebookName', parentId: null })
  }
}

export async function runCaptureHook() {
  if (import.meta.env.VITE_CAPTURE_HOOKS !== '1') return
  const state = (await uiStateService.get()) as { captureHook?: string }
  if (state.captureHook) await run(state.captureHook)
}
