import { defineStore } from 'pinia'
import type { ModalState } from '../types/modal'

export const useModalStore = defineStore('modal', {
  state: () => ({
    current: null as ModalState | null,
    serial: 0,
    quickOpen: false,
    quickQuery: '',
    quickSerial: 0,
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
    openQuick(initialQuery = '') {
      this.current = null
      this.quickQuery = initialQuery
      this.quickOpen = true
      if (initialQuery) this.quickSerial++
    },
    closeQuick() {
      this.quickOpen = false
    },
  },
})
