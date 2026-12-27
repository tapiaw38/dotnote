import { defineStore } from 'pinia'
import { ref, shallowRef } from 'vue'
import type { LibraryService } from '../services/library/libraryService'
import type { Backlink } from '../types/library'

export const useBacklinkStore = (service: Pick<LibraryService, 'backlinks'>) =>
  defineStore('backlinks', () => {
    const noteId = ref<string | null>(null)
    const items = shallowRef<Backlink[]>([])
    let version = 0

    function reset() {
      version++
      noteId.value = null
      items.value = []
    }

    async function load(id: string) {
      const request = ++version
      try {
        const found = await service.backlinks(id)
        if (request !== version) return
        noteId.value = id
        items.value = found
      } catch (error) {
        if (request === version) throw error
      }
    }

    return { noteId, items, load, reset }
  })
