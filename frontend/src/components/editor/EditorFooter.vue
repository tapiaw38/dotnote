<script setup lang="ts">
import { uiLocale } from '../../utils/noteDisplay'
import type { EditorFooterEmits, EditorFooterProps } from './EditorFooter.types'

defineProps<EditorFooterProps>()
const emit = defineEmits<EditorFooterEmits>()

const statusLabel = {
  saved: 'Saved locally',
  saving: 'Saving…',
  failed: 'Save failed',
}
</script>

<template>
  <div class="editor-foot">
    <div
      id="formatActions"
      class="format-actions"
      role="group"
      aria-label="Markdown formatting"
    >
      <button
        type="button"
        aria-label="Bold"
        title="Bold (Ctrl+B)"
        @click="emit('format', 'bold')"
      >
        <strong>B</strong>
      </button>
      <button
        type="button"
        aria-label="Italic"
        title="Italic (Ctrl+I)"
        @click="emit('format', 'italic')"
      >
        <em>I</em>
      </button>
      <button
        type="button"
        aria-label="Inline code"
        title="Inline code"
        @click="emit('format', 'code')"
      >
        &lt;/&gt;
      </button>
      <button
        id="toggleLines"
        type="button"
        aria-label="Line numbers"
        :aria-pressed="lineNumbers"
        title="Toggle line numbers"
        @click="emit('toggleLines')"
      >
        #
      </button>
    </div>
    <span id="wordCount"
      >{{ wordCount }} {{ wordCount === 1 ? 'word' : 'words' }}</span
    >
    <span id="updated"
      >Edited {{ new Date(updatedAt).toLocaleString(uiLocale) }}</span
    >
    <span id="saveStatus">{{ statusLabel[saveStatus] }}</span>
  </div>
</template>
