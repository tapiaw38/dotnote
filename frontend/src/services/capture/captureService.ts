import {
  Close,
  CloseWithoutSaving,
  GetContext,
  Sync,
} from '../../../wailsjs/go/wailsadapter/CaptureAPI'

export const captureService = {
  context: async () => ({
    notebookId: (await GetContext())?.data?.notebookId ?? null,
  }),
  sync: (title: string, body: string) => Sync({ title, body }),
  close: () => Close(),
  closeWithoutSaving: () => CloseWithoutSaving(),
}

export type CaptureService = typeof captureService
