<script setup lang="ts">
import { useNoteList } from '../../composables/useNoteList'
import { useLibrary } from '../../composables/useLibrary'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useNoteListKeys } from '../../composables/useNoteListKeys'
import { useNoteDrag } from '../../composables/useNoteDrag'
import { computed, nextTick, ref, watch, reactive } from 'vue'
import { noteOrders, noteStatuses } from '../../types/library'
import type { NoteOrder } from '../../types/library'
import { useUiStore } from '../../stores/uiStore'
import AgentActivityPanel from '../sidebar/AgentActivityPanel.vue'
import DnMenu from '../common/DnMenu.vue'
import PaneSplitter from '../common/PaneSplitter.vue'
import CloudSyncIndicator from '../common/CloudSyncIndicator.vue'
import ListFilterMenu from './ListFilterMenu.vue'
import NoteListHeader from './NoteListHeader.vue'
import NoteListItems from './NoteListItems.vue'
import type { NoteListPaneEmits, NoteListPaneProps } from './NoteListPane.types'

defineProps<NoteListPaneProps>()
const emit = defineEmits<NoteListPaneEmits>()

const store = reactive({ ...useNoteList(), ...useLibrary() })
const editorSettings = reactive(useEditorSettings())
const ui = useUiStore()

const header = ref<InstanceType<typeof NoteListHeader> | null>(null)
const noteList = ref<HTMLDivElement | null>(null)
const sortOpen = ref(false)
const filtersOpen = ref(false)
const { onVimNoteKey } = useNoteListKeys(noteList)
const {
  draggedId,
  dropTarget,
  onNoteDragStart,
  onNoteDragOver,
  onNoteDragLeave,
  onNoteDrop,
  onNoteDragEnd,
} = useNoteDrag(noteList)

const sortItems = computed(() =>
  noteOrders.map(([value, label]) => ({
    value,
    label,
    selected: value === store.order,
    check: true,
  })),
)
const tagNames = computed(() => store.scopeTagCounts.map(([name]) => name))
const countLabel = computed(() => {
  const collection = Boolean(store.collection)
  const count = collection
    ? store.collectionItems.length
    : store.scopedNotes.length
  const unit = collection ? 'item' : 'note'
  return `${count} ${count === 1 ? unit : `${unit}s`}`
})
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
    <NoteListHeader
      ref="header"
      @sort="sortOpen = !sortOpen"
      @filter="filtersOpen = !filtersOpen"
    />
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
      <NoteListItems :dragged-id="draggedId" :drop-target="dropTarget" />
    </div>
    <div class="list-foot">
      <span id="visibleCount">{{ countLabel }}</span>
      <CloudSyncIndicator />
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
      :anchor="header?.sortButton ?? null"
      heading="Sort by"
      :items="sortItems"
      @pick="pickSort"
      @close="sortOpen = false"
    />
    <ListFilterMenu
      v-if="filtersOpen"
      :anchor="header?.filterButton ?? null"
      :status="store.status"
      :tag="store.tag"
      :statuses="noteStatuses"
      :tags="tagNames"
      @change="(status, tag) => store.setFilters(status, tag)"
      @close="filtersOpen = false"
    />
  </section>
</template>
