import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type { TemplateService } from '../services/templates/templateService'
import type { LibraryTemplate } from '../types/library'
import type { TemplateEntry } from '../types/templates'

export const useTemplateStore = (
  service: TemplateService,
  catalogService: Pick<LibraryService, 'listTemplates'>,
) =>
  defineStore('templates', () => {
    const catalog = ref<TemplateEntry[]>([])
    const custom = ref<LibraryTemplate[]>([])

    const allTemplates = computed(() => {
      const ids = new Set(custom.value.map((item) => item.id))
      return catalog.value.map((template) => ({
        ...template,
        custom: ids.has(template.id),
      }))
    })

    const fetchCatalog = () => catalogService.listTemplates()

    function replace(next: TemplateEntry[], own: LibraryTemplate[]) {
      catalog.value = next
      custom.value = own
    }

    async function save(template: LibraryTemplate) {
      await service.save(template)
      const at = custom.value.findIndex((item) => item.id === template.id)
      if (at >= 0) custom.value[at] = template
      else custom.value.push(template)
      catalog.value = await catalogService.listTemplates()
    }

    async function remove(id: string) {
      await service.remove(id)
      custom.value = custom.value.filter((template) => template.id !== id)
      catalog.value = await catalogService.listTemplates()
    }

    return { catalog, allTemplates, fetchCatalog, replace, save, remove }
  })
