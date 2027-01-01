<script setup lang="ts">
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  reactive,
  ref,
} from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useModalStore } from '../../stores/modalStore'
import UiIcon from '../common/UiIcon.vue'
import type { MobileNotebookNameProps } from './MobileNotebookName.types'

const props = defineProps<MobileNotebookNameProps>()
const library = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const dialog = ref<HTMLDialogElement | null>(null)
const input = ref<HTMLInputElement | null>(null)
const name = ref(
  props.renameId
    ? (library.notebooks.find((book) => book.id === props.renameId)?.name ?? '')
    : '',
)
const parent = computed(() => {
  const id = props.renameId ? null : (props.parentId ?? library.workspaceId)
  return library.notebooks.find((book) => book.id === id)?.name
})
const busy = ref(false)
async function save() {
  const value = name.value.trim()
  if (!value || busy.value) return
  busy.value = true
  try {
    if (props.renameId) await library.renameNotebook(props.renameId, value)
    else await library.createNotebook(value, props.parentId ?? null)
    modal.close()
  } finally {
    busy.value = false
  }
}
onMounted(async () => {
  dialog.value?.showModal()
  await nextTick()
  input.value?.focus()
  input.value?.select()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="workspaceDialog"
      ref="dialog"
      class="mobile-notebook-name"
      aria-labelledby="mobileNotebookTitle"
      @cancel.prevent="modal.close()"
    >
      <header class="mobile-notebook-header">
        <button type="button" aria-label="Close" @click="modal.close()">
          <UiIcon name="x" />
        </button>
        <h2 id="mobileNotebookTitle">
          {{ renameId ? 'Rename notebook' : 'New notebook' }}
        </h2>
        <button type="button" :disabled="!name.trim() || busy" @click="save">
          Save
        </button>
      </header>
      <form class="mobile-notebook-form" @submit.prevent="save">
        <p v-if="parent">Under “{{ parent }}”</p>
        <input
          id="bookDialogName"
          ref="input"
          v-model="name"
          maxlength="120"
          aria-label="Notebook name"
          placeholder="Notebook name"
          enterkeyhint="done"
        />
      </form>
    </dialog>
  </Teleport>
</template>
