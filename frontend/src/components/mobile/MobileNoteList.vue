<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { useCloudSync } from '../../composables/useCloudSync'
import { useCommands } from '../../composables/useCommands'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { usePullToSync } from '../../composables/usePullToSync'
import { useUiStore } from '../../stores/uiStore'
import { noteOrders, type NoteOrder } from '../../types/library'
import { sortSummary } from '../../utils/noteDisplay'
import DnMenu from '../common/DnMenu.vue'
import NotebookIcon from '../common/NotebookIcon.vue'
import UiIcon from '../common/UiIcon.vue'
import NoteListItems from '../notes/NoteListItems.vue'
import type { MobileNoteListEmits } from './MobileNoteList.types'

const emit = defineEmits<MobileNoteListEmits>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const ui = useUiStore()
const account = reactive(useAccount())
const sync = reactive(useCloudSync())
const { run } = useCommands()
const scroller = ref<HTMLElement | null>(null)
const sortButton = ref<HTMLButtonElement | null>(null)
const sortOpen = ref(false)

const pull = reactive(
  usePullToSync(
    scroller,
    () => sync.status.phase !== 'off',
    async () => {
      emit('sync')
      await new Promise((resolve) => setTimeout(resolve, 600))
    },
  ),
)

const placeholder = computed(() => {
  if (store.collection === 'trash') return 'Search trash'
  if (store.collection === 'templates') return 'Filter templates'
  return store.isAllNotes ? 'Search notes' : 'Filter notes'
})
const scopeBook = computed(() =>
  store.collection || store.search
    ? undefined
    : store.notebooks.find(
        (book) => book.id === (store.notebookId ?? store.workspaceId),
      ),
)
const sortItems = computed(() =>
  noteOrders.map(([value, label]) => ({
    value,
    label,
    selected: value === store.order,
    check: true,
  })),
)

watch(
  () => [
    store.notebookId,
    store.tag,
    store.status,
    store.collection,
    store.pinnedOnly,
  ],
  () => scroller.value?.scrollTo({ top: 0 }),
)

function onOpen(event: MouseEvent) {
  const target = event.target as Element
  if (target.closest('.note-item') && !target.closest('.note-item-book'))
    emit('open')
}

async function retry() {
  ui.error = ''
  await store.load()
  if (store.loadError) return
  await account.load().catch(() => undefined)
  await sync.refresh().catch(() => undefined)
}

function pickSort(value: string) {
  sortOpen.value = false
  void store.setOrder(value as NoteOrder)
}
</script>

<template>
  <section
    class="m-list"
    :class="{ 'in-notebook': store.notebookId }"
    aria-label="Notes"
  >
    <div class="m-search">
      <button
        type="button"
        class="m-icon"
        aria-label="Open library"
        @click="emit('menu')"
      >
        <UiIcon name="menu" />
      </button>
      <input
        type="search"
        enterkeyhint="search"
        :value="store.search"
        :placeholder="placeholder"
        :aria-label="placeholder"
        @input="store.setSearch(($event.target as HTMLInputElement).value)"
        @keydown.enter="($event.target as HTMLInputElement).blur()"
      />
      <button
        v-if="store.search"
        type="button"
        class="m-icon"
        aria-label="Clear search"
        @click="store.setSearch('')"
      >
        <UiIcon name="x" />
      </button>
    </div>
    <div
      class="m-pull"
      :class="{ ready: pull.ready, spinning: pull.running }"
      :style="{ height: `${pull.offset}px` }"
      aria-hidden="true"
    >
      <UiIcon name="refresh-cw" />
    </div>
    <div
      ref="scroller"
      class="m-scroll note-list"
      @click="onOpen"
      @touchstart.passive="pull.onTouchStart"
      @touchmove="pull.onTouchMove"
      @touchend="pull.onTouchEnd"
      @touchcancel="pull.onTouchEnd"
    >
      <header class="m-scope">
        <NotebookIcon v-if="scopeBook" :icon="scopeBook.icon" />
        <h1>{{ store.search ? 'Search results' : store.scopeTitle }}</h1>
        <button
          v-if="!store.collection"
          ref="sortButton"
          type="button"
          class="m-sort"
          aria-haspopup="listbox"
          @click="sortOpen = !sortOpen"
        >
          {{ sortSummary(store.order) }}
        </button>
      </header>
      <p v-if="store.collection === 'trash'" class="dialog-hint">
        Notes in the trash are deleted after 30 days.
      </p>
      <div v-if="store.loadError" class="m-load-error" role="alert">
        <p>Your notes could not be opened. They are still on this device.</p>
        <button type="button" class="primary" @click="retry">Try again</button>
      </div>
      <NoteListItems v-else :dragged-id="null" :drop-target="null" />
    </div>
    <button
      v-if="store.collection !== 'trash'"
      type="button"
      class="m-compose"
      :aria-label="
        store.collection === 'templates' ? 'New template' : 'New note'
      "
      @click="run('newNote')"
    >
      <UiIcon name="notebook-pen" />
    </button>
    <DnMenu
      v-if="sortOpen"
      :anchor="sortButton"
      heading="Sort by"
      :items="sortItems"
      @pick="pickSort"
      @close="sortOpen = false"
    />
  </section>
</template>
