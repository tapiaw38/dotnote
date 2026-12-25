import { dialogService } from '../services/dialogs/dialogService'
import { libraryIoService } from '../services/libraryIo/libraryIoService'

export function useLibraryIo() {
  return {
    importFile: libraryIoService.importFile,
    importFolder: libraryIoService.importFolder,
    exportFile: libraryIoService.exportFile,
    exportTree: libraryIoService.exportTree,
    pickMarkdownFile: () => dialogService.markdownFile(),
    pickFolder: () => dialogService.folder(),
    pickMarkdownDestination: (name: string) => dialogService.saveMarkdown(name),
  }
}
