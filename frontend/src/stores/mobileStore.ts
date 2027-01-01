import { defineStore } from 'pinia'

export const useMobileStore = defineStore('mobile', {
  state: () => ({ noteOpen: false, drawerOpen: false }),
  actions: {
    openNote() {
      this.noteOpen = true
      this.drawerOpen = false
    },
    closeNote() {
      this.noteOpen = false
    },
    openDrawer() {
      this.drawerOpen = true
    },
    closeDrawer() {
      this.drawerOpen = false
    },
  },
})
