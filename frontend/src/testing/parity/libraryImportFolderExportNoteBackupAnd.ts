import { script, sleep, q, text, click, until, byText } from './dom'
import type { ParityContext } from './context'

export const libraryImportFolderExportNoteBackupAnd = {
  name: 'library: import folder, export note, backup and guarded restore',
  run: async ({ library, modal, noteByTitle }: ParityContext) => {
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
}
