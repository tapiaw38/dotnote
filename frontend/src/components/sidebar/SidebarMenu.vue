<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import UiIcon from '../common/UiIcon.vue'
import type { SidebarMenuEmits, SidebarMenuProps } from './SidebarMenu.types'

defineProps<SidebarMenuProps>()
const emit = defineEmits<SidebarMenuEmits>()

const open = ref(false)
const root = ref<HTMLElement | null>(null)

function close(event: PointerEvent) {
  if (!root.value?.contains(event.target as Node)) open.value = false
}

function choose(action: 'library' | 'guide' | 'activity') {
  open.value = false
  if (action === 'library') emit('library')
  else if (action === 'activity') emit('activity')
  else emit('guide')
}

function pinned() {
  open.value = false
  emit('pinned')
}

onMounted(() => document.addEventListener('pointerdown', close))
onBeforeUnmount(() => document.removeEventListener('pointerdown', close))
</script>

<template>
  <div ref="root" class="sidebar-bottom">
    <span class="sidebar-local-label">Local workspace</span>
    <button
      id="openSidebarMenu"
      type="button"
      class="icon-button"
      title="Workspace actions"
      aria-label="Workspace actions"
      :aria-expanded="open"
      @click="open = !open"
    >
      <UiIcon name="chrome-overflow" />
    </button>
    <div
      v-if="open"
      id="sidebarMenu"
      class="sidebar-menu-open"
      role="group"
      aria-label="Workspace actions"
    >
      <button
        id="pinnedNotes"
        type="button"
        :class="{ active: pinnedActive }"
        :aria-pressed="pinnedActive"
        @click="pinned"
      >
        <UiIcon name="pin" /> Pinned Notes
        <span class="count">{{ pinnedCount }}</span>
      </button>
      <button id="openLibrary" type="button" @click="choose('library')">
        <UiIcon name="folder" /> Library &amp; backups
      </button>
      <button id="openActivity" type="button" @click="choose('activity')">
        <UiIcon name="activity" /> Activity
      </button>
      <button id="guideFromSidebar" type="button" @click="choose('guide')">
        <UiIcon name="guide-rocket" /> Get started
      </button>
    </div>
  </div>
</template>
