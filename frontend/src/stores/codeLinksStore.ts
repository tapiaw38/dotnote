import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { CodeLinksService } from '../services/codeLinks/codeLinksService'
import type {
  CodeEditorOptions,
  CodeEditorSettings,
  CodeFolder,
} from '../types/codeLinks'

export const useCodeLinksStore = (service: CodeLinksService) =>
  defineStore('codeLinks', () => {
    const options = ref<CodeEditorOptions>({
      settings: { editor: '', terminal: '', command: '' },
      editors: [],
      terminals: [],
    })
    const folders = ref<Record<string, CodeFolder>>({})

    async function loadEditor() {
      options.value = await service.getEditor()
    }

    async function setEditor(settings: CodeEditorSettings) {
      options.value = await service.setEditor(settings)
    }

    async function getFolder(notebookId: string) {
      const folder = await service.getFolder(notebookId)
      folders.value = { ...folders.value, [notebookId]: folder }
      return folder
    }

    async function setFolder(notebookId: string, folder: string) {
      const resolved = await service.setFolder(notebookId, folder)
      folders.value = { ...folders.value, [notebookId]: resolved }
      return resolved
    }

    async function open(notebookId: string, path: string, line: number) {
      await service.open(notebookId, path, line)
    }

    return {
      options,
      folders,
      loadEditor,
      setEditor,
      getFolder,
      setFolder,
      open,
    }
  })
