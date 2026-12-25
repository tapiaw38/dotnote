<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import type { NotebookNameModalProps } from './NotebookNameModal.types'
import { computed, onMounted, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const props = defineProps<NotebookNameModalProps>()
const store = reactive(useLibrary())
const modal = useModalStore()
const input = ref<HTMLInputElement | null>(null)
const name = ref(
  props.renameId
    ? (store.notebooks.find((item) => item.id === props.renameId)?.name ?? '')
    : '',
)
const template = ref('')
const templates = computed(() => store.notebookTemplates)
const selectedTemplate = computed(() =>
  templates.value.find((item) => item.id === template.value),
)

async function save() {
  if (!props.renameId && template.value) {
    modal.close()
    await store.createNotebookFromTemplate(template.value)
    return
  }
  const value = name.value.trim()
  if (!value) {
    input.value?.setCustomValidity('Enter a notebook name.')
    input.value?.reportValidity()
    return
  }
  modal.close()
  if (props.renameId) await store.renameNotebook(props.renameId, value)
  else await store.createNotebook(value, props.parentId)
}

onMounted(async () => {
  if (!props.renameId && !props.parentId) await store.loadNotebookTemplates()
  input.value?.focus()
  input.value?.select()
})
</script>

<template>
  <ModalForm
    icon="notebook"
    :title="
      renameId
        ? 'Rename notebook'
        : parentId
          ? 'New nested notebook'
          : 'New notebook'
    "
    @close="modal.close()"
  >
    <template v-if="!renameId && !parentId && templates.length">
      <label for="notebookTemplate">Starter template</label>
      <select id="notebookTemplate" v-model="template">
        <option value="">Blank notebook</option>
        <option v-for="item in templates" :key="item.id" :value="item.id">
          {{ item.title }}
        </option>
      </select>
      <p v-if="selectedTemplate" class="dialog-hint">
        {{ selectedTemplate.description }}
      </p>
    </template>
    <template v-if="!template || renameId">
      <label for="bookDialogName">Notebook name</label>
      <input
        id="bookDialogName"
        ref="input"
        v-model="name"
        maxlength="120"
        data-autofocus
        @input="input?.setCustomValidity('')"
        @keydown.enter.prevent="save"
      />
    </template>
    <template #actions>
      <button type="button" class="primary" @click="save">Save</button>
    </template>
  </ModalForm>
</template>
