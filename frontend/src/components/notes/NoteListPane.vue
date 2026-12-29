<script setup lang="ts">
import { useNoteList } from '../../composables/useNoteList'
import { useLibrary } from '../../composables/useLibrary'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useAgent } from '../../composables/useAgent'
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  reactive,
} from 'vue'
import { noteOrders, noteStatuses } from '../../types/library'
import type { NoteOrder } from '../../types/library'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { sortSummary } from '../../utils/noteDisplay'
import AppMenuButton from '../common/AppMenuButton.vue'
import AgentActivityPanel from '../sidebar/AgentActivityPanel.vue'
import DnMenu from '../common/DnMenu.vue'
import PaneSplitter from '../common/PaneSplitter.vue'
import UiIcon from '../common/UiIcon.vue'
import { useCommands } from '../../composables/useCommands'
import ListFilterMenu from './ListFilterMenu.vue'
import CollectionItemCard from '../collections/CollectionItemCard.vue'
import NoteCard from './NoteCard.vue'
import type { NoteListPaneEmits, NoteListPaneProps } from './NoteListPane.types'

defineProps<NoteListPaneProps>()
const emit = defineEmits<NoteListPaneEmits>()

const { run } = useCommands()
const store = reactive({ ...useNoteList(), ...useLibrary() })
const editorSettings = reactive(useEditorSettings())
const ui = useUiStore()
const agent = reactive(useAgent())
const modal = useModalStore()

const searchTerms = () => store.terms

const searchInput = ref<HTMLInputElement | null>(null)
const sortButton = ref<HTMLButtonElement | null>(null)
const filterButton = ref<HTMLButtonElement | null>(null)
const noteList = ref<HTMLDivElement | null>(null)
const sortOpen = ref(false)
const draggedId = ref<string | null>(null)
const dropTarget = ref<{ id: string; position: 'before' | 'after' } | null>(
  null,
)
const filtersOpen = ref(false)

let vimMove = Promise.resolve()
function onVimNoteKey(event: KeyboardEvent) {
  const target = event.target as Element | null
  if (
    !editorSettings.settings.vimMode ||
    store.collection ||
    document.querySelector('dialog[open], [role="dialog"], [role="menu"]') ||
    event.ctrlKey ||
    event.altKey ||
    event.metaKey ||
    event.isComposing ||
    target?.closest(
      'input,textarea,select,[contenteditable=true],[role=menu],dialog',
    ) ||
    (target?.closest('button') && !target.closest('button.note-item')) ||
    target?.closest('.note-item-book') ||
    (event.key !== 'j' && event.key !== 'k')
  )
    return
  const direction = event.key === 'j' ? 1 : -1
  const cardHadFocus = !!target?.closest('button.note-item')
  event.preventDefault()
  vimMove = vimMove.then(async () => {
    const notes = store.scopedNotes
    const current = notes.findIndex((note) => note.id === store.noteId)
    const next = notes[current + direction]
    if (!next) return
    store.clearSelection()
    await store.selectNoteById(next.id)
    ui.rememberNote(next.id)
    await nextTick()
    if (cardHadFocus) {
      const card = [
        ...(noteList.value?.querySelectorAll<HTMLElement>('[data-note]') ?? []),
      ].find((item) => item.dataset.note === next.id)
      card?.focus({ preventScroll: true })
    }
  })
}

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
const sortItems = computed(() =>
  noteOrders.map(([value, label]) => ({
    value,
    label,
    selected: value === store.order,
    check: true,
  })),
)
const tagNames = computed(() => store.scopeTagCounts.map(([name]) => name))
const dateOf = (note: { createdAt?: number; updatedAt: number }) =>
  store.order.startsWith('created-')
    ? (note.createdAt ?? note.updatedAt)
    : note.updatedAt
const countLabel = computed(() => {
  const collection = Boolean(store.collection)
  const count = collection
    ? store.collectionItems.length
    : store.scopedNotes.length
  const unit = collection ? 'item' : 'note'
  return `${count} ${count === 1 ? unit : `${unit}s`}`
})
const emptyText = computed(() =>
  store.search || store.tag || store.status
    ? 'No matching notes.'
    : 'No notes here yet.',
)
const mixedNotebooks = computed(() => {
  if (store.collection) return false
  const mixedScope = Boolean(
    store.isAllNotes ||
    store.tag ||
    store.status ||
    store.search ||
    store.unreadOnly ||
    store.pinnedOnly,
  )
  if (!mixedScope) return false
  const books = new Set(store.scopedNotes.map((note) => note.notebookId))
  return books.size > 1
})
function setSelectHandler(id: string, event: MouseEvent) {
  store.handleNoteSelect(id, event)
}
function onListKeyDown(event: KeyboardEvent) {
  if (!event.ctrlKey || event.shiftKey || event.altKey || event.metaKey) return
  if (event.key.toLowerCase() !== 'a') return
  const target = event.target as Element | null
  if (target?.closest('input, textarea, [contenteditable="true"], .cm-editor'))
    return
  if (!target?.closest('.list-pane')) return
  event.preventDefault()
  store.selectAllVisible()
}
onMounted(() => window.addEventListener('keydown', onListKeyDown, true))
onBeforeUnmount(() =>
  window.removeEventListener('keydown', onListKeyDown, true),
)

watch(
  () => store.noteId,
  async (id) => {
    await nextTick()
    const card = noteList.value?.querySelector<HTMLElement>(
      `[data-note="${id}"]`,
    )
    card?.scrollIntoView({ block: 'nearest' })
  },
)

watch(
  () => ui.focusSearch,
  async () => {
    await nextTick()
    searchInput.value?.focus()
    searchInput.value?.select()
  },
)

function onNoteDragStart(event: DragEvent) {
  const card = (event.target as Element | null)?.closest<HTMLElement>(
    '[data-note]',
  )
  draggedId.value = card?.dataset.note ?? null
}
function onNoteDragOver(event: DragEvent) {
  if (!draggedId.value || !event.dataTransfer) return
  const card = (event.target as Element | null)?.closest<HTMLElement>(
    '[data-note]',
  )
  const target = card
    ? store.scopedNotes.find((note) => note.id === card.dataset.note)
    : store.scopedNotes[store.scopedNotes.length - 1]
  const dragged = store.scopedNotes.find((note) => note.id === draggedId.value)
  if (
    !target ||
    !dragged ||
    target === dragged ||
    Boolean(target.pinned) !== Boolean(dragged.pinned)
  ) {
    dropTarget.value = null
    return
  }
  event.preventDefault()
  event.dataTransfer.dropEffect = 'move'
  const box = card?.getBoundingClientRect()
  dropTarget.value = {
    id: target.id,
    position:
      box && event.clientY < box.top + box.height / 2 ? 'before' : 'after',
  }
}
function onNoteDragLeave(event: DragEvent) {
  if (!noteList.value?.contains(event.relatedTarget as Node | null))
    dropTarget.value = null
}
function onNoteDrop(event: DragEvent) {
  const id = draggedId.value
  const target = dropTarget.value
  onNoteDragEnd()
  if (!id || !target) return
  event.preventDefault()
  void store.moveNoteDrop(id, target.id, target.position)
}
function onNoteDragEnd() {
  draggedId.value = null
  dropTarget.value = null
}

function pickSort(value: string) {
  sortOpen.value = false
  store.setOrder(value as NoteOrder)
}
</script>

<template>
  <section class="list-pane">
    <PaneSplitter
      id="resizeSidebar"
      pane="sidebar"
      label="Sidebar width"
      :min="limits.sidebar.min"
      :max="maxima.sidebar"
      :now="widths.sidebar"
      @start="(pane, event) => emit('splitStart', pane, event)"
      @reset="emit('splitReset', $event)"
      @key="(pane, event) => emit('splitKey', pane, event)"
    />
    <PaneSplitter
      id="resizeList"
      pane="list"
      label="Note list width"
      :min="limits.list.min"
      :max="maxima.list"
      :now="widths.list"
      @start="(pane, event) => emit('splitStart', pane, event)"
      @reset="emit('splitReset', $event)"
      @key="(pane, event) => emit('splitKey', pane, event)"
    />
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
    <div class="search-box">
      <UiIcon id="searchGlyph" :name="filtering ? 'filter' : 'search'" />
      <input
        id="search"
        ref="searchInput"
        type="search"
        :value="store.search"
        :placeholder="searchLabel.placeholder"
        :aria-label="searchLabel.label"
        title='Examples: tag:ideas status:"On hold" notebook:Projects -draft'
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
        @click="sortOpen = !sortOpen"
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
        @click="filtersOpen = !filtersOpen"
      >
        <UiIcon name="filter" />
      </button>
    </div>
    <div
      id="noteList"
      ref="noteList"
      class="note-list"
      :tabindex="editorSettings.settings.vimMode ? 0 : undefined"
      @keydown="onVimNoteKey"
      @dragstart="onNoteDragStart"
      @dragover="onNoteDragOver"
      @dragleave="onNoteDragLeave"
      @drop="onNoteDrop"
      @dragend="onNoteDragEnd"
    >
      <template v-if="store.collection">
        <p v-if="!store.collectionItems.length" class="list-empty">
          {{
            store.search
              ? 'No matching items.'
              : store.collection === 'trash'
                ? 'Trash is empty.'
                : 'No templates.'
          }}
        </p>
        <template v-for="(item, index) in store.collectionItems" :key="item.id">
          <p
            v-if="
              item.group &&
              item.group !== store.collectionItems[index - 1]?.group
            "
            class="collection-group"
          >
            {{ item.group }}
          </p>
          <CollectionItemCard
            :item="item"
            :trash="store.collection === 'trash'"
            :selected="store.collectionId === item.id"
            @select="store.selectCollectionItem"
          />
        </template>
      </template>
      <template v-else>
        <p v-if="!store.scopedNotes.length" class="list-empty">
          {{ emptyText }}
        </p>
        <NoteCard
          v-for="note in store.scopedNotes"
          :key="note.id"
          :note="note"
          :terms="searchTerms"
          :notebook-name="store.notebookName(note.notebookId)"
          :notebook-path="store.notebookPath(note.notebookId)"
          :notebook-icon="store.notebookIcon(note.notebookId)"
          :show-path="mixedNotebooks"
          :selected="store.selection.length < 2 && store.noteId === note.id"
          :bulk-selected="store.selection.includes(note.id)"
          :date-value="dateOf(note)"
          :agent-mark="agent.highlights.get(note.id)"
          :dragging="draggedId === note.id"
          :drop-mark="
            dropTarget?.id === note.id ? dropTarget.position : undefined
          "
          @select="setSelectHandler"
          @open-notebook="(id) => id && store.showNotebook(id)"
          @context="modal.open({ kind: 'noteContext', noteId: $event })"
        />
      </template>
    </div>
    <div class="list-foot">
      <span id="visibleCount">{{ countLabel }}</span>
      <button
        v-if="store.bulkUndo"
        id="undoBulk"
        type="button"
        class="undo-bulk"
        @click="store.undoBulk()"
      >
        Undo {{ store.bulkUndo.label }}
      </button>
    </div>
    <AgentActivityPanel v-if="ui.sidebarHidden" />
    <DnMenu
      v-if="sortOpen"
      :anchor="sortButton"
      heading="Sort by"
      :items="sortItems"
      @pick="pickSort"
      @close="sortOpen = false"
    />
    <ListFilterMenu
      v-if="filtersOpen"
      :anchor="filterButton"
      :status="store.status"
      :tag="store.tag"
      :statuses="noteStatuses"
      :tags="tagNames"
      @change="(status, tag) => store.setFilters(status, tag)"
      @close="filtersOpen = false"
    />
  </section>
</template>
