<script setup lang="ts">
import { reactive } from 'vue'
import { useNoteList } from '../../composables/useNoteList'
import { useModalStore } from '../../stores/modalStore'
import UiIcon from '../common/UiIcon.vue'
import type { MobileReadingBarEmits } from './MobileReadingBar.types'

const emit = defineEmits<MobileReadingBarEmits>()
const store = reactive(useNoteList())
const modal = useModalStore()
</script>

<template>
  <div class="m-bar m-reading" role="toolbar" aria-label="Note navigation">
    <button
      type="button"
      class="m-icon"
      aria-label="Previous note"
      :disabled="store.trailStepIndex(-1) < 0"
      @click="store.stepNote(-1)"
    >
      <UiIcon name="chrome-back" />
    </button>
    <button
      type="button"
      class="m-icon"
      aria-label="Next note"
      :disabled="store.trailStepIndex(1) < 0"
      @click="store.stepNote(1)"
    >
      <UiIcon name="chrome-forward" />
    </button>
    <button
      type="button"
      class="m-icon"
      aria-label="Find in note"
      @click="emit('find')"
    >
      <UiIcon name="search" />
    </button>
    <button
      type="button"
      class="m-icon"
      aria-label="Editor settings"
      @click="modal.open({ kind: 'preferences', tab: 'editor' })"
    >
      <UiIcon name="settings" />
    </button>
  </div>
</template>
