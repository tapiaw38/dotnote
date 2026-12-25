<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import type { MoveTargetModalProps } from './MoveTargetModal.types'
import { computed, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import DnDropdown from '../common/DnDropdown.vue'
import ModalForm from './ModalForm.vue'
import { notebookMenuItems } from '../../utils/notebookItems'

const props = defineProps<MoveTargetModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()

const note =
  props.target === 'note'
    ? store.allNotes.find((item) => item.id === props.id)
    : undefined
const book =
  props.target === 'notebook'
    ? store.notebooks.find((item) => item.id === props.id)
    : undefined

const choices = computed(() => {
  if (props.target === 'note') return store.notebooks
  const excluded = store.subtreeIds(props.id)
  return store.notebooks.filter((item) => !excluded.has(item.id))
})
const current =
  props.target === 'note'
    ? (note?.notebookId ?? null)
    : (book?.parentId ?? null)
const destination = ref(
  current && choices.value.some((item) => item.id === current) ? current : '',
)
const items = computed(() =>
  notebookMenuItems(store.notebooks, {
    root: 'Top level / unfiled',
    exclude: new Set(
      store.notebooks
        .filter((book) => !choices.value.some((item) => item.id === book.id))
        .map((book) => book.id),
    ),
  }),
)
const label = computed(
  () =>
    items.value.find((item) => item.value === destination.value)?.label ?? '',
)

async function move() {
  const parent = destination.value || null
  modal.close()
  if (props.target === 'note') {
    await store.moveNote(props.id, parent)
    await store.navigateTo(parent, props.id)
  } else {
    await store.moveNotebook(props.id, parent)
  }
}
</script>

<template>
  <ModalForm
    :title="target === 'note' ? 'Move note' : 'Move notebook'"
    icon="notebook"
    @close="modal.close()"
  >
    <label>Destination</label>
    <DnDropdown
      variant="field"
      label="Destination"
      :value="destination"
      :items="items"
      :display-label="label"
      search-placeholder="Search notebooks..."
      empty-label="No notebooks found"
      @change="destination = $event"
    />
    <template #actions>
      <button type="button" class="primary" @click="move">Move</button>
    </template>
  </ModalForm>
</template>
