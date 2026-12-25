<script setup lang="ts">
import { useTemplates } from '../../composables/useTemplates'
import type { EditTemplateModalProps } from './EditTemplateModal.types'
import { ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const props = defineProps<EditTemplateModalProps>()
const store = reactive(useTemplates())
const modal = useModalStore()
const template = store.allTemplates.find((item) => item.id === props.templateId)
const name = ref(template?.title ?? '')
const body = ref(template?.body ?? '')
const invalid = ref(false)

async function save() {
  const title = name.value.trim()
  if (!title) {
    invalid.value = true
    return
  }
  await store.saveTemplate(title, body.value, props.templateId)
  modal.close()
}
</script>

<template>
  <ModalForm
    :title="templateId ? 'Edit template' : 'New custom template'"
    icon="square-pen"
    @close="modal.close()"
  >
    <label for="editTemplateName">Name</label>
    <input
      id="editTemplateName"
      v-model="name"
      maxlength="120"
      data-autofocus
      @input="invalid = false"
    />
    <p v-if="invalid" class="dialog-hint" role="alert">Enter a name.</p>
    <label for="editTemplateBody">Markdown</label>
    <textarea id="editTemplateBody" v-model="body" rows="8"></textarea>
    <template #actions>
      <button type="button" class="primary" @click="save">Save template</button>
    </template>
  </ModalForm>
</template>
