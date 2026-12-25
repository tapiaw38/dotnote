<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useTemplates } from '../../composables/useTemplates'
import type { SaveTemplateModalProps } from './SaveTemplateModal.types'
import { onMounted, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const props = defineProps<SaveTemplateModalProps>()
const store = reactive({ ...useLibrary(), ...useTemplates() })
const modal = useModalStore()
const note = store.allNotes.find((item) => item.id === props.noteId)
const name = ref((note?.title ?? '').slice(0, 120))
const invalid = ref(false)

onMounted(() =>
  document.querySelector<HTMLInputElement>('#templateName')?.select(),
)

async function save() {
  const title = name.value.trim()
  if (!title) {
    invalid.value = true
    return
  }
  await store.saveTemplate(title, note?.body ?? '')
  modal.open({ kind: 'templatePicker' })
}
</script>

<template>
  <ModalForm
    icon="layout-template"
    title="Save as template"
    :form="false"
    @close="modal.close()"
  >
    <label for="templateName">Template name</label>
    <input
      id="templateName"
      v-model="name"
      maxlength="120"
      data-autofocus
      @input="invalid = false"
      @keydown.enter.prevent="save"
    />
    <p v-if="invalid" class="dialog-hint" role="alert">
      Enter a template name.
    </p>
    <div class="workspace-row">
      <div></div>
      <div class="workspace-actions">
        <button type="button" class="primary" @click="save">
          Save template
        </button>
      </div>
    </div>
  </ModalForm>
</template>
