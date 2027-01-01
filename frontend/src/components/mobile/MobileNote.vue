<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useBacklinks } from '../../composables/useBacklinks'
import { useCommands } from '../../composables/useCommands'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { noteToolsMenuItems } from '../../menus/noteToolsMenu'
import { useUiStore } from '../../stores/uiStore'
import { isSeparator } from '../../types/menu'
import CollectionDetail from '../collections/CollectionDetail.vue'
import DnActionMenu from '../common/DnActionMenu.vue'
import UiIcon from '../common/UiIcon.vue'
import EditorMeta from '../editor/EditorMeta.vue'
import MarkdownEditorHost from '../editor/MarkdownEditorHost.vue'
import MarkdownPreview from '../editor/MarkdownPreview.vue'
import MobileFormatBar from './MobileFormatBar.vue'
import MobileReadingBar from './MobileReadingBar.vue'
import type { MobileNoteEmits } from './MobileNote.types'

const emit = defineEmits<MobileNoteEmits>()
const store = reactive({ ...useLibrary(), ...useNoteList(), ...useNoteSave() })
const ui = useUiStore()
const links = reactive(useBacklinks())
links.follow()
const { run } = useCommands()
const info = ref<HTMLButtonElement | null>(null)
const preview = ref<InstanceType<typeof MarkdownPreview> | null>(null)
const writing = ref(false)

const unsupported = new Set(['export', 'pasteImage'])
const note = computed(() => (store.collection ? null : store.selectedNote))
const previewing = computed(() => ui.view === 'preview')
const tools = computed(() =>
  note.value
    ? noteToolsMenuItems(note.value).filter(
        (item) => isSeparator(item) || !unsupported.has(item.id ?? ''),
      )
    : [],
)

function onFocus(event: FocusEvent) {
  writing.value = Boolean((event.target as Element).closest('.cm-content'))
}

function find() {
  if (previewing.value) preview.value?.openFind()
  else void run('find')
}
</script>

<template>
  <main class="m-note" aria-label="Note">
    <header class="m-note-head">
      <button
        type="button"
        class="m-icon m-back"
        aria-label="Back to notes"
        @click="emit('back')"
      >
        <UiIcon name="chevron-left" />
      </button>
      <span v-if="store.saveStatus === 'failed'" class="m-save-failed"
        >Save failed</span
      >
      <template v-if="note">
        <button
          type="button"
          class="m-icon"
          :aria-label="previewing ? 'Edit note' : 'Preview note'"
          @click="ui.view = previewing ? 'edit' : 'preview'"
        >
          <UiIcon :name="previewing ? 'pencil' : 'eye'" />
        </button>
        <button
          ref="info"
          type="button"
          class="m-icon"
          aria-label="Note tools"
          aria-haspopup="menu"
          @click="ui.toolsOpen = true"
        >
          <UiIcon name="info" />
        </button>
      </template>
    </header>
    <p v-if="ui.error" class="error" role="alert" @click="ui.error = ''">
      {{ ui.error }}
    </p>
    <CollectionDetail v-if="store.collection" />
    <p v-else-if="!note" class="m-empty">Select a note to read it here.</p>
    <div
      v-else
      class="editor m-writing"
      :class="previewing ? 'view-preview' : 'view-edit'"
    >
      <EditorMeta :note="note" :backlink-count="links.backlinks.length" />
      <div class="writing-area">
        <div class="edit-side" @focusin="onFocus" @focusout="writing = false">
          <MarkdownEditorHost />
        </div>
        <div class="preview-side"><MarkdownPreview ref="preview" /></div>
      </div>
      <MobileFormatBar v-if="writing && !previewing" />
      <MobileReadingBar v-else @find="find" />
    </div>
    <DnActionMenu
      v-if="ui.toolsOpen && note"
      :anchor="info"
      :items="tools"
      align="end"
      @pick="run"
      @close="ui.toolsOpen = false"
    />
  </main>
</template>
