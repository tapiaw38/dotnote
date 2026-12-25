import { reactive } from 'vue'
import { useLibrary } from '../composables/useLibrary'
import { useNoteList } from '../composables/useNoteList'
import { useNoteSave } from '../composables/useNoteSave'
import { useEditorSettings } from '../composables/useEditorSettings'
import { useAi } from '../composables/useAi'
import { useTheme } from '../composables/useTheme'
import { desktopService } from '../services/desktop/desktopService'
import { getEditorBridge, useCommands } from '../composables/useCommands'
import { uiStateService } from '../services/uiState/uiStateService'
import { useModalStore } from '../stores/modalStore'
import { useUiStore } from '../stores/uiStore'
import { errorMessage } from '../utils/errors'

const script = (...paths: string[]) => {
  ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
    paths
}
const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))
const q = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)
const qa = (selector: string) => [
  ...document.querySelectorAll<HTMLElement>(selector),
]
const text = (selector: string) => q(selector)?.textContent ?? ''
const style = (selector: string) => getComputedStyle(q(selector) as Element)
const click = (selector: string | HTMLElement | null | undefined) =>
  (typeof selector === 'string' ? q(selector) : selector)?.click()

async function until(condition: () => boolean | Promise<boolean>, ms = 5000) {
  const end = Date.now() + ms
  while (Date.now() < end) {
    if (await condition()) return true
    await sleep(100)
  }
  return false
}

function setValue(selector: string, value: string, type = 'input') {
  const input = q<HTMLInputElement>(selector)
  if (!input) throw new Error(`missing ${selector}`)
  input.value = value
  input.dispatchEvent(new Event(type, { bubbles: true }))
}

function press(
  target: Element | Document,
  key: string,
  init: KeyboardEventInit = {},
) {
  target.dispatchEvent(
    new KeyboardEvent('keydown', {
      key,
      bubbles: true,
      cancelable: true,
      ...init,
    }),
  )
}

const byText = (selector: string, label: string) =>
  qa(selector).find((element) => element.textContent?.trim() === label)

export async function runParity() {
  const library = reactive({
    ...useLibrary(),
    ...useNoteList(),
    ...useNoteSave(),
  })
  const ui = useUiStore()
  const { setTheme } = useTheme()
  const modal = useModalStore()
  const editor = reactive(useEditorSettings())
  const { run } = useCommands()
  const results: Record<string, string> = {}

  const only = ((await uiStateService.get()) as { parityOnly?: string })
    .parityOnly
  const check = async (name: string, fn: () => Promise<boolean | string>) => {
    if (only && !only.split('|').some((part) => name.includes(part))) return
    try {
      const value = await fn()
      results[name] = value === true ? 'OK' : `FAIL: ${value}`
    } catch (error) {
      results[name] = `FAIL: ${errorMessage(error)}`
    }
    modal.close()
    modal.closeQuick()
    await sleep(150)
  }
  const firstLine = () => text('.cm-line')
  const cmContent = () => q('.cm-content') as HTMLElement
  const noteByTitle = (title: string) =>
    library.allNotes.find((note) => note.title === title)

  await until(() => Boolean(library.noteId && q('.cm-line')), 10000)

  await check('sidebar: Get started above All Notes', async () =>
    Boolean(
      q('#getStarted')!.compareDocumentPosition(q('#allNotes')!) &
      Node.DOCUMENT_POSITION_FOLLOWING,
    ),
  )
  await check(
    'sidebar: notebook filter keeps the ancestry of a match',
    async () => {
      click('#searchNotebooks')
      setValue('#filterNotebooks', 'Drafts')
      await sleep(250)
      const shown = text('#notebooks')
      setValue('#filterNotebooks', '')
      click('#searchNotebooks')
      return (
        ['Projects', 'Writing', 'Drafts'].every((name) =>
          shown.includes(name),
        ) || shown
      )
    },
  )
  await check(
    'sidebar: tag filter narrows tags, not the note list',
    async () => {
      const before = qa('#noteList .note-item').length
      click('#searchTags')
      setValue('#filterTags', 'idea')
      await sleep(250)
      const ok =
        text('#tags').includes('ideas') &&
        !text('#tags').includes('api') &&
        qa('#noteList .note-item').length === before
      setValue('#filterTags', '')
      click('#searchTags')
      return ok
    },
  )
  await check('toolbar uses bundled SVG icons', async () => {
    const mask =
      style('#openSettings .ui-icon').getPropertyValue('-webkit-mask-image') ||
      style('#openSettings .ui-icon').getPropertyValue('mask-image')
    return (mask && mask !== 'none') || `mask=${mask}`
  })
  await check('editor: Markdown syntax styles are rendered', async () =>
    Boolean(q('.dn-md-h1') && q('.dn-md-inline-code')),
  )
  await check(
    'editor: starts without gutter or active line',
    async () => !q('.cm-lineNumbers') && !q('.cm-activeLine'),
  )
  await check(
    'editor: 13px text, 1.5 line height, larger headings',
    async () => {
      const body = style('.cm-scroller')
      return (
        (body.fontSize === '13px' &&
          body.lineHeight === '19.5px' &&
          style('.dn-md-h1').fontSize === '23.4px') ||
        `${body.fontSize}/${body.lineHeight}/${style('.dn-md-h1').fontSize}`
      )
    },
  )
  await check(
    'shell: date pill, no status bars',
    async () =>
      text('#sortNote').trim() === 'Date Updated ↓' &&
      (q('.editor-foot')?.offsetHeight ?? 0) === 0,
  )
  await check(
    'chrome: title rows are draggable',
    async () =>
      style('.editor-toolbar').getPropertyValue('--wails-draggable').trim() ===
        'drag' &&
      style('.list-top').getPropertyValue('--wails-draggable').trim() ===
        'drag',
  )
  await check(
    'panes: keyboard resize persists, double-click resets',
    async () => {
      const handle = q('#resizeSidebar')!
      const before = Number(handle.getAttribute('aria-valuenow'))
      press(handle, 'ArrowRight')
      await sleep(900)
      const after = Number(handle.getAttribute('aria-valuenow'))
      const saved = (await uiStateService.get()).sidebarWidth
      handle.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }))
      await sleep(900)
      const reset = Number(handle.getAttribute('aria-valuenow'))
      return (
        (after === before + 8 && saved === after && reset === before) ||
        `${before}/${after}/${saved}/${reset}`
      )
    },
  )
  await check('sidebar: status section collapses and persists', async () => {
    click('#toggleStatuses')
    await sleep(900)
    const hidden = getComputedStyle(q('#statuses')!).display === 'none'
    const saved = (await uiStateService.get()).statusesOpen
    click('#toggleStatuses')
    return (hidden && saved === false) || `${hidden}/${saved}`
  })
  await check(
    'layout: hidden sidebar shows settings and focus mode leaves them to the menu',
    async () => {
      click('#toggleSidebar')
      await sleep(500)
      const first =
        q('#settingsCompact')!.offsetWidth > 0 &&
        (q('#resizeSidebar')?.offsetWidth ?? 0) === 0
      click('#toggleSidebar')
      await sleep(500)
      click('#toggleFocus')
      await sleep(500)
      const second =
        q('#settingsCompact')!.offsetWidth === 0 &&
        (q('#resizeList')?.offsetWidth ?? 0) === 0
      click('#toggleFocus')
      await sleep(300)
      return (first && second) || `${first}/${second}`
    },
  )
  await check('notes: creating a note moves onboarding to 25%', async () => {
    click('#newNote')
    return until(() => text('#guideProgress') === '25%')
  })
  await check('editor: typing, Ctrl+B and Ctrl+Z', async () => {
    getEditorBridge()?.insert('smoke')
    await until(() => firstLine() === 'smoke')
    getEditorBridge()?.command('selectAll')
    press(cmContent(), 'b', { ctrlKey: true })
    const bold = await until(() => firstLine() === '**smoke**')
    press(cmContent(), 'z', { ctrlKey: true })
    const undone = await until(() => firstLine() === 'smoke')
    return (bold && undone) || `${bold}/${undone}`
  })
  await check('preview: Ctrl+P split view renders at 15px', async () => {
    getEditorBridge()?.command('selectAll')
    press(cmContent(), 'b', { ctrlKey: true })
    press(document, 'p', { ctrlKey: true })
    const strong = await until(() => text('#preview strong') === 'smoke')
    return (
      (strong && style('#preview').fontSize === '15px') ||
      `${strong}/${style('#preview').fontSize}`
    )
  })
  await check('editor: line numbers switch', async () => {
    editor.setLineNumbers(true)
    const shown = await until(() => Boolean(q('.cm-lineNumbers')))
    editor.setLineNumbers(false)
    const hidden = await until(() => !q('.cm-lineNumbers'))
    return (shown && hidden) || `${shown}/${hidden}`
  })
  await check('editor: undo history is isolated per note', async () => {
    const other = noteByTitle('Weekend project')!
    await library.openNote(other.id)
    await until(() => firstLine().startsWith('## A small plan'))
    press(cmContent(), 'z', { ctrlKey: true })
    await sleep(300)
    return firstLine().startsWith('## A small plan') || firstLine()
  })
  await check('modal: outline lists Markdown headings', async () => {
    await run('outline')
    return until(() => text('#workspaceContent').includes('A small plan'))
  })
  await check(
    'templates: view, preview and built-in note creation',
    async () => {
      click('#openTemplates')
      await until(() => text('#scopeTitle') === 'Note Templates')
      const empty =
        text('#collectionDetail h2') === 'Select a template to preview it'
      click(
        byText('.collection-item .note-item-title', 'Meeting notes')?.closest(
          'button',
        ),
      )
      const shown = await until(
        () => text('#collectionDetail h2') === 'Meeting notes',
      )
      click('.collection-actions .primary')
      const created = await until(
        () =>
          /^\d{4}-\d{2}-\d{2} - Meeting$/.test(
            q<HTMLInputElement>('#title')?.value ?? '',
          ) && firstLine() === '## Attendees',
      )
      return (
        (empty && shown && created) ||
        `${empty}/${shown}/${created}/${q<HTMLInputElement>('#title')?.value}`
      )
    },
  )
  await check(
    'revisions: editing creates a snapshot that can be restored',
    async () => {
      getEditorBridge()?.insert('Temporary edit ')
      await sleep(1500)
      await run('revisions')
      await until(() => Boolean(byText('#workspaceContent button', 'View')))
      click(byText('#workspaceContent button', 'View'))
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Restore this version')),
      )
      click(byText('#workspaceContent button', 'Restore this version'))
      return until(() => firstLine() === '## Attendees')
    },
  )
  await check('templates: save as template then list it', async () => {
    await run('saveTemplate')
    await until(() => Boolean(q('#templateName')))
    setValue('#templateName', 'My meetings')
    click(byText('#workspaceContent button', 'Save template'))
    return until(() => text('.template-picker-list').includes('My meetings'))
  })
  await check(
    'links: picker, rendered link, navigation and Alt+Left/Right',
    async () => {
      const source = library.selectedNote!.title
      await run('link')
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Insert link')),
      )
      click(byText('#workspaceContent button', 'Insert link'))
      ui.view = 'split'
      const rendered = await until(() =>
        Boolean(q('#preview a[href^="dotnote:"]')),
      )
      click('#preview a[href^="dotnote:"]')
      const moved = await until(
        () => q<HTMLInputElement>('#title')?.value !== source,
      )
      press(document, 'ArrowLeft', { altKey: true })
      const back = await until(
        () => q<HTMLInputElement>('#title')?.value === source,
      )
      press(document, 'ArrowRight', { altKey: true })
      const forward = await until(
        () => q<HTMLInputElement>('#title')?.value !== source,
      )
      ui.view = 'edit'
      return (
        (rendered && moved && back && forward) ||
        `${rendered}/${moved}/${back}/${forward}`
      )
    },
  )
  await check('workspace: footer menu and Pinned notes list', async () => {
    click('#openSidebarMenu')
    await until(() => Boolean(q('#sidebarMenu')))
    click('#pinnedNotes')
    const ok = await until(
      () =>
        text('#scopeTitle') === 'Pinned notes' &&
        qa('#noteList .note-item').length ===
          library.activeNotes.filter((note) => note.pinned).length,
    )
    click('#allNotes')
    return ok
  })
  await check(
    'trash: hides the note, previews it and restores it',
    async () => {
      await library.openNote(noteByTitle('Weekend project')!.id)
      const before = Number(text('#trashCount'))
      await run('trashNote')
      const hidden = await until(
        () =>
          Number(text('#trashCount')) === before + 1 &&
          !qa('.note-item-title').some((item) =>
            item.textContent?.includes('Weekend project'),
          ),
      )
      click('#openTrash')
      const view = await until(
        () =>
          text('#scopeTitle') === 'Trash' &&
          text('#collectionDetail h2') === 'Weekend project',
      )
      click('.collection-actions .primary')
      const restored = await until(
        () =>
          q<HTMLInputElement>('#title')?.value === 'Weekend project' &&
          Number(text('#trashCount')) === before,
      )
      return (hidden && view && restored) || `${hidden}/${view}/${restored}`
    },
  )
  await check('search: qualifiers filter the list', async () => {
    setValue('#search', 'tag:ideas status:"On hold"')
    const ok = await until(
      () =>
        qa('#noteList .note-item').length === 1 &&
        text('#noteList').includes('Weekend project'),
    )
    setValue('#search', '')
    await sleep(400)
    return ok
  })
  await check('trash: permanent deletion asks first', async () => {
    await library.openNote(noteByTitle('Weekend project')!.id)
    await run('trashNote')
    await until(() => Number(text('#trashCount')) > 0)
    click('#openTrash')
    await until(() => text('#scopeTitle') === 'Trash')
    const before = Number(text('#trashCount'))
    click('.collection-actions .danger')
    const asked = await until(
      () => text('#workspaceTitle') === 'Delete permanently?',
    )
    click('.modal-footer .danger')
    const gone = await until(() => Number(text('#trashCount')) === before - 1)
    click('#allNotes')
    return (asked && gone) || `${asked}/${gone}`
  })
  await check(
    'library: import folder, export note, backup and guarded restore',
    async () => {
      modal.open({
        kind: 'path',
        purpose: 'importFolder',
        notebookId: library.notebooks[0]?.id ?? null,
      })
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Choose folder…')),
      )
      script('/tmp/dotnote-import-src')
      click(byText('#workspaceContent button', 'Choose folder…'))
      const imported = await until(
        () => library.allNotes.some((note) => note.title === 'a'),
        8000,
      )
      modal.open({
        kind: 'path',
        purpose: 'exportNote',
        noteId: library.noteId ?? '',
      })
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Choose destination…')),
      )
      script('/tmp/dotnote-parity-export.md')
      click(byText('#workspaceContent button', 'Choose destination…'))
      await sleep(800)
      modal.open({ kind: 'path', purpose: 'backupSave' })
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Choose destination…')),
      )
      script('/tmp/dotnote-parity-backup.json')
      click(byText('#workspaceContent button', 'Choose destination…'))
      await sleep(800)
      await library.createNote()
      await until(() => Boolean(q('#title')))
      library.editTitle(library.noteId ?? '', 'After backup')
      await sleep(900)
      modal.open({ kind: 'path', purpose: 'backupRestore' })
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Choose backup…')),
      )
      script('/tmp/dotnote-parity-backup.json')
      click(byText('#workspaceContent button', 'Choose backup…'))
      const asked = await until(
        () => text('#workspaceTitle') === 'Replace the library?',
      )
      modal.close()
      await sleep(300)
      const kept = Boolean(noteByTitle('After backup'))
      modal.open({ kind: 'path', purpose: 'backupRestore' })
      await until(() =>
        Boolean(byText('#workspaceContent button', 'Choose backup…')),
      )
      script('/tmp/dotnote-parity-backup.json')
      click(byText('#workspaceContent button', 'Choose backup…'))
      await until(() => text('#workspaceTitle') === 'Replace the library?')
      click(byText('#workspaceContent button', 'Replace library'))
      const replaced = await until(() => !noteByTitle('After backup'), 8000)
      await sleep(2500)
      return (
        (imported && asked && kept && replaced) ||
        `${imported}/${asked}/${kept}/${replaced}`
      )
    },
  )
  await check('onboarding: hide and bring back Get started', async () => {
    click('#hideGuide')
    const hidden = await until(() => !q('#getStarted'))
    await run('gettingStarted')
    const shown = await until(
      () =>
        Boolean(q('#getStarted')) &&
        text('#workspaceTitle') === 'Get started with Dotnote',
    )
    return (hidden && shown) || `${hidden}/${shown}`
  })
  await check('theme: light and dark appearance', async () => {
    setTheme('light')
    await sleep(300)
    const light =
      style('.sidebar').backgroundColor === 'rgb(244, 244, 246)' &&
      getComputedStyle(document.documentElement).colorScheme === 'light'
    setTheme('dark')
    await sleep(300)
    const dark =
      style('.sidebar').backgroundColor === 'rgb(23, 23, 23)' &&
      getComputedStyle(document.documentElement).colorScheme === 'dark'
    setTheme('system')
    return (light && dark) || `${light}/${dark}`
  })
  await check(
    'preferences: editor and preview settings apply at once',
    async () => {
      modal.open({ kind: 'preferences', tab: 'editor' })
      await until(() => Boolean(q('#editorFontSize')))
      q<HTMLInputElement>('#editorFontSize')!.value = '19'
      q<HTMLInputElement>('#editorFontSize')!.dispatchEvent(
        new Event('change', { bubbles: true }),
      )
      click('#editorWrap')
      const applied = await until(
        () =>
          style('.cm-scroller').fontSize === '19px' &&
          !q('.cm-content')!.classList.contains('cm-lineWrapping'),
      )
      click('#editorCompactAppearance')
      const compact = await until(
        () => text('#themeMessage') === 'Compact editor applied.',
      )
      click('#editorStatusBars')
      const bars = await until(() => (q('.editor-foot')?.offsetHeight ?? 0) > 0)
      click('#editorStatusBars')
      click('#editorWrap')
      modal.close()
      ui.view = 'split'
      modal.open({ kind: 'preferences', tab: 'preview' })
      if (!(await until(() => Boolean(q('#previewFontSize')))))
        throw new Error(
          `no preview tab: current=${JSON.stringify(modal.current)} dialogs=${qa(
            'dialog',
          )
            .map((d) => `${d.id}:${(d as HTMLDialogElement).open}`)
            .join()} text=${text('#settingsDialog').slice(0, 120)}`,
        )
      q<HTMLInputElement>('#previewFontSize')!.value = '17'
      q<HTMLInputElement>('#previewFontSize')!.dispatchEvent(
        new Event('change', { bubbles: true }),
      )
      const preview = await until(
        () =>
          style('#preview').fontSize === '17px' &&
          style('.cm-scroller').fontSize === '19px',
      )
      q<HTMLInputElement>('#previewFontSize')!.value = '15'
      q<HTMLInputElement>('#previewFontSize')!.dispatchEvent(
        new Event('change', { bubbles: true }),
      )
      await sleep(500)
      modal.close()
      await editor.updateSettings({ fontSize: 13 })
      ui.view = 'edit'
      return (
        (applied && compact && bars && preview) ||
        `${applied}/${compact}/${bars}/${preview} size=${style('.cm-scroller').fontSize} content=${q('.cm-content')?.className} pv=${style('#preview').fontSize} host=${q('#body')?.getAttribute('style')}`
      )
    },
  )
  await check(
    'preferences: custom shortcut opens the template picker',
    async () => {
      modal.open({ kind: 'preferences', tab: 'keyboard' })
      await until(() => Boolean(q('#shortcutFields input')))
      const field = qa('#shortcutFields input')[1] as HTMLInputElement
      field.value = 'Ctrl+G'
      field.dispatchEvent(new Event('input', { bubbles: true }))
      click('#saveShortcuts')
      const saved = await until(
        () => text('#themeMessage') === 'Shortcuts saved.',
      )
      modal.close()
      await sleep(300)
      press(document, 'G', { ctrlKey: true })
      const opened = await until(
        () => text('#workspaceTitle') === 'New note from template',
      )
      modal.close()
      modal.open({ kind: 'preferences', tab: 'keyboard' })
      await until(() => Boolean(q('#resetShortcuts')))
      click('#resetShortcuts')
      await sleep(600)
      return (saved && opened) || `${saved}/${opened}`
    },
  )
  await check('list: Sort by menu updates the order preference', async () => {
    click('#sortNote')
    await until(() => qa('.dn-select-option').length > 0)
    click(byText('.dn-select-option', 'Title: A → Z'))
    const sorted = await until(
      () =>
        text('#sortSummary') === 'Title A–Z' &&
        q('#sortNote')!.title === 'Title: A → Z',
    )
    click('#sortNote')
    await until(() => qa('.dn-select-option').length > 0)
    click(byText('.dn-select-option', 'Date Updated: New → Old'))
    await sleep(500)
    return sorted
  })
  await check('note menu: duplicate without replacing the source', async () => {
    const title = q<HTMLInputElement>('#title')!.value
    q('.note-item.selected')!.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await until(() => Boolean(byText('#workspaceContent button', 'Duplicate')))
    click(byText('#workspaceContent button', 'Duplicate'))
    const copy = await until(
      () => q<HTMLInputElement>('#title')?.value === `${title} (copy)`,
    )
    return (
      (copy &&
        qa('.note-item-title').some((item) =>
          item.textContent?.endsWith(title),
        )) ||
      String(copy)
    )
  })
  await check(
    'keyboard: ContextMenu and Shift+F10 open the item menus',
    async () => {
      const noteButton = q('.note-item')!
      press(noteButton, 'ContextMenu')
      const note = await until(
        () =>
          text('#workspaceTitle').length > 0 &&
          Boolean(byText('#workspaceContent button', 'Move to Trash')),
      )
      modal.close()
      await sleep(200)
      const bookButton = q('.book-row .book-select')!
      press(bookButton, 'F10', { shiftKey: true })
      const book = await until(() =>
        Boolean(byText('#workspaceContent button', 'Delete notebook…')),
      )
      return (note && book) || `${note}/${book}`
    },
  )
  await check(
    'attachments: pasted image becomes a managed local image',
    async () => {
      const canvas = document.createElement('canvas')
      canvas.width = canvas.height = 2
      canvas.getContext('2d')!.fillRect(0, 0, 2, 2)
      const blob = await new Promise<Blob>((resolve) =>
        canvas.toBlob((value) => resolve(value!), 'image/png'),
      )
      const data = new DataTransfer()
      data.items.add(new File([blob], 'clipboard.png', { type: 'image/png' }))
      ui.view = 'split'
      cmContent().dispatchEvent(
        new ClipboardEvent('paste', {
          clipboardData: data,
          bubbles: true,
          cancelable: true,
        }),
      )
      const linked = await until(
        () => firstBodyIncludes('![clipboard.png](dotnote-asset:'),
        6000,
      )
      const loaded = await until(
        () => (q<HTMLImageElement>('#preview img')?.naturalWidth ?? 0) === 2,
        6000,
      )
      return (linked && loaded) || `${linked}/${loaded}`
    },
  )
  await check(
    'attachments: dropped file inserts a downloadable link',
    async () => {
      desktopService.emit('dotnote:file-drop', ['/tmp/dotnote-att.txt'])
      return until(
        () => firstBodyIncludes('[dotnote-att.txt](dotnote-asset:'),
        6000,
      )
    },
  )
  await check('diagrams: Mermaid SVG, readable errors and tables', async () => {
    getEditorBridge()?.insertBlock(
      '```mermaid\ngraph TD\n  A[Login] --> B[Home]\n```\n\n```mermaid\nnot a diagram\n```\n\n| a | b |\n|---|---|\n| 1 | 2 |',
    )
    ui.view = 'preview'
    const svg = await until(
      () =>
        (q('#preview .mermaid-diagram')?.dataset.mermaidSource ?? '').includes(
          'Login',
        ) &&
        Boolean(
          q('#preview .mermaid-diagram iframe, #preview .mermaid-diagram svg'),
        ),
      15000,
    )
    const error = await until(
      () =>
        text('#preview .mermaid-error').startsWith('Diagram error') &&
        qa('#preview pre code.language-mermaid').length === 1,
      15000,
    )
    const table = Boolean(q('#preview table'))
    ui.view = 'edit'
    return (svg && error && table) || `${svg}/${error}/${table}`
  })
  await check(
    'drag: notes drag out as a plain-text Markdown link',
    async () => {
      const data = new DataTransfer()
      q('.note-item')!.dispatchEvent(
        new DragEvent('dragstart', { dataTransfer: data, bubbles: true }),
      )
      const value = data.getData('text/plain')
      return (
        (/^\[.+\]\(dotnote:[0-9a-f-]{36}\)$/.test(value) &&
          !data.types.includes('text/uri-list') &&
          Boolean(data.getData('application/x-dotnote-note')) &&
          qa('#noteList [draggable=true]').length ===
            qa('#noteList .note-item').length) ||
        value
      )
    },
  )
  await check(
    'view: distraction free hides panes and Esc restores sizes',
    async () => {
      const before = {
        sidebar: (q('.sidebar') as HTMLElement).getBoundingClientRect().width,
        list: (q('.list-pane') as HTMLElement).getBoundingClientRect().width,
      }
      ui.toggleDistractionFree()
      await sleep(200)
      const hidden =
        q('.app')!.classList.contains('distraction-free') &&
        getComputedStyle(q('.sidebar')!).display === 'none' &&
        getComputedStyle(q('.list-pane')!).display === 'none'
      press(document, 'Escape')
      await sleep(200)
      const restored =
        !q('.app')!.classList.contains('distraction-free') &&
        Math.abs(
          (q('.sidebar') as HTMLElement).getBoundingClientRect().width -
            before.sidebar,
        ) < 1 &&
        Math.abs(
          (q('.list-pane') as HTMLElement).getBoundingClientRect().width -
            before.list,
        ) < 1
      return (hidden && restored) || `${hidden}/${restored}`
    },
  )
  await check('links: line range link opens with lines selected', async () => {
    await library.showAllNotes()
    const source = library.activeNotes[0]
    const target = library.activeNotes.find((n) => n.id !== source.id)!
    await library.openNote(source.id)
    await library.editBody(
      source.id,
      `${source.body}\n\n[Line range](dotnote:${target.id}#L1-L2)`,
    )
    ui.requestEditorReload()
    await sleep(250)
    ui.view = 'split'
    const anchor = await until(() => Boolean(q('#preview a[href*="#L1-L2"]')))
    if (!anchor) return 'link not rendered'
    click(q('#preview a[href*="#L1-L2"]'))
    const opened = await until(() => library.noteId === target.id)
    await until(() => Boolean(getEditorBridge()?.captureRange()?.text), 4000)
    const selected = getEditorBridge()?.captureRange()
    ui.view = 'edit'
    return (
      (opened && (selected?.text?.length ?? 0) > 0) ||
      `${opened}/${selected?.text ?? ''}`
    )
  })
  await check(
    'drag: notebook drags out with name and ID as plain text',
    async () => {
      const data = new DataTransfer()
      q('.book-row')!.dispatchEvent(
        new DragEvent('dragstart', { dataTransfer: data, bubbles: true }),
      )
      const plain = data.getData('text/plain')
      return (
        (/^.+\([0-9a-f-]{36}\)$/.test(plain) &&
          !data.types.includes('text/uri-list') &&
          /^[0-9a-f-]{36}$/.test(
            data.getData('application/x-dotnote-notebook'),
          )) ||
        `${plain}|${data.types.join(',')}`
      )
    },
  )
  await check(
    'drag: dropping a note on the editor inserts a link',
    async () => {
      const target = library.activeNotes.find(
        (note) => note.id !== library.noteId,
      )!
      const data = new DataTransfer()
      data.setData('application/x-dotnote-note', target.id)
      const box = cmContent().getBoundingClientRect()
      cmContent().dispatchEvent(
        new DragEvent('drop', {
          dataTransfer: data,
          bubbles: true,
          cancelable: true,
          clientX: box.left + 10,
          clientY: box.top + 4,
        }),
      )
      return until(() =>
        (library.selectedNote?.body ?? '').includes(`(dotnote:${target.id})`),
      )
    },
  )
  await check('unread: agent unread mark and mark all as read', async () => {
    const note = library.selectedNote!
    await library.markUnread(note.id, true)
    const dot = await until(() =>
      Boolean(q(`[data-note="${note.id}"] .note-unread-dot`)),
    )
    await library.markAllRead()
    const cleared = await until(
      () => !library.allNotes.some((n) => n.agentUnread),
    )
    await library.showUnread()
    const empty = await until(() => library.scopedNotes.length === 0)
    await library.showAllNotes()
    return (dot && cleared && empty) || `${dot}/${cleared}/${empty}`
  })
  await check('ai: no provider shows how to connect one', async () => {
    getEditorBridge()?.command('selectAll')
    await run('inlineAi')
    return until(
      () =>
        text('#workspaceTitle') === 'Edit with AI' &&
        text('#workspaceContent').includes('Connect an AI provider'),
    )
  })
  await check('ai: provider fields in Preferences', async () => {
    modal.open({ kind: 'preferences', tab: 'integrations' })
    return until(() =>
      Boolean(q('#aiModel') && q('#aiKey') && q('#aiSuggestions')),
    )
  })
  await check('backup: automatic backup status in Preferences', async () => {
    modal.open({ kind: 'preferences', tab: 'backup' })
    return until(() =>
      text('#settingsDialog').includes('Automatic backup is off.'),
    )
  })

  await check(
    'ai: connect a provider, test it, edit a selection and use suggestions',
    async () => {
      const ai = reactive(useAi())
      await ai.save({
        provider: '__new__',
        name: 'Mock',
        url: 'http://127.0.0.1:8777/v1',
        auth: 'bearer',
        model: 'gpt-mock',
        fastModel: 'gpt-fast',
        key: 'fake-key',
      })
      const connected = await until(() => Boolean(ai.activeProvider), 8000)
      const id = ai.activeProvider?.id ?? ''
      await ai.test(id)
      const tested = ai.status.startsWith('Connection successful')
      await library.openNote(noteByTitle('Today')!.id)
      await until(() => firstLine().startsWith('## Notes for today'))
      getEditorBridge()?.command('selectAll')
      press(cmContent(), 'Enter', { ctrlKey: true })
      await until(() => Boolean(q('#aiInstruction')))
      setValue('#aiInstruction', 'Rename the heading')
      click(byText('#workspaceContent button', 'Generate'))
      const generated = await until(
        () => text('.ai-result').startsWith('REWRITTEN'),
        8000,
      )
      click(byText('#workspaceContent button', 'Replace selection'))
      const applied = await until(() => firstLine().startsWith('REWRITTEN'))
      await ai.setSuggestions(true)
      const enabled = ai.suggestionsOn
      getEditorBridge()?.typeText('\nSee also')
      const ghost = await until(() => Boolean(q('.ai-ghost')), 8000)
      press(cmContent(), 'Tab')
      const accepted = await until(() =>
        (library.selectedNote?.body ?? '').includes('suggested text'),
      )
      getEditorBridge()?.typeText('\nAnd also')
      const ghostAgain = await until(() => Boolean(q('.ai-ghost')), 8000)
      press(cmContent(), 'Escape')
      const dismissed = await until(() => !q('.ai-ghost'))
      await ai.setSuggestions(false)
      return (
        (connected &&
          tested &&
          generated &&
          applied &&
          enabled &&
          ghost &&
          accepted &&
          ghostAgain &&
          dismissed) ||
        `${connected}/${tested}/${generated}/${applied}/${enabled}/${ghost}/${accepted}/${ghostAgain}/${dismissed} status=${ai.status}`
      )
    },
  )

  await check(
    'preview: math, swatches and find work in the rendered preview',
    async () => {
      await library.showAllNotes()
      const note = library.activeNotes[0]
      await library.openNote(note.id)
      await library.editBody(
        note.id,
        '$x^2$ and `#65cfb2` and `#include`\n\n$$ E = mc^2 $$\n\n```\nretryCount\n```\n\nretryCount',
      )
      ui.requestEditorReload()
      ui.view = 'preview'
      await until(() => Boolean(q('#preview .katex')), 8000)
      const swatch = Boolean(q('#preview .color-swatch'))
      await until(() => Boolean(q('#preview pre code')))
      const preview = q<HTMLElement>('#preview')!
      preview.focus()
      press(preview, 'f', { ctrlKey: true })
      await until(() => Boolean(q('#previewFindInput')))
      setValue('#previewFindInput', 'retryCount')
      await sleep(250)
      const counted = await until(
        () => text('.preview-find-count').trim() === '1/2',
      )
      press(q('#previewFindInput')!, 'Enter')
      const next = await until(
        () => text('.preview-find-count').trim() === '2/2',
        1500,
      )
      press(q('#previewFindInput')!, 'Escape')
      const closed = await until(() => !q('#previewFindInput'), 1500)
      ui.view = 'edit'
      await library.openNote(note.id)
      return (
        (swatch && counted && next && closed) ||
        `${swatch}/${counted}/${next}/${closed} count=${text('.preview-find-count')}`
      )
    },
  )
  await check('zoom: double click opens viewer and Esc closes it', async () => {
    getEditorBridge()?.command('selectAll')
    getEditorBridge()?.insert(
      '```mermaid\ngraph TD\n  A[Alpha] --> B[Beta]\n```',
    )
    ui.view = 'preview'
    await until(() => Boolean(q('#preview .mermaid-diagram')), 12000)
    q('#preview .mermaid-diagram')!.dispatchEvent(
      new MouseEvent('dblclick', { bubbles: true, cancelable: true }),
    )
    const opened = await until(() => Boolean(q('.zoom-viewer')))
    press(document, 'Escape')
    const closed = await until(() => !q('.zoom-viewer'))
    ui.view = 'edit'
    return (opened && closed) || `${opened}/${closed}`
  })
  await check(
    'palette: grouped results, prefixes, recents and to-do toggle',
    async () => {
      const note = library.selectedNote!
      await library.editBody(
        note.id,
        `${note.body}\n\n## Installation\n\n- [ ] Run setup`,
      )
      ui.requestEditorReload()
      await sleep(300)
      await run('quick')
      await until(() => Boolean(q('#quickQuery')))
      const recent = await until(() => text('#quickResults').includes('Recent'))
      setValue('#quickQuery', '@inst')
      const headings = await until(() =>
        text('#quickResults').includes('Installation'),
      )
      press(q('#quickQuery')!, 'Enter')
      await sleep(200)
      await run('quick')
      await until(() => Boolean(q('#quickQuery')))
      setValue('#quickQuery', '[]setup')
      const todos = await until(() =>
        text('#quickResults').includes('Run setup'),
      )
      press(q('#quickQuery')!, 'Enter', { ctrlKey: true })
      const toggled = await until(() =>
        (library.selectedNote?.body ?? '').includes('- [x] Run setup'),
      )
      await run('quick')
      await until(() => Boolean(q('#quickQuery')))
      setValue('#quickQuery', 'note')
      const grouped = await until(
        () =>
          qa('.quick-group').length >= 2 &&
          q<HTMLInputElement>('#quickQuery')?.value === 'note',
      )
      modal.closeQuick()
      setValue('#quickQuery', '')
      return (
        (recent && headings && todos && toggled && grouped) ||
        `${recent}/${headings}/${todos}/${toggled}/${grouped}`
      )
    },
  )
  await check(
    'activity: empty profile shows zero streaks and heatmap',
    async () => {
      const before = library.library?.activity ?? {}
      library.library!.activity = {}
      modal.open({ kind: 'activity' })
      const opened = await until(() => Boolean(q('#activityHeatmap')))
      const zero =
        text('#currentStreak') === '0' &&
        text('#longestStreak') === '0' &&
        qa('#activityHeatmap rect').length === 52 * 7 &&
        qa('#activityHeatmap rect[data-count="0"]').length === 52 * 7
      modal.close()
      library.library!.activity = before
      return (opened && zero) || `${opened}/${zero}`
    },
  )
  await check(
    'notes: multi-select summary, bulk tag and undo trash',
    async () => {
      await library.showAllNotes()
      await until(() => qa('.note-item').length >= 3)
      const cards = qa('.note-item')
      click(cards[0])
      cards[1].dispatchEvent(
        new MouseEvent('click', { bubbles: true, ctrlKey: true }),
      )
      const summary = await until(
        () => text('#bulkSummary h2').trim() === '2 notes selected',
      )
      setValue('#bulkTag', 'bulk-tag')
      click('#bulkAddTag')
      const tagged = await until(
        () =>
          library.allNotes.filter((n) => n.tags?.includes('bulk-tag'))
            .length === 2,
      )
      click('#bulkTrash')
      const trashed = await until(() => Boolean(q('#undoBulk')))
      click('#undoBulk')
      const restored = await until(
        () =>
          library.activeNotes.filter((n) => n.tags?.includes('bulk-tag'))
            .length === 2,
      )
      library.clearSelection()
      return (
        (summary && tagged && trashed && restored) ||
        `${summary}/${tagged}/${trashed}/${restored}`
      )
    },
  )
  await check('notes: Ctrl+D duplicates with title suffix', async () => {
    await library.openNote(library.activeNotes[0].id)
    const title = library.selectedNote!.title
    press(document, 'd', { ctrlKey: true })
    return until(() => library.selectedNote?.title === `${title} (copy)`)
  })
  await check('notebooks: icon, path and starter template', async () => {
    await library.showAllNotes()
    const book = library.notebooks[0]
    await library.setNotebookIcon(book.id, '📚')
    const icon = await until(() => text('#notebooks').includes('📚'))
    setValue('#search', '-zzzz')
    await sleep(250)
    setValue('#search', 'status:Active')
    await sleep(250)
    const hasPath = qa('.note-item-book').some(
      (el) =>
        text('.note-item-book').includes('›') || el.textContent?.includes('›'),
    )
    setValue('#search', '')
    await sleep(250)
    modal.open({ kind: 'notebookName', parentId: null })
    await until(() => Boolean(q('#notebookTemplate')))
    const select = q<HTMLSelectElement>('#notebookTemplate')!
    select.value = 'notebook:knowledge-base'
    select.dispatchEvent(new Event('change', { bubbles: true }))
    click(
      byText('#settingsDialog button, .modal-footer button, button', 'Save'),
    )
    await sleep(400)
    modal.close()
    const created = await until(
      () =>
        library.notebooks.some((b) => b.name === 'Knowledge base') &&
        library.activeNotes.some((n) => n.title === 'Inbox note'),
    )
    return (icon && hasPath && created) || `${icon}/${hasPath}/${created}`
  })
  await uiStateService.update({ parityReport: results } as never)
  return results
}

function firstBodyIncludes(fragment: string) {
  return (useNoteList().selectedNote.value?.body ?? '').includes(fragment)
}
