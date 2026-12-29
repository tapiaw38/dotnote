<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { computed, nextTick, ref, reactive } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import type { EditorView } from '../../types/layout'
import type { NoteStatus } from '../../types/library'
import DnActionMenu from '../common/DnActionMenu.vue'
import { useCommands } from '../../composables/useCommands'
import { useBacklinks } from '../../composables/useBacklinks'
import { usePreview } from '../../composables/usePreview'
import { noteToolsMenuItems } from '../../menus/noteToolsMenu'
import EditorFooter from './EditorFooter.vue'
import CollectionDetail from '../collections/CollectionDetail.vue'
import MarkdownEditorHost from './MarkdownEditorHost.vue'
import MarkdownPreview from './MarkdownPreview.vue'
import EditorToolbar from './EditorToolbar.vue'
import EditorBulkSummary from './EditorBulkSummary.vue'
import EditorEmptyState from './EditorEmptyState.vue'
import EditorMeta from './EditorMeta.vue'

const store = reactive({ ...useLibrary(), ...useNoteList(), ...useNoteSave() })
const ui = useUiStore()
const settings = reactive(useEditorSettings())
const { holdMiddleClick } = usePreview()
const { run } = useCommands()
const links = reactive(useBacklinks())
links.follow()
const toolbar = ref<InstanceType<typeof EditorToolbar> | null>(null)
const editor = ref<InstanceType<typeof MarkdownEditorHost> | null>(null)

const note = computed(() => store.selectedNote)
const bulkTag = ref('')
const bulkNotebook = ref('')
const bulkStatus = ref<NoteStatus>('Active')

const wordCount = computed(() => {
  const body = note.value?.body.trim() ?? ''
  return body ? body.split(/\s+/).length : 0
})

function closeTools() {
  ui.toolsOpen = false
  toolbar.value?.toolsButton?.focus({ preventScroll: true })
}

async function setView(view: EditorView) {
  if (!note.value) return
  ui.view = view
  if (view !== 'preview') {
    await nextTick()
    editor.value?.focus()
  }
}
</script>

<template>
  <main
    class="editor-pane"
    :class="{ 'no-note': !note || Boolean(store.collection) }"
  >
    <p
      v-if="ui.error"
      id="error"
      class="error"
      role="alert"
      title="Click to dismiss"
      @click="ui.error = ''"
    >
      {{ ui.error }}
    </p>
    <EditorToolbar ref="toolbar" @view="setView" />
    <CollectionDetail v-if="store.collection" />
    <EditorBulkSummary
      v-else-if="store.selection.length > 1"
      v-model:tag="bulkTag"
      v-model:notebook="bulkNotebook"
      v-model:status="bulkStatus"
    />
    <EditorEmptyState v-else-if="!note" />
    <div v-else id="editor" class="editor" :class="`view-${ui.view}`">
      <EditorMeta :note="note" :backlink-count="links.backlinks.length" />
      <div class="writing-area">
        <div class="edit-side">
          <MarkdownEditorHost ref="editor" />
        </div>
        <div
          class="preview-side"
          @mousedown="holdMiddleClick"
          @mouseup="holdMiddleClick"
          @auxclick="holdMiddleClick"
        >
          <MarkdownPreview />
        </div>
      </div>
      <EditorFooter
        :word-count="wordCount"
        :updated-at="note.updatedAt"
        :line-numbers="settings.lineNumbers"
        :save-status="store.saveStatus"
        @format="editor?.format($event)"
        @toggle-lines="settings.setLineNumbers(!settings.lineNumbers)"
      />
    </div>
    <DnActionMenu
      v-if="ui.toolsOpen && note"
      :anchor="toolbar?.toolsButton ?? null"
      :items="noteToolsMenuItems(note)"
      align="start"
      @pick="run"
      @close="closeTools"
    />
  </main>
</template>
