<script setup lang="ts">
import { useTheme } from '../../composables/useTheme'
import { useCommands } from '../../composables/useCommands'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import DnDropdown from '../common/DnDropdown.vue'

const ui = useUiStore()
const { setTheme } = useTheme()
const modal = useModalStore()
const { run } = useCommands()

const items = [
  { value: 'system', label: 'Follow system' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

function change(value: string) {
  setTheme(value as 'system' | 'light' | 'dark')
  ui.prefsMessage = 'Saved.'
}

function guide() {
  modal.close()
  void run('gettingStarted')
}
</script>

<template>
  <section>
    <h3>Themes</h3>
    <div class="preference-row">
      <div>
        <label id="themeLabel">Theme</label>
        <p id="themeHint">Applies to the app, editor, and preview.</p>
      </div>
      <DnDropdown
        variant="field"
        label="Theme"
        :value="ui.theme"
        :items="items"
        :display-label="
          items.find((item) => item.value === ui.theme)?.label ?? ''
        "
        @change="change"
      />
    </div>
    <div class="dialog-actions">
      <button type="button" @click="guide">Get started</button>
    </div>
  </section>
</template>
