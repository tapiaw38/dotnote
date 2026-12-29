<script setup lang="ts">
import type {
  PrefAgentNotebooksEmits,
  PrefAgentNotebooksProps,
} from './PrefAgentNotebooks.types'

defineProps<PrefAgentNotebooksProps>()
const emit = defineEmits<PrefAgentNotebooksEmits>()
</script>

<template>
  <fieldset class="agent-scope">
    <legend>Allowed notebooks</legend>
    <div id="agentBooks">
      <label v-for="book in notebooks" :key="book.id" class="preference-check">
        <input
          type="checkbox"
          :value="book.id"
          :checked="books.includes(book.id)"
          @change="
            emit('toggle', book.id, ($event.target as HTMLInputElement).checked)
          "
        />
        {{ book.name }}
      </label>
      <p v-if="!notebooks.length" class="dialog-hint">
        Create a notebook before enabling agent access.
      </p>
    </div>
  </fieldset>
</template>
