import { renderExportPages } from '../preview/exportRenderer'
import { dialogService } from '../services/dialogs/dialogService'
import { exportService } from '../services/export/exportService'
import { markdownService } from '../services/markdown/markdownService'
import { useUiStore } from '../stores/uiStore'
import type { Note } from '../types/library'
import { useNotices } from './useNotices'
import { useSettings } from './useSettings'

export function useExport() {
  const ui = useUiStore()
  const { settings } = useSettings()
  const { fail } = useNotices()

  async function renderNote(note: Note) {
    const [page] = await renderExportPages([note], markdownService.render)
    return page
  }

  async function exportTo(
    choosePath: () => Promise<string>,
    write: (path: string) => Promise<void>,
    label: string,
  ) {
    try {
      const path = await choosePath()
      if (!path) return
      await write(path)
      ui.notify(`Exported ${label} to ${path}`)
    } catch (error) {
      fail(error)
    }
  }

  async function exportNotebookHtml(notes: Note[]) {
    try {
      const folder = await dialogService.folder()
      if (!folder) return
      const pages = await renderExportPages(notes, markdownService.render)
      const count = await exportService.exportNotebookHTML(pages, folder)
      ui.notify(
        `Exported ${count} ${count === 1 ? 'note' : 'notes'} as HTML to ${folder}`,
      )
    } catch (error) {
      fail(error)
    }
  }

  return {
    exportNotebookHtml,
    exportNoteHtml: (note: Note) =>
      exportTo(
        () => dialogService.saveAny(`${note.title || 'note'}.html`),
        async (path) =>
          exportService.exportNoteHTML(await renderNote(note), path),
        'HTML',
      ),
    exportNotePdf: (note: Note) =>
      exportTo(
        () => dialogService.savePdf(`${note.title || 'note'}.pdf`),
        async (path) =>
          exportService.exportNotePDF(
            await renderNote(note),
            path,
            settings.value.pdfPageSize,
          ),
        'PDF',
      ),
  }
}
