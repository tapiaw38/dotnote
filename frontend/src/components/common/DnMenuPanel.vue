<script setup lang="ts">
import { nextTick, onMounted, ref } from 'vue'
import { isSeparator } from '../../types/menu'
import type { DnMenuPanelEmits, DnMenuPanelProps } from './DnMenuPanel.types'

defineOptions({ name: 'DnMenuPanel' })
const props = defineProps<DnMenuPanelProps>()
const emit = defineEmits<DnMenuPanelEmits>()

const panel = ref<HTMLElement | null>(null)
const flip = ref(false)
const lift = ref(0)

async function fit() {
  if (props.depth === 0) return
  await nextTick()
  const rect = panel.value?.getBoundingClientRect()
  if (!rect) return
  flip.value = rect.right > innerWidth - 4
  lift.value = Math.max(0, rect.bottom - (innerHeight - 8))
}

onMounted(fit)
</script>

<template>
  <div
    ref="panel"
    class="dn-action-menu"
    :class="{ 'dn-action-submenu': depth > 0, flip }"
    :style="lift ? { top: `-${lift}px` } : undefined"
    role="menu"
    @pointermove.stop
    @click.stop
    @pointerdown.stop
  >
    <template v-for="(item, index) in items" :key="index">
      <div
        v-if="isSeparator(item)"
        class="dn-action-separator"
        role="separator"
      ></div>
      <div
        v-else
        class="dn-action-item"
        :class="{
          active: path[depth] === index,
          disabled: item.disabled,
        }"
        role="menuitem"
        :aria-haspopup="item.items ? 'menu' : undefined"
        :aria-expanded="
          item.items
            ? path[depth] === index && openDepth > depth + 1
            : undefined
        "
        :aria-disabled="item.disabled || undefined"
        @pointermove="emit('hover', depth, index)"
        @click="emit('activate', depth, index)"
      >
        <span class="dn-action-label">{{ item.label }}</span>
        <span v-if="item.shortcut" class="dn-action-shortcut">{{
          item.shortcut
        }}</span>
        <span
          v-else-if="item.items"
          class="dn-action-chevron"
          aria-hidden="true"
        ></span>
        <DnMenuPanel
          v-if="item.items && path[depth] === index && openDepth > depth + 1"
          :items="item.items"
          :depth="depth + 1"
          :path="path"
          :open-depth="openDepth"
          @hover="(d, i) => emit('hover', d, i)"
          @activate="(d, i) => emit('activate', d, i)"
        />
      </div>
    </template>
  </div>
</template>
