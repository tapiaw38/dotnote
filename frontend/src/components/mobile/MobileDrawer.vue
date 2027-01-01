<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { useCloudSync } from '../../composables/useCloudSync'
import { useCommands } from '../../composables/useCommands'
import { useLibrary } from '../../composables/useLibrary'
import { useNotebookTree } from '../../composables/useNotebookTree'
import { useNoteList } from '../../composables/useNoteList'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { syncSummary } from '../../utils/syncSummary'
import brandMark from '../../assets/icons/dotnote-orbit.svg'
import UiIcon from '../common/UiIcon.vue'
import NotebookTree from '../sidebar/NotebookTree.vue'
import SidebarFilters from '../sidebar/SidebarFilters.vue'
import MobileSortButton from './MobileSortButton.vue'
import type { MobileDrawerEmits } from './MobileDrawer.types'

const emit = defineEmits<MobileDrawerEmits>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const account = reactive(useAccount())
const sync = reactive(useCloudSync())
const modal = useModalStore()
const { run } = useCommands()
const ui = useUiStore()
const tree = useNotebookTree(ref(''), () => ui.notebooksByCount)
const noPaused = new Set<string>()
const noBranches = new Map<string, string>()

const pinned = computed(
  () => store.workspaceNotes.filter((note) => note.pinned).length,
)
const workspace = computed(() =>
  store.notebooks.find((book) => book.id === store.workspaceId),
)
const rows = computed(() =>
  workspace.value
    ? tree.rows.value
        .filter(({ book }) => book.id !== store.workspaceId)
        .map((row) => ({ ...row, depth: row.depth - 1 }))
    : tree.rows.value,
)
const signedIn = computed(() => account.session.signedIn)
const summary = computed(() =>
  signedIn.value ? syncSummary(sync.status) : 'Notes stay on this device',
)

function show(action: () => unknown) {
  emit('close')
  void action()
}

function onFilter(event: Event) {
  if ((event.target as Element).closest('.side-filter')) emit('close')
}

function onFooter() {
  if (!signedIn.value) return show(account.openProfile)
  if (sync.status.phase === 'off' || sync.status.phase === 'paused')
    return show(sync.openPreferences)
  emit('sync')
}

onMounted(() => void account.load().catch(() => undefined))
</script>

<template>
  <aside class="m-drawer sidebar" aria-label="Library">
    <header class="m-drawer-head">
      <img :src="brandMark" width="30" height="30" alt="" />
      <strong>Dotnote</strong>
      <button
        type="button"
        class="m-icon"
        aria-label="Settings"
        @click="show(() => run('settings'))"
      >
        <UiIcon name="settings" />
      </button>
    </header>
    <div v-if="workspace" class="m-workspace">
      <button
        type="button"
        class="m-icon"
        aria-label="Leave workspace"
        @click="store.leaveWorkspace"
      >
        <UiIcon name="book-open-text" />
      </button>
      <UiIcon name="chevron-right" />
      <strong>{{ workspace.name }}</strong>
    </div>
    <nav class="m-drawer-body">
      <button
        type="button"
        class="all-nav"
        :class="{ active: store.isAllNotes }"
        @click="show(store.showAllNotes)"
      >
        <UiIcon name="file-text" /> All Notes
        <span class="count">{{ store.workspaceNotes.length }}</span>
      </button>
      <button
        v-if="pinned || store.pinnedOnly"
        type="button"
        class="side-filter"
        :class="{ active: store.pinnedOnly }"
        @click="show(store.showPinned)"
      >
        <UiIcon name="pin" /> Pinned <span class="count">{{ pinned }}</span>
      </button>
      <button
        v-if="!workspace"
        type="button"
        class="side-filter"
        :class="{ active: store.collection === 'templates' }"
        @click="show(() => store.showCollection('templates'))"
      >
        <UiIcon name="layout-template" /> Templates
      </button>
      <div class="section-head">
        <span>Notebooks</span>
        <MobileSortButton
          v-model="ui.notebooksByCount"
          label="Sort notebooks by number of notes"
          icon="arrow-down-up"
        />
        <button
          type="button"
          class="m-icon"
          aria-label="New notebook"
          @click="run('newNotebook')"
        >
          <UiIcon name="circle-plus" />
        </button>
      </div>
      <NotebookTree
        :rows="rows"
        :counts="store.notebookCounts"
        :active-id="store.notebookId"
        :filtering="false"
        :paused="noPaused"
        :branches="noBranches"
        @select="(id) => show(() => store.showNotebook(id))"
        @toggle="store.toggleCollapsed"
        @context="modal.open({ kind: 'notebookContext', notebookId: $event })"
      >
        <template #row-action="{ book }">
          <button
            type="button"
            class="m-icon m-enter"
            :aria-label="`Open ${book.name} as workspace`"
            @click="store.enterWorkspace(book.id)"
          >
            <span><UiIcon name="chevron-right" /></span>
          </button>
        </template>
      </NotebookTree>
      <p v-if="!rows.length && !workspace" class="sidebar-no-results">
        No notebooks yet
      </p>
      <div @click="onFilter">
        <SidebarFilters :tags-by-count="ui.tagsByCount">
          <template #tag-actions>
            <MobileSortButton
              v-model="ui.tagsByCount"
              label="Sort tags by number of notes"
              icon="arrow-down-a-z"
            />
          </template>
        </SidebarFilters>
      </div>
      <button
        v-if="!workspace"
        type="button"
        class="side-filter m-trash"
        :class="{ active: store.collection === 'trash' }"
        @click="show(() => store.showCollection('trash'))"
      >
        <UiIcon name="trash-2" /> Trash
        <span class="count">{{ store.trashedNotes.length }}</span>
      </button>
    </nav>
    <button type="button" class="m-account" @click="onFooter">
      <span>
        <strong>{{
          signedIn
            ? account.session.user.name || account.session.user.email
            : 'Sign in'
        }}</strong>
        <small aria-live="polite">{{ summary }}</small>
      </span>
      <UiIcon
        :name="signedIn ? 'refresh-cw' : 'circle-user-round'"
        :class="{ spinning: sync.status.phase === 'syncing' }"
      />
    </button>
  </aside>
</template>
