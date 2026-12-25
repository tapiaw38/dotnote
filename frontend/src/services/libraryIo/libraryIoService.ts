import type { ExportSummary } from '../../types/libraryIo'
import {
  ExportMarkdownFile,
  ExportMarkdownTree,
  ImportMarkdownFile,
  ImportMarkdownFolder,
} from '../../../wailsjs/go/wailsadapter/LibraryIOAPI'

type RawSummary = Awaited<ReturnType<typeof ExportMarkdownFile>>['data']

const toSummary = (raw: RawSummary): ExportSummary => ({
  folder: raw.folder ?? '',
  file: raw.file ?? '',
  count: raw.count,
  attachments: raw.attachments,
  missingAttachments: raw.missingAttachments,
})

export const libraryIoService = {
  importFile: async (path: string, notebookId: string | null) =>
    (await ImportMarkdownFile({ path, notebookId: notebookId ?? undefined }))
      .data,
  importFolder: async (
    path: string,
    notebookId: string | null,
    createNotebook: boolean,
  ) =>
    (
      await ImportMarkdownFolder({
        path,
        notebookId: notebookId ?? undefined,
        createNotebook,
      })
    ).data,
  exportFile: async (path: string, noteId: string) =>
    toSummary((await ExportMarkdownFile({ path, noteId })).data),
  exportTree: async (parent: string, notebookId: string | null) =>
    toSummary(
      (
        await ExportMarkdownTree({
          parent,
          notebookId: notebookId ?? undefined,
        })
      ).data,
    ),
}
