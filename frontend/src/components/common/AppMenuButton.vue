<script setup lang="ts">
import type { AppMenuButtonProps } from './AppMenuButton.types'
import { ref } from 'vue'
import { useCommands } from '../../composables/useCommands'
import { appMenuItems } from '../../menus/appMenu'
import DnActionMenu from './DnActionMenu.vue'

defineProps<AppMenuButtonProps>()

const { run } = useCommands()
const button = ref<HTMLButtonElement | null>(null)
const open = ref(false)

function close() {
  open.value = false
  button.value?.focus({ preventScroll: true })
}
</script>

<template>
  <button
    :id="buttonId"
    ref="button"
    type="button"
    class="icon-button app-menu-trigger"
    aria-haspopup="menu"
    :aria-expanded="open"
    title="Application menu"
    aria-label="Application menu"
    @click="open = !open"
  >
    <span class="menu-glyph" aria-hidden="true"></span>
  </button>
  <DnActionMenu
    v-if="open"
    :anchor="button"
    :items="appMenuItems"
    @pick="run"
    @close="close"
  />
</template>
