import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { HttpApiService } from '../services/httpApi/httpApiService'
import type { HttpApiConfig, HttpApiState } from '../types/httpApi'

export const useHttpApiStore = (service: HttpApiService) =>
  defineStore('httpApi', () => {
    const state = ref<HttpApiState | null>(null)
    const busy = ref(false)

    async function run(task: () => Promise<HttpApiState>) {
      if (busy.value) return false
      busy.value = true
      try {
        state.value = await task()
        return true
      } finally {
        busy.value = false
      }
    }

    async function load() {
      state.value = await service.state()
    }

    const configure = (config: HttpApiConfig) =>
      run(() => service.configure(config))
    const regenerateToken = () => run(() => service.regenerateToken())

    return { state, busy, load, configure, regenerateToken }
  })
