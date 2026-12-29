<script setup lang="ts">
import type {
  EditorBulkSummaryEmits,
  EditorBulkSummaryProps,
} from './EditorBulkSummary.types'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { computed, reactive } from 'vue'
import { noteStatuses, type NoteStatus } from '../../types/library'
import { notebookMenuItems } from '../../utils/notebookItems'
import DnDropdown from '../common/DnDropdown.vue'

const props = defineProps<EditorBulkSummaryProps>()
const emit = defineEmits<EditorBulkSummaryEmits>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const bulkTag = computed({
  get: () => props.tag,
  set: (value: string) => emit('update:tag', value),
})
const bulkNotebook = computed({
  get: () => props.notebook,
  set: (value: string) => emit('update:notebook', value),
})
const bulkStatus = computed({
  get: () => props.status,
  set: (value: NoteStatus) => emit('update:status', value),
})
const bulkNotebookItems = computed(() =>
  notebookMenuItems(store.notebooks, { root: 'Unfiled' }),
)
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
</script>

<template>
  <div id="bulkSummary" class="empty bulk-summary">
    <h2 id="bulkSelectionTitle">{{ store.selection.length }} notes selected</h2>
    <p class="dialog-hint">Actions apply to every selected note as one step.</p>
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
      <button id="bulkAddTag" type="button" @click="addBulkTag">Add tag</button>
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
</template>
