<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useSheetSwipe } from '../../composables/useSheetSwipe'
import { isSeparator } from '../../types/menu'
import type { ActionMenuEntry, ActionMenuItem } from '../../types/menu'
import DnMenuPanel from './DnMenuPanel.vue'
import MobileMenuBackdrop from '../mobile/MobileMenuBackdrop.vue'
import type { DnActionMenuEmits, DnActionMenuProps } from './DnActionMenu.types'

const props = withDefaults(defineProps<DnActionMenuProps>(), { align: 'start' })
const emit = defineEmits<DnActionMenuEmits>()

const host = computed<HTMLElement | string>(
  () => props.anchor?.closest('dialog') ?? 'body',
)
const root = ref<HTMLElement | null>(null)
const swipe = useSheetSwipe(root, () => emit('close'))
const path = ref<number[]>([-1])
const openDepth = ref(1)
const position = ref({ left: '0px', top: '0px' })

function itemsAt(depth: number) {
  let items = props.items
  for (let level = 0; level < depth; level++) {
    items =
      (items[path.value[level]] as ActionMenuEntry | undefined)?.items ?? []
  }
  return items
}

function selectable(items: ActionMenuItem[], index: number) {
  const item = items[index]
  return Boolean(item) && !isSeparator(item) && !item.disabled
}

function step(direction: 1 | -1) {
  const depth = openDepth.value - 1
  const items = itemsAt(depth)
  const count = items.length
  let index = path.value[depth]
  for (let tries = 0; tries < count; tries++) {
    index =
      index < 0
        ? direction === 1
          ? 0
          : count - 1
        : (index + direction + count) % count
    if (selectable(items, index)) {
      path.value = [...path.value.slice(0, depth), index]
      return
    }
  }
}

function edge(last: boolean) {
  const depth = openDepth.value - 1
  const items = itemsAt(depth)
  const indexes = items
    .map((_, index) => index)
    .filter((index) => selectable(items, index))
  const index = last ? indexes[indexes.length - 1] : indexes[0]
  if (index !== undefined) path.value = [...path.value.slice(0, depth), index]
}

function openSubmenu() {
  const depth = openDepth.value - 1
  const item = itemsAt(depth)[path.value[depth]]
  if (!item || isSeparator(item) || !item.items) return false
  const first = item.items.findIndex((_, index) =>
    selectable(item.items!, index),
  )
  path.value = [...path.value.slice(0, depth + 1), first]
  openDepth.value = depth + 2
  return true
}

function hover(depth: number, index: number) {
  if (!selectable(itemsAt(depth), index)) return
  const item = itemsAt(depth)[index] as ActionMenuEntry
  path.value = [...path.value.slice(0, depth), index]
  if (item.items) {
    openDepth.value = depth + 2
    path.value = [...path.value, -1]
  } else {
    openDepth.value = depth + 1
  }
}

function activate(depth: number, index: number) {
  const item = itemsAt(depth)[index]
  if (!item || isSeparator(item) || item.disabled) return
  if (item.items) {
    hover(depth, index)
    return
  }
  if (item.id) emit('pick', item.id)
  emit('close')
}

function onKeyDown(event: KeyboardEvent) {
  const handled = [
    'ArrowDown',
    'ArrowUp',
    'ArrowLeft',
    'ArrowRight',
    'Home',
    'End',
    'Enter',
    ' ',
    'Escape',
    'Tab',
  ]
  if (!handled.includes(event.key)) return
  event.preventDefault()
  event.stopPropagation()
  const depth = openDepth.value - 1
  switch (event.key) {
    case 'ArrowDown':
      step(1)
      break
    case 'ArrowUp':
      step(-1)
      break
    case 'Home':
      edge(false)
      break
    case 'End':
      edge(true)
      break
    case 'ArrowRight':
      openSubmenu()
      break
    case 'ArrowLeft':
      if (openDepth.value > 1) openDepth.value--
      break
    case 'Enter':
    case ' ':
      if (path.value[depth] >= 0) activate(depth, path.value[depth])
      break
    case 'Escape':
      if (openDepth.value > 1) openDepth.value--
      else emit('close')
      break
    default:
      emit('close')
  }
}

function onPointerDown(event: PointerEvent) {
  const target = event.target as Node
  if (target instanceof Element && target.closest('.mobile-menu-backdrop'))
    return
  if (root.value?.contains(target) || props.anchor?.contains(target)) return
  emit('close')
}

async function place() {
  await nextTick()
  const rect = props.anchor?.getBoundingClientRect()
  const width = root.value?.getBoundingClientRect().width ?? 0
  if (!rect) return
  const left = props.align === 'end' ? rect.right - width : rect.left
  position.value = {
    left: `${Math.round(Math.max(4, Math.min(left, innerWidth - width - 4)))}px`,
    top: `${Math.round(rect.bottom + 1)}px`,
  }
}

onMounted(() => {
  void place()
  document.addEventListener('keydown', onKeyDown, true)
  document.addEventListener('pointerdown', onPointerDown, true)
  window.addEventListener('resize', place)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKeyDown, true)
  document.removeEventListener('pointerdown', onPointerDown, true)
  window.removeEventListener('resize', place)
})
</script>

<template>
  <Teleport :to="host">
    <MobileMenuBackdrop @close="emit('close')" />
    <div ref="root" class="dn-action-root" :style="position">
      <div class="sheet-handle" aria-hidden="true" v-on="swipe"></div>
      <DnMenuPanel
        :items="items"
        :depth="0"
        :path="path"
        :open-depth="openDepth"
        @hover="hover"
        @activate="activate"
      />
    </div>
  </Teleport>
</template>
