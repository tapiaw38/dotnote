<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import type { LinkPickerModalProps } from './LinkPickerModal.types'
import { computed, ref, watch, reactive } from 'vue'
import { getEditorBridge } from '../../composables/useCommands'
import { usePreview } from '../../composables/usePreview'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import type { Heading } from '../../types/outline'
import { errorMessage } from '../../utils/errors'
import { noteLinkText } from '../../utils/noteLinks'
import DnDropdown from '../common/DnDropdown.vue'
import ModalForm from './ModalForm.vue'

const { outline } = usePreview()
const props = defineProps<LinkPickerModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const ui = useUiStore()

const notes = computed(() =>
  [...store.activeNotes].sort(
    (a, b) =>
      Number(Boolean(b.pinned)) - Number(Boolean(a.pinned)) ||
      b.updatedAt - a.updatedAt ||
      a.id.localeCompare(b.id),
  ),
)
const target = ref(
  notes.value.find((note) => note.id !== props.noteId)?.id ?? props.noteId,
)
const heading = ref('')
const headings = ref<Heading[]>([])
const loading = ref(false)
let generation = 0

watch(
  target,
  async (id) => {
    const request = ++generation
    headings.value = []
    heading.value = ''
    loading.value = true
    try {
      const note = store.allNotes.find((item) => item.id === id)
      const list = await outline(note?.body ?? '')
      if (request === generation) headings.value = list
    } catch (error) {
      ui.error = errorMessage(error)
    } finally {
      if (request === generation) loading.value = false
    }
  },
  { immediate: true },
)

const noteItems = computed(() =>
  notes.value.map((note) => ({
    value: note.id,
    label: `${note.title || 'Untitled note'} · ${store.notebookName(note.notebookId)}`,
  })),
)
const noteLabel = computed(
  () =>
    noteItems.value.find((item) => item.value === target.value)?.label ?? '',
)
const headingItems = computed(() => [
  { value: '', label: 'Whole note' },
  ...headings.value.map((item) => ({ value: item.id, label: item.text })),
])
const headingLabel = computed(
  () =>
    headingItems.value.find((item) => item.value === heading.value)?.label ??
    'Whole note',
)

function insert() {
  const note = store.allNotes.find((item) => item.id === target.value)
  if (!note || store.noteId !== props.noteId) return
  const chosen = headings.value.find((item) => item.id === heading.value)
  modal.close()
  if (ui.view === 'preview') ui.view = 'edit'
  getEditorBridge()?.insert(noteLinkText(note, chosen))
}
</script>

<template>
  <ModalForm
    icon="search"
    title="Insert link to note"
    :form="false"
    @close="modal.close()"
  >
    <label>Note</label>
    <DnDropdown
      variant="field"
      label="Note"
      :value="target"
      :items="noteItems"
      :display-label="noteLabel"
      search-placeholder="Search notes…"
      @change="target = $event"
    />
    <label>Section (optional)</label>
    <DnDropdown
      variant="field"
      label="Section"
      :value="heading"
      :items="headingItems"
      :display-label="headingLabel"
      @change="heading = $event"
    />
    <div class="workspace-row">
      <div></div>
      <div class="workspace-actions">
        <button type="button" class="primary" @click="insert">
          Insert link
        </button>
      </div>
    </div>
  </ModalForm>
</template>
