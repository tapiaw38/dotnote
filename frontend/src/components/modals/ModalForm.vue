<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import UiIcon from '../common/UiIcon.vue'
import { useSheetSwipe } from '../../composables/useSheetSwipe'
import type { ModalFormEmits, ModalFormProps } from './ModalForm.types'

const props = withDefaults(defineProps<ModalFormProps>(), {
  form: true,
  cancel: 'Cancel',
})
const emit = defineEmits<ModalFormEmits>()

const dialog = ref<HTMLDialogElement | null>(null)
const close = () => {
  if (!props.locked) emit('close')
}

const swipe = useSheetSwipe(dialog, close, () => Boolean(props.locked))
let backdropDown = false
function onBackdropDown(event: PointerEvent) {
  const rect = dialog.value?.getBoundingClientRect()
  backdropDown = Boolean(
    event.target === dialog.value &&
    rect &&
    (event.clientX < rect.left ||
      event.clientX > rect.right ||
      event.clientY < rect.top ||
      event.clientY > rect.bottom),
  )
}
function onBackdropClick(event: MouseEvent) {
  const rect = dialog.value?.getBoundingClientRect()
  if (
    backdropDown &&
    event.target === dialog.value &&
    rect &&
    document.documentElement.classList.contains('mobile-app') &&
    (event.clientX < rect.left ||
      event.clientX > rect.right ||
      event.clientY < rect.top ||
      event.clientY > rect.bottom)
  )
    close()
  backdropDown = false
}

onMounted(() => {
  dialog.value?.showModal()
  dialog.value?.querySelector<HTMLElement>('[data-autofocus]')?.focus()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="workspaceDialog"
      ref="dialog"
      aria-labelledby="workspaceTitle"
      @cancel.prevent="close"
      @pointerdown="onBackdropDown"
      @click="onBackdropClick"
    >
      <div class="sheet-handle" aria-hidden="true" v-on="swipe"></div>
      <div class="workspace-head" v-on="swipe">
        <UiIcon v-if="icon" id="workspaceIcon" :name="icon" />
        <h2 id="workspaceTitle">{{ title }}</h2>
        <button
          id="closeWorkspace"
          type="button"
          class="icon-button"
          aria-label="Close"
          :disabled="locked"
          @click="close"
        >
          ×
        </button>
      </div>
      <div id="workspaceContent">
        <div v-if="props.form" class="modal-form" :class="{ 'is-wide': wide }">
          <div class="modal-body"><slot></slot></div>
          <div class="modal-footer">
            <button
              v-if="cancel"
              type="button"
              :disabled="locked"
              @click="close"
            >
              {{ cancel }}
            </button>
            <div class="modal-footer-actions"><slot name="actions"></slot></div>
          </div>
        </div>
        <div v-else class="modal-plain"><slot></slot></div>
      </div>
    </dialog>
  </Teleport>
</template>
