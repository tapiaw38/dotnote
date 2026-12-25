import { storeToRefs } from 'pinia'
import { libraryService } from '../services/library/libraryService'
import { templateService } from '../services/templates/templateService'
import { useLibraryStore } from '../stores/libraryStore'
import { useNoteListStore } from '../stores/noteListStore'
import { useTemplateStore } from '../stores/templateStore'
import { useNoteSave } from './useNoteSave'
import { useNoteScope } from './useNoteScope'
import { useNotices } from './useNotices'

export function useTemplates() {
  const library = useLibraryStore(libraryService)()
  const list = useNoteListStore(libraryService)()
  const templates = useTemplateStore(templateService, libraryService)()
  const { syncCollection } = useNoteScope()
  const { flushSave } = useNoteSave()
  const { attempt } = useNotices()
  const { catalog, allTemplates } = storeToRefs(templates)

  async function loadTemplates() {
    const next = await templates.fetchCatalog()
    templates.replace(next, library.library?.templates ?? [])
  }

  async function saveTemplate(
    title: string,
    body: string,
    id: string | null = null,
  ) {
    await attempt(async () => {
      await flushSave()
      const template = { id: id ?? crypto.randomUUID(), title, body }
      await templates.save(template)
      list.collectionId = template.id
    })
  }

  async function removeTemplate(id: string) {
    await attempt(async () => {
      await flushSave()
      await templates.remove(id)
      syncCollection()
    })
  }

  return {
    catalog,
    allTemplates,
    templates: allTemplates,
    pickerTemplates: allTemplates,
    loadTemplates,
    saveTemplate,
    removeTemplate,
  }
}
