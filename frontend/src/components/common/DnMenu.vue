<script setup lang="ts">
import type { Row } from './DnMenu.types'
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import NotebookIcon from './NotebookIcon.vue'
import StatusMark from './StatusMark.vue'
import UiIcon from './UiIcon.vue'
import MobileMenuBackdrop from '../mobile/MobileMenuBackdrop.vue'
import { fuzzyMatch } from '../../utils/fuzzy'
import { useSheetSwipe } from '../../composables/useSheetSwipe'
import type { DnMenuEmits, DnMenuProps } from './DnMenu.types'

const props = withDefaults(defineProps<DnMenuProps>(), { variant: 'menu' })
const emit = defineEmits<DnMenuEmits>()

const host = computed<HTMLElement | string>(
  () => props.anchor?.closest('dialog') ?? 'body',
)
const panel = ref<HTMLElement | null>(null)
const swipe = useSheetSwipe(panel, () => emit('close'))
const query = ref('')
const active = ref(
  Math.max(
    0,
    props.items.findIndex((item) => item.selected),
  ),
)
const search = ref<HTMLInputElement | null>(null)
const position = ref({
  left: '0px',
  top: '0px',
  minWidth: '0px',
  width: '',
  maxHeight: '',
})

const searching = computed(() => query.value.trim().length > 0)
const visible = computed<Row[]>(() => {
  if (!searching.value)
    return props.items.map((item) => ({ item, matched: [] }))
  return props.items
    .flatMap((item) => {
      const hit = fuzzyMatch(item.path ?? item.label, query.value)
      return hit ? [{ item, matched: hit.matched, score: hit.score }] : []
    })
    .sort((a, b) => a.score - b.score)
})

function parts(row: Row) {
  const text = [
    ...(searching.value ? (row.item.path ?? row.item.label) : row.item.label),
  ]
  if (!searching.value || !row.matched.length)
    return [{ text: text.join(''), hit: false }]
  const hits = new Set(row.matched)
  const out: { text: string; hit: boolean }[] = []
  text.forEach((char, index) => {
    const hit = hits.has(index)
    const last = out[out.length - 1]
    if (last && last.hit === hit) last.text += char
    else out.push({ text: char, hit })
  })
  return out
}

function place() {
  const anchor = props.anchor
  const element = panel.value
  if (!anchor || !element) return
  const rect = anchor.getBoundingClientRect()
  const below = innerHeight - rect.bottom - 12
  const width = element.getBoundingClientRect().width
  const left = props.alignRight ? rect.right - width : rect.left
  const field = props.variant === 'field'
  position.value = {
    left: `${Math.round(Math.max(8, Math.min(left, innerWidth - width - 8)))}px`,
    top: `${Math.round(rect.bottom + (field ? -1 : 4))}px`,
    minWidth: `${Math.round(rect.width)}px`,
    width: field ? `${Math.round(rect.width)}px` : '',
    maxHeight: `${Math.max(80, Math.floor(below))}px`,
  }
}

function onPointerDown(event: PointerEvent) {
  const target = event.target as Node
  if (panel.value?.contains(target) || props.anchor?.contains(target)) return
  emit('close')
}

function onKeyDown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    emit('close')
  } else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    const step = event.key === 'ArrowDown' ? 1 : -1
    const count = visible.value.length
    if (count) active.value = (active.value + step + count) % count
  } else if (event.key === 'Enter' && visible.value[active.value]) {
    event.preventDefault()
    emit('pick', visible.value[active.value].item.value)
  }
}

onMounted(async () => {
  await nextTick()
  place()
  search.value?.focus({ preventScroll: true })
  document.addEventListener('pointerdown', onPointerDown)
  document.addEventListener('keydown', onKeyDown)
  window.addEventListener('resize', place)
})

onBeforeUnmount(() => {
  document.removeEventListener('pointerdown', onPointerDown)
  document.removeEventListener('keydown', onKeyDown)
  window.removeEventListener('resize', place)
})
</script>

<template>
  <Teleport :to="host">
    <MobileMenuBackdrop @close="emit('close')" />
    <div
      ref="panel"
      class="dn-select-panel"
      :class="`dn-select-${variant}-panel`"
      :style="{
        left: position.left,
        top: position.top,
        minWidth: position.minWidth,
        width: position.width || undefined,
        maxHeight: position.maxHeight,
      }"
    >
      <div class="sheet-handle" aria-hidden="true" v-on="swipe"></div>
      <div v-if="heading" class="dn-select-heading" v-on="swipe">
        {{ heading }}
      </div>
      <label v-if="searchPlaceholder" class="dn-select-search">
        <UiIcon name="search" />
        <input
          ref="search"
          v-model="query"
          type="text"
          autocomplete="off"
          :spellcheck="false"
          :placeholder="searchPlaceholder"
          @input="active = 0"
        />
      </label>
      <div class="dn-select-options" role="listbox" tabindex="-1">
        <div
          v-if="!visible.length"
          class="dn-select-option"
          aria-disabled="true"
        >
          {{ emptyLabel ?? 'No results' }}
        </div>
        <div
          v-for="(row, index) in visible"
          :key="row.item.value"
          class="dn-select-option"
          :class="{ active: index === active }"
          role="option"
          :aria-selected="Boolean(row.item.selected)"
          @pointermove="active = index"
          @click="emit('pick', row.item.value)"
        >
          <StatusMark v-if="row.item.status" :status="row.item.status" />
          <span
            v-if="row.item.check"
            class="dn-select-check"
            aria-hidden="true"
          ></span>
          <span
            class="dn-select-label"
            :style="
              !searching && row.item.level
                ? { paddingLeft: `${row.item.level * 24}px` }
                : undefined
            "
          >
            <NotebookIcon v-if="row.item.icon" :icon="row.item.icon" />
            <template v-for="(part, at) in parts(row)" :key="at">
              <mark v-if="part.hit" class="dn-select-match">{{
                part.text
              }}</mark>
              <template v-else>{{ part.text }}</template>
            </template>
          </span>
        </div>
      </div>
    </div>
  </Teleport>
</template>
