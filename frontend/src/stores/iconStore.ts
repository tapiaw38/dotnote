import { defineStore } from 'pinia'
import { shallowRef } from 'vue'
import type { IconService } from '../services/icons/iconService'
import type { IconCatalog } from '../types/icons'

export const useIconStore = (service: IconService) =>
  defineStore('icons', () => {
    const catalog = shallowRef<IconCatalog | null>(null)
    let pending: Promise<void> | undefined

    function load() {
      pending ??= service.load().then(
        (loaded) => {
          catalog.value = loaded
        },
        (error) => {
          pending = undefined
          throw error
        },
      )
      return pending
    }

    return { catalog, load }
  })
