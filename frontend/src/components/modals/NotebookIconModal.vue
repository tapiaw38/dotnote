<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import { useNotebookIcons } from '../../composables/useNotebookIcons'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { iconBody, lucideValue, searchIcons } from '../../utils/notebookIcons'
import ModalForm from './ModalForm.vue'
import type { NotebookIconModalProps } from './NotebookIconModal.types'

const pageSize = 200
const moves: Record<string, (columns: number) => number> = {
  ArrowLeft: () => -1,
  ArrowRight: () => 1,
  ArrowUp: (columns) => -columns,
  ArrowDown: (columns) => columns,
}

const props = defineProps<NotebookIconModalProps>()
const { setNotebookIcon } = useLibrary()
const { catalog, load } = useNotebookIcons()
const modal = useModalStore()
const ui = useUiStore()

const search = ref<HTMLInputElement | null>(null)
const grid = ref<HTMLElement | null>(null)
const query = ref('')
const limit = ref(pageSize)
const active = ref(0)

const matches = computed(() =>
  catalog.value ? searchIcons(catalog.value, query.value) : [],
)
const shown = computed(() => matches.value.slice(0, limit.value))
const countLabel = computed(() => {
  if (!catalog.value) return 'Loading icons…'
  if (!matches.value.length) return 'No icons found.'
  const unit = matches.value.length === 1 ? 'icon' : 'icons'
  return `Showing ${shown.value.length} of ${matches.value.length} ${unit}`
})

watch(query, () => {
  limit.value = pageSize
  active.value = 0
  if (grid.value) grid.value.scrollTop = 0
})

function showMore() {
  if (limit.value < matches.value.length) limit.value += pageSize
}

function onScroll() {
  const element = grid.value
  if (!element) return
  if (element.scrollTop + element.clientHeight >= element.scrollHeight - 80)
    showMore()
}

async function focusOption(index: number) {
  if (index >= shown.value.length - 1) showMore()
  await nextTick()
  active.value = Math.max(0, Math.min(index, shown.value.length - 1))
  await nextTick()
  grid.value?.querySelector<HTMLElement>('[tabindex="0"]')?.focus()
}

function onSearchKey(event: KeyboardEvent) {
  if (event.isComposing || !shown.value.length) return
  if (event.key === 'ArrowDown') {
    event.preventDefault()
    void focusOption(active.value)
  } else if (event.key === 'Enter') {
    event.preventDefault()
    void pick(shown.value[active.value])
  }
}

function onGridKey(event: KeyboardEvent) {
  const move = moves[event.key]
  if (!move || !grid.value) return
  event.preventDefault()
  const columns = getComputedStyle(grid.value).gridTemplateColumns.split(
    ' ',
  ).length
  const next = active.value + move(columns)
  if (next < 0) search.value?.focus()
  else void focusOption(next)
}

async function pick(name: string) {
  modal.close()
  await setNotebookIcon(props.notebookId, lucideValue(name))
  ui.notify('Notebook icon updated.')
}

onMounted(load)
</script>

<template>
  <ModalForm icon="search" title="Choose an icon" wide @close="modal.close()">
    <input
      id="iconSearch"
      ref="search"
      v-model="query"
      type="text"
      autocomplete="off"
      :spellcheck="false"
      placeholder="Search icons…"
      aria-label="Search icons"
      data-autofocus
      @keydown="onSearchKey"
    />
    <div
      ref="grid"
      class="icon-grid"
      role="listbox"
      aria-label="Icons"
      @scroll="onScroll"
      @keydown="onGridKey"
    >
      <button
        v-for="(name, index) in shown"
        :key="name"
        type="button"
        role="option"
        :tabindex="index === active ? 0 : -1"
        :aria-selected="index === active"
        :aria-label="name"
        :title="name"
        @focus="active = index"
        @click="pick(name)"
      >
        <svg
          class="lucide-icon"
          viewBox="0 0 24 24"
          aria-hidden="true"
          v-html="iconBody(catalog, name)"
        ></svg>
      </button>
    </div>
    <p class="dialog-hint" role="status">{{ countLabel }}</p>
  </ModalForm>
</template>
