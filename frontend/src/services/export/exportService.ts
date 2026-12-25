import { wailsadapter } from '../../../wailsjs/go/models'
import {
  ExportNoteHTML,
  ExportNotePDF,
  ExportNotebookHTML,
  RenderPageHTML,
} from '../../../wailsjs/go/wailsadapter/ExportAPI'
import type { ExportPage } from '../../types/export'
import { baseName } from '../../utils/paths'

const fileName = (path: string, title: string, extension: string) =>
  baseName(path) || `${title || 'note'}.${extension}`

export const exportService = {
  async standaloneNoteHTML(page: ExportPage) {
    const entry = { ...page, filename: `${page.title || 'Untitled note'}.html` }
    const request = wailsadapter.RenderPageHTMLRequest.createFrom({
      page: entry,
      pages: [entry],
    })
    return (await RenderPageHTML(request)).data
  },
  async exportNoteHTML(page: ExportPage, path: string) {
    const entry = { ...page, filename: fileName(path, page.title, 'html') }
    await ExportNoteHTML(
      wailsadapter.ExportNoteHTMLRequest.createFrom({
        path,
        page: entry,
        pages: [entry],
      }),
    )
  },
  async exportNotebookHTML(pages: ExportPage[], folder: string) {
    const request = wailsadapter.ExportNotebookHTMLRequest.createFrom({
      folder,
      pages,
    })
    return (await ExportNotebookHTML(request)).data
  },
  async exportNotePDF(
    page: ExportPage,
    path: string,
    pageSize: 'A4' | 'Letter',
  ) {
    const entry = { ...page, filename: fileName(path, page.title, 'pdf') }
    const request = { path, page: entry, pages: [entry], pageSize }
    await ExportNotePDF(wailsadapter.ExportNotePDFRequest.createFrom(request))
  },
}

export type ExportService = typeof exportService
