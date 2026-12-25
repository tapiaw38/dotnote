<script setup lang="ts">
import { useModalStore } from '../../stores/modalStore'

const modal = useModalStore()
</script>

<template>
  <section>
    <h3>Library</h3>
    <p class="dialog-hint">
      Import Markdown and back up or restore your local library.
    </p>
    <div class="dialog-actions">
      <button
        id="libraryFromSettings"
        type="button"
        @click="modal.open({ kind: 'library' })"
      >
        Open library tools
      </button>
    </div>
  </section>
</template>
