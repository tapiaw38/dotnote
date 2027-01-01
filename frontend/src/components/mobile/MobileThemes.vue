<script setup lang="ts">
import { useTheme } from '../../composables/useTheme'
import { useUiStore } from '../../stores/uiStore'
import type { Theme } from '../../types/layout'

const ui = useUiStore()
const { setTheme } = useTheme()
const themes: { id: Theme; name: string }[] = [
  { id: 'system', name: 'Follow system' },
  { id: 'light', name: 'Light' },
  { id: 'dark', name: 'Dark' },
]
</script>

<template>
  <section class="mobile-theme-options" aria-label="Themes">
    <button
      v-for="theme in themes"
      :key="theme.id"
      type="button"
      class="mobile-theme-card"
      :class="[`mobile-theme-${theme.id}`, { selected: ui.theme === theme.id }]"
      :aria-pressed="ui.theme === theme.id"
      @click="setTheme(theme.id)"
    >
      <span class="mobile-theme-preview"
        ><strong># Heading</strong
        ><span>Some <b>**bold**</b> and <i>*italic*</i></span
        ><span>`code`, [a link](url)</span><span>› a blockquote</span></span
      >
      <span class="mobile-theme-name">{{ theme.name }}</span>
    </button>
  </section>
</template>
