import { defineStore } from 'pinia'
import type { ModalState } from '../types/modal'

export const useModalStore = defineStore('modal', {
  state: () => ({
    current: null as ModalState | null,
    serial: 0,
    quickOpen: false,
  }),
  actions: {
    open(modal: ModalState) {
      this.quickOpen = false
      this.serial++
      this.current = modal
    },
    close() {
      this.current = null
    },
    openQuick() {
      this.current = null
      this.quickOpen = true
    },
    closeQuick() {
      this.quickOpen = false
    },
  },
})
