import { storeToRefs } from 'pinia'
import { ref } from 'vue'
import { httpApiService } from '../services/httpApi/httpApiService'
import { useHttpApiStore } from '../stores/httpApiStore'
import type { HttpApiConfig } from '../types/httpApi'
import { errorMessage } from '../utils/errors'

export function useHttpApi() {
  const store = useHttpApiStore(httpApiService)()
  const { state, busy } = storeToRefs(store)
  const message = ref('')

  async function attempt(task: () => Promise<unknown>) {
    message.value = ''
    try {
      await task()
    } catch (error) {
      message.value = errorMessage(error)
    }
  }

  const load = () => attempt(() => store.load())

  const configure = (config: HttpApiConfig) =>
    attempt(async () => {
      if (!(await store.configure(config))) return
      message.value = state.value?.running
        ? `Local HTTP API is running at ${state.value.addr}`
        : 'Local HTTP API is off.'
    })

  const regenerateToken = () =>
    attempt(async () => {
      if (await store.regenerateToken())
        message.value = 'Token regenerated. Old clients will receive 401.'
    })

  const copyToken = () =>
    attempt(async () => {
      if (!state.value?.token) return
      await navigator.clipboard.writeText(state.value.token)
      message.value = 'Token copied.'
    })

  return { state, busy, message, load, configure, regenerateToken, copyToken }
}
