import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { TerminalService } from '../services/terminal/terminalService'

export const useTerminalStore = (service: TerminalService) =>
  defineStore('terminal', () => {
    const enabled = ref(false)
    const busy = ref(false)

    async function load() {
      enabled.value = (await service.state()).enabled
    }

    async function configure(value: boolean) {
      if (busy.value) return
      busy.value = true
      try {
        enabled.value = (await service.configure(value)).enabled
      } finally {
        busy.value = false
      }
    }

    return { enabled, busy, load, configure }
  })
