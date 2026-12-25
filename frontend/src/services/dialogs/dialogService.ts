import {
  ChooseDirectory,
  ChooseFile,
  ChooseSaveFile,
} from '../../../wailsjs/go/wailsadapter/DialogAPI'
import { wailsadapter } from '../../../wailsjs/go/models'

const filter = (name: string, pattern: string) => ({ name, pattern })

const markdownFilters = [filter('Markdown', '*.md;*.markdown')]
const pdfFilters = [filter('PDF', '*.pdf')]
const backupFilters = [filter('Dotnote backup', '*.sqlite')]

type Scripted = { __dotnoteDialogs?: string[] }

async function scripted(): Promise<string | undefined> {
  if (import.meta.env.VITE_CAPTURE_HOOKS !== '1') return undefined
  return (window as unknown as Scripted).__dotnoteDialogs?.shift()
}

async function through(open: () => Promise<{ data: string }>) {
  return (await scripted()) ?? (await open()).data
}

const openFile = (filters: { name: string; pattern: string }[]) => () =>
  ChooseFile(wailsadapter.ChooseFileRequest.createFrom({ filters }))

const saveFile =
  (defaultName: string, filters: { name: string; pattern: string }[]) => () =>
    ChooseSaveFile(
      wailsadapter.ChooseSaveFileRequest.createFrom({ defaultName, filters }),
    )

export const dialogService = {
  markdownFile: () => through(openFile(markdownFilters)),
  backupFile: () => through(openFile(backupFilters)),
  folder: () => through(() => ChooseDirectory()),
  saveMarkdown: (name: string) => through(saveFile(name, markdownFilters)),
  saveBackup: (name: string) => through(saveFile(name, backupFilters)),
  savePdf: (name: string) => through(saveFile(name, pdfFilters)),
  saveAny: (name: string) => through(saveFile(name, [])),
}
