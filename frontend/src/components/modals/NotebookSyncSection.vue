<script setup lang="ts">
import type {
  NotebookSyncSectionEmits,
  NotebookSyncSectionProps,
} from './NotebookSyncSection.types'

defineProps<NotebookSyncSectionProps>()
const emit = defineEmits<NotebookSyncSectionEmits>()
</script>

<template>
  <div class="workspace-row">
    <div>
      <strong>Folder sync</strong>
      <p class="dialog-hint">
        Keep Markdown files and this notebook synchronized. Conflicts and
        deletions are preserved.
      </p>
    </div>
    <div class="workspace-actions">
      <button
        type="button"
        :class="{ 'sync-on': Boolean(binding) }"
        @click="emit('choose')"
      >
        {{ binding ? 'Change sync folder…' : 'Enable sync…' }}
      </button>
      <button
        type="button"
        :class="{ 'sync-off': syncKnown && !binding }"
        @click="emit('disable')"
      >
        Disable sync
      </button>
    </div>
  </div>
</template>
