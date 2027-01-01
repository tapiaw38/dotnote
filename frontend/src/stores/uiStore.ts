import { defineStore } from 'pinia'
import type { EditorView, NoticeLevel, PaneName, Theme } from '../types/layout'

export const useUiStore = defineStore('ui', {
  state: () => ({
    sidebarHidden: false,
    focus: false,
    view: 'edit' as EditorView,
    widths: { sidebar: null, list: null } as Record<PaneName, number | null>,
    statusesOpen: true,
    tagsOpen: true,
    tagsByCount: false,
    notebooksByCount: false,
    maximized: false,
    notice: '',
    noticeLevel: 'success' as NoticeLevel,
    warnings: [] as string[],
    error: '',
    toolsOpen: false,
    titleFocus: 0,
    theme: 'system' as Theme,
    prefsMessage: '',
    profileSurface: false,
    editorFocus: 0,
    focusSearch: 0,
    editorReload: 0,
    agentChanges: {} as Record<string, string>,
    distractionFree: false,
    recentCommands: [] as string[],
    recentNotes: [] as string[],
  }),
  actions: {
    notify(message: string, level: NoticeLevel = 'success') {
      this.notice = message
      this.noticeLevel = level
    },
    warn(message: string) {
      if (!this.warnings.includes(message)) this.warnings.push(message)
    },
    dismissWarning(message: string) {
      this.warnings = this.warnings.filter((warning) => warning !== message)
    },
    toggleSidebar() {
      this.sidebarHidden = !this.sidebarHidden
    },
    toggleFocus() {
      this.focus = !this.focus
    },
    toggleDistractionFree() {
      this.distractionFree = !this.distractionFree
    },
    rememberCommand(id: string) {
      this.recentCommands = [
        id,
        ...this.recentCommands.filter((item) => item !== id),
      ].slice(0, 8)
    },
    rememberNote(id: string) {
      this.recentNotes = [
        id,
        ...this.recentNotes.filter((item) => item !== id),
      ].slice(0, 8)
    },
    setWidth(pane: PaneName, width: number | null) {
      this.widths[pane] = width
    },
    requestTitleFocus() {
      this.titleFocus++
    },
    requestEditorFocus() {
      this.editorFocus++
    },
    rememberAgentChange(id: string, previous: string) {
      this.agentChanges[id] ??= previous
    },
    forgetAgentChange(id: string) {
      delete this.agentChanges[id]
    },
    forgetAgentChanges() {
      this.agentChanges = {}
    },
    requestEditorReload() {
      this.editorReload++
    },
  },
})
