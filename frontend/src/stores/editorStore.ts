import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { MarkdownService } from '../services/markdown/markdownService'
import { errorMessage } from '../utils/errors'

export const useEditorStore = (service: MarkdownService) =>
  defineStore('editor', () => {
    const lineNumbers = ref(false)
    const previewHtml = ref('')
    const previewNoteId = ref('')
    const previewError = ref('')
    let renderVersion = 0

    function setLineNumbers(enabled: boolean) {
      lineNumbers.value = enabled
    }

    async function renderPreview(noteId: string, body: string) {
      const version = ++renderVersion
      try {
        const html = await service.renderNote(noteId, body)
        if (version !== renderVersion) return
        previewNoteId.value = noteId
        previewHtml.value = html
        previewError.value = ''
      } catch (error) {
        if (version === renderVersion) previewError.value = errorMessage(error)
      }
    }

    function clearPreview() {
      renderVersion++
      previewHtml.value = ''
      previewError.value = ''
    }

    return {
      lineNumbers,
      previewHtml,
      previewNoteId,
      previewError,
      setLineNumbers,
      renderPreview,
      clearPreview,
    }
  })
