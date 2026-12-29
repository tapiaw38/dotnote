<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useAgent } from '../../composables/useAgent'
import { useFolderSync } from '../../composables/useFolderSync'
import { useSettings } from '../../composables/useSettings'
import { computed, nextTick, ref, reactive } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import type { EditorView } from '../../types/layout'
import { noteStatuses, type NoteStatus } from '../../types/library'
import AppMenuButton from '../common/AppMenuButton.vue'
import DnActionMenu from '../common/DnActionMenu.vue'
import DnDropdown from '../common/DnDropdown.vue'
import { notebookMenuItems } from '../../utils/notebookItems'
import UiIcon from '../common/UiIcon.vue'
import { useCommands } from '../../composables/useCommands'
import { useBacklinks } from '../../composables/useBacklinks'
import { usePreview } from '../../composables/usePreview'
import { noteToolsMenuItems } from '../../menus/noteToolsMenu'
import EditorFooter from './EditorFooter.vue'
import CollectionDetail from '../collections/CollectionDetail.vue'
import MarkdownEditorHost from './MarkdownEditorHost.vue'
import MarkdownPreview from './MarkdownPreview.vue'
import NoteMeta from './NoteMeta.vue'
import NoteNotice from './NoteNotice.vue'
import WindowControls from './WindowControls.vue'

const store = reactive({ ...useLibrary(), ...useNoteList(), ...useNoteSave() })
const ui = useUiStore()
const agent = reactive(useAgent())
const preferences = reactive(useSettings())
const settings = reactive(useEditorSettings())
const sync = reactive(useFolderSync())
const { holdMiddleClick } = usePreview()
const { run } = useCommands()
const links = reactive(useBacklinks())
links.follow()
const toolsButton = ref<HTMLButtonElement | null>(null)
const editor = ref<InstanceType<typeof MarkdownEditorHost> | null>(null)

const note = computed(() => store.selectedNote)
const emptyReason = computed(() => {
  if (store.search)
    return ['No matching notes', 'Try another search or clear the filter.']
  if (store.unreadOnly)
    return [
      'You’re all caught up',
      'Notes changed by an agent appear here until you read them.',
    ]
  if (store.pinnedOnly)
    return ['No pinned notes', 'Pin a note to keep it at hand here.']
  if (store.status)
    return [
      `No ${store.status} notes`,
      'Set a status below a note’s title to track it here.',
    ]
  if (store.tag)
    return ['No notes with this tag', 'Add the tag to a note to see it here.']
  return null
})
const bulkTag = ref('')
const bulkNotebook = ref('')
const bulkNotebookItems = computed(() =>
  notebookMenuItems(store.notebooks, { root: 'Unfiled' }),
)
const bulkStatus = ref<NoteStatus>('Active')

function addBulkTag() {
  if (!bulkTag.value.trim()) return
  void store.bulkAddTag(bulkTag.value.trim())
  bulkTag.value = ''
}
function removeBulkTag() {
  if (!bulkTag.value.trim()) return
  void store.bulkRemoveTag(bulkTag.value.trim())
  bulkTag.value = ''
}
const wordCount = computed(() => {
  const body = note.value?.body.trim() ?? ''
  return body ? body.split(/\s+/).length : 0
})

function closeTools() {
  ui.toolsOpen = false
  toolsButton.value?.focus({ preventScroll: true })
}

async function setView(view: EditorView) {
  if (!note.value) return
  ui.view = view
  if (view !== 'preview') {
    await nextTick()
    editor.value?.focus()
  }
}
const views: { id: EditorView; label: string; title: string; icon: string }[] =
  [
    {
      id: 'edit',
      label: 'Edit',
      title: 'Toggle preview (Ctrl+E)',
      icon: 'pencil',
    },
    {
      id: 'split',
      label: 'Split view',
      title: 'Toggle split view (Ctrl+P)',
      icon: 'chrome-split',
    },
    {
      id: 'preview',
      label: 'Preview',
      title: 'Toggle preview (Ctrl+E)',
      icon: 'eye',
    },
  ]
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
    <div class="editor-toolbar title-drag">
      <div class="note-toolbar">
        <div class="toolbar-nav">
          <AppMenuButton v-if="ui.focus" button-id="openAppMenuFromEditor" />
          <button
            id="toggleFocus"
            class="icon-button"
            :title="
              ui.focus
                ? 'Exit focus mode (Ctrl+Shift+D)'
                : 'Focus mode (Ctrl+Shift+D)'
            "
            aria-label="Focus mode"
            :aria-pressed="ui.focus"
            @click="ui.toggleFocus()"
          >
            <UiIcon :name="ui.focus ? 'chrome-unfocus' : 'chrome-focus'" />
          </button>
          <button
            id="backNote"
            class="icon-button"
            title="Previous note (Alt+Left)"
            aria-label="Previous note"
            :disabled="store.trailStepIndex(-1) < 0"
            @click="store.stepNote(-1)"
          >
            <UiIcon name="chrome-back" />
          </button>
          <button
            id="forwardNote"
            class="icon-button"
            title="Next note (Alt+Right)"
            aria-label="Next note"
            :disabled="store.trailStepIndex(1) < 0"
            @click="store.stepNote(1)"
          >
            <UiIcon name="chrome-forward" />
          </button>
          <button
            id="settingsCompact"
            class="icon-button"
            @click="run('settings')"
            title="Settings"
            aria-label="Settings"
          >
            <UiIcon name="settings" />
          </button>
        </div>
        <div class="view-switch" aria-label="Editor view">
          <button
            v-for="view in views"
            :key="view.id"
            :class="{ selected: ui.view === view.id }"
            :aria-label="view.label"
            :title="view.title"
            @click="setView(view.id)"
          >
            <UiIcon :name="view.icon" />
          </button>
        </div>
        <div class="toolbar-actions">
          <button
            v-if="agent.agent.pending.length && !agent.panelInView"
            id="openPendingProposals"
            type="button"
            class="icon-button pending-proposals"
            :title="agent.reviewLabel"
            :aria-label="agent.reviewLabel"
            @click="run('reviewProposals')"
          >
            <UiIcon name="agent" />
            <span aria-hidden="true">{{ agent.agent.pending.length }}</span>
          </button>
          <button
            id="openNoteTools"
            ref="toolsButton"
            class="icon-button"
            aria-haspopup="menu"
            :aria-expanded="ui.toolsOpen"
            @click="ui.toolsOpen = !ui.toolsOpen"
            title="Note tools"
            aria-label="Note tools"
          >
            <UiIcon name="chrome-overflow" />
          </button>
        </div>
      </div>
      <WindowControls />
    </div>
    <CollectionDetail v-if="store.collection" />
    <div
      v-else-if="store.selection.length > 1"
      id="bulkSummary"
      class="empty bulk-summary"
    >
      <h2 id="bulkSelectionTitle">
        {{ store.selection.length }} notes selected
      </h2>
      <p class="dialog-hint">
        Actions apply to every selected note as one step.
      </p>
      <div class="bulk-actions">
        <DnDropdown
          variant="field"
          label="Bulk notebook"
          :value="bulkNotebook"
          :items="bulkNotebookItems"
          :display-label="
            bulkNotebookItems.find((item) => item.value === bulkNotebook)
              ?.label ?? 'Unfiled'
          "
          search-placeholder="Search notebooks..."
          empty-label="No notebooks found"
          @change="bulkNotebook = $event"
        />
        <button
          id="bulkMove"
          type="button"
          @click="store.bulkMove(bulkNotebook || null)"
        >
          Move
        </button>
        <input
          id="bulkTag"
          v-model="bulkTag"
          type="text"
          maxlength="64"
          placeholder="Tag"
          aria-label="Bulk tag"
        />
        <button id="bulkAddTag" type="button" @click="addBulkTag">
          Add tag
        </button>
        <button id="bulkRemoveTag" type="button" @click="removeBulkTag">
          Remove tag
        </button>
        <select id="bulkStatus" v-model="bulkStatus" aria-label="Bulk status">
          <option v-for="status in noteStatuses" :key="status" :value="status">
            {{ status }}
          </option>
        </select>
        <button
          id="bulkSetStatus"
          type="button"
          @click="store.bulkStatus(bulkStatus)"
        >
          Set status
        </button>
        <button id="bulkPin" type="button" @click="store.bulkPin(true)">
          Pin
        </button>
        <button id="bulkUnpin" type="button" @click="store.bulkPin(false)">
          Unpin
        </button>
        <button
          id="bulkTrash"
          type="button"
          class="danger"
          @click="store.bulkTrash()"
        >
          Move to Trash
        </button>
        <button id="bulkClear" type="button" @click="store.clearSelection()">
          Clear selection
        </button>
      </div>
    </div>
    <div v-else-if="!note" id="empty" class="note-empty-state">
      <img src="../../assets/icons/note-empty.svg" alt="" aria-hidden="true" />
      <template v-if="emptyReason">
        <h2>{{ emptyReason[0] }}</h2>
        <p>{{ emptyReason[1] }}</p>
      </template>
      <template v-else>
        <h2>No note selected</h2>
        <p>Choose a note or start writing a new one.</p>
        <div class="note-empty-actions">
          <button type="button" class="primary" @click="run('newNote')">
            New note
            <kbd v-if="preferences.shortcuts.newNote">{{
              preferences.shortcuts.newNote.keys
            }}</kbd>
          </button>
          <button type="button" @click="run('templates')">
            Use a template
            <kbd v-if="preferences.shortcuts.templates">{{
              preferences.shortcuts.templates.keys
            }}</kbd>
          </button>
        </div>
      </template>
    </div>
    <div v-else id="editor" class="editor" :class="`view-${ui.view}`">
      <NoteMeta
        :note="note"
        :notebooks="store.notebooks"
        :known-tags="store.tagCounts"
        :backlink-count="links.backlinks.length"
        @backlinks="run('backlinks')"
        @title="store.editTitle(note.id, $event)"
        @notebook="store.moveNote(note.id, $event)"
        @status="store.setStatusOf(note.id, $event as NoteStatus)"
        @tags="store.setTags(note.id, $event)"
      />
      <NoteNotice
        v-for="file in sync.missingFiles(note.id)"
        :key="file.notebookId"
        class="note-file-missing"
      >
        The linked file “{{ file.path }}” is missing. Your changes stay in
        Dotnote and are not written.
        <template #actions>
          <button
            type="button"
            class="note-recreate-file"
            @click="sync.recreateFile(file.notebookId, note.id)"
          >
            Recreate file
          </button>
          <button
            type="button"
            class="note-skip-sync"
            @click="sync.skipNote(file.notebookId, note.id)"
          >
            Stop syncing this note
          </button>
        </template>
      </NoteNotice>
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
      :anchor="toolsButton"
      :items="noteToolsMenuItems(note)"
      align="start"
      @pick="run"
      @close="closeTools"
    />
  </main>
</template>
