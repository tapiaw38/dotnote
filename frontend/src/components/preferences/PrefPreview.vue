<script setup lang="ts">
import { usePreferences } from '../../composables/usePreferences'

import DnDropdown from '../common/DnDropdown.vue'

const { editor, commit } = usePreferences()
const pageSizes = [
  { value: 'A4', label: 'A4' },
  { value: 'Letter', label: 'US Letter' },
]
function setPageSize(value: string) {
  void commit({ pdfPageSize: value as 'A4' | 'Letter' })
}

function change(event: Event) {
  const value = (event.target as HTMLInputElement).valueAsNumber
  void commit({
    previewFontSize: Number.isFinite(value)
      ? Math.max(11, Math.min(24, value))
      : 15,
  })
}
</script>

<template>
  <section>
    <div class="preference-row">
      <div>
        <label for="previewFontSize">Font Size</label>
        <p id="previewSizeHint">Height in pixels of preview text.</p>
      </div>
      <input
        id="previewFontSize"
        type="number"
        min="11"
        max="24"
        :value="editor.settings.previewFontSize"
        @change="change"
      />
    </div>
    <div class="preference-row">
      <div>
        <label>PDF Page Size</label>
        <p>Page size for exported PDF files.</p>
      </div>
      <DnDropdown
        id="pdfPageSize"
        variant="field"
        label="PDF page size"
        :value="editor.settings.pdfPageSize"
        :items="pageSizes"
        :display-label="
          pageSizes.find((item) => item.value === editor.settings.pdfPageSize)
            ?.label ?? ''
        "
        @change="setPageSize"
      />
    </div>
  </section>
</template>
