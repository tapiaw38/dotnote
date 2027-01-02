<script setup lang="ts">
import type {
  NoteListHeaderEmits,
  NoteListHeaderExpose,
} from './NoteListHeader.types'
import { useNoteList } from '../../composables/useNoteList'
import { computed, nextTick, ref, watch, reactive } from 'vue'
import { noteOrders } from '../../types/library'
import { useUiStore } from '../../stores/uiStore'
import { sortSummary } from '../../utils/noteDisplay'
import AppMenuButton from '../common/AppMenuButton.vue'
import UiIcon from '../common/UiIcon.vue'
import { useCommands } from '../../composables/useCommands'

const emit = defineEmits<NoteListHeaderEmits>()
const { run } = useCommands()
const store = reactive(useNoteList())
const ui = useUiStore()
const searchInput = ref<HTMLInputElement | null>(null)
const sortButton = ref<HTMLButtonElement | null>(null)
const filterButton = ref<HTMLButtonElement | null>(null)

const scoped = computed(
  () =>
    store.pinnedOnly || Boolean(store.notebookId || store.tag || store.status),
)
const filtering = computed(() =>
  store.collection === 'trash'
    ? false
    : store.collection === 'templates'
      ? true
      : scoped.value,
)
const searchLabel = computed(() => {
  if (store.collection === 'trash')
    return { placeholder: 'Search trash', label: 'Search trash' }
  if (store.collection === 'templates')
    return { placeholder: 'Filter', label: 'Filter templates' }
  return scoped.value
    ? { placeholder: 'Filter', label: 'Filter notes' }
    : { placeholder: 'Search', label: 'Search notes' }
})
const orderLabel = computed(
  () => noteOrders.find(([id]) => id === store.order)?.[1] ?? '',
)
watch(
  () => ui.focusSearch,
  async () => {
    await nextTick()
    searchInput.value?.focus()
    searchInput.value?.select()
  },
)

defineExpose<NoteListHeaderExpose>({ sortButton, filterButton })
</script>

<template>
  <div class="list-top title-drag">
    <AppMenuButton
      v-if="ui.sidebarHidden && !ui.focus"
      button-id="openAppMenuFromList"
    />
    <button
      id="toggleSidebar"
      class="icon-button"
      title="Toggle sidebar (Ctrl+/)"
      aria-label="Toggle sidebar"
      :aria-pressed="ui.sidebarHidden"
      @click="ui.toggleSidebar()"
    >
      <UiIcon name="chrome-panel-left" />
    </button>
    <h1 id="scopeTitle">{{ store.scopeTitle }}</h1>
    <button
      v-if="store.collection !== 'trash'"
      id="newNote"
      class="icon-button"
      :title="
        store.collection === 'templates'
          ? 'New custom template'
          : 'New note (Ctrl+N)'
      "
      :aria-label="
        store.collection === 'templates' ? 'New custom template' : 'New note'
      "
      @click="run('newNote')"
    >
      <UiIcon name="chrome-compose" />
    </button>
  </div>
  <p v-if="store.collection === 'trash'" class="dialog-hint">
    Notes in the trash are deleted after 30 days.
  </p>
  <div class="search-box">
    <UiIcon id="searchGlyph" :name="filtering ? 'filter' : 'search'" />
    <input
      id="search"
      ref="searchInput"
      type="search"
      :value="store.search"
      :placeholder="searchLabel.placeholder"
      :aria-label="searchLabel.label"
      :title="searchLabel.label"
      @input="store.setSearch(($event.target as HTMLInputElement).value)"
    />
  </div>
  <div v-if="!store.collection" class="list-filters">
    <button
      id="sortNote"
      ref="sortButton"
      type="button"
      class="sort-pill"
      aria-haspopup="listbox"
      :title="orderLabel"
      :aria-label="`Sort notes: ${orderLabel}`"
      @click="emit('sort')"
    >
      <span id="sortSummary">{{ sortSummary(store.order) }}</span>
    </button>
    <button
      id="openListFilters"
      ref="filterButton"
      type="button"
      class="icon-button"
      :class="{ 'has-filters': Boolean(store.status || store.tag) }"
      aria-label="Filter notes"
      title="Filter notes"
      @click="emit('filter')"
    >
      <UiIcon name="filter" />
    </button>
  </div>
</template>
