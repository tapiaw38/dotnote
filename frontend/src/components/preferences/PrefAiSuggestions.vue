<script setup lang="ts">
import { useAi } from '../../composables/useAi'
import { reactive } from 'vue'

const ai = reactive(useAi())
</script>

<template>
  <label class="preference-check">
    <input
      id="aiSuggestions"
      type="checkbox"
      :checked="ai.ai.suggestions"
      :disabled="ai.busy || !ai.ai.active"
      @change="ai.setSuggestions(($event.target as HTMLInputElement).checked)"
    />
    Next edit suggestions
  </label>
  <p class="dialog-hint">
    Off by default. When enabled, pausing while typing sends the cursor line and
    up to 4 KiB of context from the active note (title, heading and nearby text)
    to the active AI provider. Other notes are not included unless you turn on
    the option below. Press Tab to accept or Escape to dismiss. Provider usage
    charges may apply.
  </p>
  <label class="preference-check">
    <input
      id="aiLinkedContext"
      type="checkbox"
      :checked="ai.ai.linkedContext"
      :disabled="ai.busy || !ai.suggestionsOn"
      @change="ai.setLinkedContext(($event.target as HTMLInputElement).checked)"
    />
    Use linked notes as context
  </label>
  <p class="dialog-hint">
    Off by default. When enabled, suggestions also send excerpts of other notes
    to the active AI provider: the titles and first lines of up to 3 notes
    linked from or to the open one, at most 1 KiB of the 4 KiB. It turns off
    when you change the provider.
  </p>
</template>
