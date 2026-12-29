<script setup lang="ts">
import { useEditorSettings } from '../composables/useEditorSettings'
import { onMounted, ref, watch, reactive } from 'vue'
import { useShortcuts } from '../composables/useShortcuts'
import { useAgentPanelFocus } from '../composables/useAgentPanel'
import AppSidebar from '../components/sidebar/AppSidebar.vue'
import NoteListPane from '../components/notes/NoteListPane.vue'
import EditorPane from '../components/editor/EditorPane.vue'
import ModalHost from '../components/modals/ModalHost.vue'
import NoticeToast from '../components/common/NoticeToast.vue'
import FolderPausedNotice from '../components/common/FolderPausedNotice.vue'
import { useLibrarySync } from '../composables/useLibrarySync'
import { useCaptureHost } from '../composables/useCaptureHost'
import { useNoteList } from '../composables/useNoteList'
import { usePaneLayout } from '../composables/usePaneLayout'
import { useUiStore } from '../stores/uiStore'

const ui = useUiStore()
const editorSettings = reactive(useEditorSettings())
const store = reactive(useNoteList())
useLibrarySync()
useCaptureHost()
useShortcuts()
useAgentPanelFocus()

watch(
  () => store.noteId,
  (id) => store.trackNote(id),
  { immediate: true },
)
const app = ref<HTMLElement | null>(null)
const sidebar = ref<{ $el: HTMLElement } | null>(null)
const listPane = ref<{ $el: HTMLElement } | null>(null)
const motion = ref(false)

const layout = usePaneLayout(
  app,
  () => sidebar.value?.$el,
  () => listPane.value?.$el,
)

onMounted(() => {
  requestAnimationFrame(() => (motion.value = true))
})
</script>

<template>
  <div
    ref="app"
    class="app"
    :class="{
      'hide-sidebar': ui.sidebarHidden,
      'focus-mode': ui.focus,
      'distraction-free': ui.distractionFree,
      'layout-motion': motion,
      'show-status-bars': editorSettings.settings.statusBars,
      'resizing-panes': layout.resizing.value !== null,
    }"
    :style="layout.style.value"
  >
    <AppSidebar ref="sidebar" :inert="ui.sidebarHidden || ui.focus" />
    <NoteListPane
      ref="listPane"
      :inert="ui.focus"
      :widths="{
        sidebar: layout.widthOf('sidebar'),
        list: layout.widthOf('list'),
      }"
      :maxima="{
        sidebar: layout.maximum('sidebar'),
        list: layout.maximum('list'),
      }"
      :limits="layout.limits"
      @split-start="layout.start"
      @split-reset="layout.reset"
      @split-key="layout.key"
    />
    <EditorPane />
    <NoticeToast />
    <FolderPausedNotice />
    <ModalHost />
  </div>
</template>
