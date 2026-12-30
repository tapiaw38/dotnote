import {
  GetEditor,
  GetFolder,
  OpenCode,
  SetEditor,
  SetFolder,
} from '../../../wailsjs/go/wailsadapter/CodeLinksAPI'
import { wailsadapter } from '../../../wailsjs/go/models'
import type {
  CodeEditorOptions,
  CodeEditorSettings,
} from '../../types/codeLinks'

function toEditorOptions(
  value: Awaited<ReturnType<typeof GetEditor>>['data'],
): CodeEditorOptions {
  return {
    settings: {
      editor: value?.settings?.editor ?? '',
      terminal: value?.settings?.terminal ?? '',
      command: value?.settings?.command ?? '',
    },
    editors: value?.editors ?? [],
    terminals: value?.terminals ?? [],
  }
}

export const codeLinksService = {
  getEditor: async (): Promise<CodeEditorOptions> =>
    toEditorOptions((await GetEditor()).data),
  setEditor: async (settings: CodeEditorSettings): Promise<CodeEditorOptions> =>
    toEditorOptions(
      (await SetEditor(wailsadapter.CodeEditorRequest.createFrom(settings)))
        .data,
    ),
  getFolder: async (notebookId: string): Promise<string> =>
    (await GetFolder({ notebookId, folder: '' })).data?.folder ?? '',
  setFolder: async (notebookId: string, folder: string): Promise<string> =>
    (await SetFolder({ notebookId, folder })).data?.folder ?? '',
  open: (notebookId: string, path: string, line: number): Promise<void> =>
    OpenCode({ notebookId, path, line }),
}

export type CodeLinksService = typeof codeLinksService
