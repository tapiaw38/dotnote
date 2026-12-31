<script setup lang="ts">
import { onMounted } from 'vue'
import { useTerminal } from '../../composables/useTerminal'

const { enabled, busy, load, configure } = useTerminal()
onMounted(load)

async function toggle(event: Event) {
  const checkbox = event.target as HTMLInputElement
  await configure(checkbox.checked)
  checkbox.checked = enabled.value
}
</script>

<template>
  <section>
    <h3>Terminal commands</h3>
    <p class="dialog-hint">
      Off by default. Any terminal program, including an agent, can read and
      change all notes, not just shared notebooks. This setting is not a
      security boundary against programs that can access your profile.
    </p>
    <label class="preference-check">
      <input
        id="terminalEnabled"
        type="checkbox"
        :checked="enabled"
        :disabled="busy"
        @change="toggle"
      />
      <span>Enable terminal commands</span>
    </label>
  </section>
</template>
