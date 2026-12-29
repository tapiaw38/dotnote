<script setup lang="ts">
import type {
  NotebookIconPickerEmits,
  NotebookIconPickerProps,
} from './NotebookIconPicker.types'
import { useLibrary } from '../../composables/useLibrary'
import { ref } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import NotebookIcon from '../common/NotebookIcon.vue'
import { lucideName } from '../../utils/notebookIcons'

const props = defineProps<NotebookIconPickerProps>()
const emit = defineEmits<NotebookIconPickerEmits>()
const { setNotebookIcon } = useLibrary()
const ui = useUiStore()
const iconDraft = ref(
  lucideName(props.book.icon) === null ? (props.book.icon ?? '') : '',
)

async function setIcon() {
  const icon = iconDraft.value.trim()
  if (!icon) return
  await setNotebookIcon(props.book.id, icon)
  ui.notify('Notebook icon updated.')
}

async function removeIcon() {
  await setNotebookIcon(props.book.id, null)
  iconDraft.value = ''
  ui.notify('Notebook icon cleared.')
}
</script>

<template>
  <div class="workspace-row">
    <div>
      <strong>Icon <NotebookIcon :icon="book.icon" /></strong>
      <p class="dialog-hint">
        Choose an icon or use an emoji. Without one, the folder icon is shown.
      </p>
    </div>
    <div class="workspace-actions">
      <input
        id="notebookIcon"
        v-model="iconDraft"
        type="text"
        maxlength="8"
        aria-label="Notebook icon"
        placeholder="📚"
      />
      <button
        id="setNotebookIcon"
        type="button"
        :disabled="!iconDraft.trim()"
        @click="setIcon"
      >
        Set icon
      </button>
      <button id="chooseNotebookIcon" type="button" @click="emit('choose')">
        Choose icon…
      </button>
      <button
        v-if="book.icon"
        id="removeNotebookIcon"
        type="button"
        @click="removeIcon"
      >
        Remove icon
      </button>
    </div>
  </div>
</template>
