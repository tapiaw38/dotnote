<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useFolderSync } from '../../composables/useFolderSync'
import { useSettings } from '../../composables/useSettings'
import { computed, ref, reactive } from 'vue'
import { noteStatuses } from '../../types/library'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { useNotebookTree } from '../../composables/useNotebookTree'
import AppMenuButton from '../common/AppMenuButton.vue'
import UiIcon from '../common/UiIcon.vue'
import { useCommands } from '../../composables/useCommands'
import AgentActivityPanel from './AgentActivityPanel.vue'
import GetStartedCard from './GetStartedCard.vue'
import NotebookTree from './NotebookTree.vue'
import SidebarFilterList from './SidebarFilterList.vue'
import SidebarMenu from './SidebarMenu.vue'
import brandMark from '../../assets/icons/dotnote-orbit.svg'

const store = reactive({ ...useLibrary(), ...useNoteList() })
const editorSettings = reactive(useEditorSettings())
const sync = reactive(useFolderSync())
const ui = useUiStore()
const preferences = reactive(useSettings())

const goals = [
  { id: 'note', title: 'Create a note' },
  { id: 'notebook', title: 'Create a notebook' },
  { id: 'template', title: 'Try a template' },
  { id: 'quick', title: 'Try Quick Open' },
]

const { run } = useCommands()
const modal = useModalStore()
const notebookFilter = ref('')
const tagFilter = ref('')
const notebookSearch = ref(false)
const tagSearch = ref(false)
const { rows } = useNotebookTree(notebookFilter)

const statusEntries = computed(() =>
  noteStatuses.map((value) => ({
    value,
    count: store.scopeStatusCounts.get(value) ?? 0,
  })),
)
const tagEntries = computed(() => {
  const query = tagFilter.value.trim().toLocaleLowerCase()
  return store.scopeTagCounts
    .filter(([name]) => name.toLocaleLowerCase().includes(query))
    .map(([value, count]) => ({ value, count }))
})
const goalCommands: Record<string, string> = {
  note: 'newNote',
  notebook: 'newNotebook',
  template: 'templates',
  quick: 'quick',
}

function onVimSidebarKey(event: KeyboardEvent) {
  const target = event.target as HTMLElement | null
  if (
    !editorSettings.settings.vimMode ||
    !target ||
    document.querySelector('dialog[open], [role="dialog"], [role="menu"]') ||
    event.ctrlKey ||
    event.altKey ||
    event.metaKey ||
    event.isComposing ||
    target.closest(
      'input,textarea,select,[contenteditable=true],[role=menu],dialog',
    ) ||
    !['h', 'j', 'k', 'l'].includes(event.key)
  )
    return
  const root = event.currentTarget as HTMLElement
  const items = [
    ...root.querySelectorAll<HTMLButtonElement>(
      '.all-nav, .side-filter:not(#leaveWorkspace), .book-select',
    ),
  ].filter((item) => item.getClientRects().length && !item.disabled)
  const current = items.findIndex((item) => item === target)
  if (current < 0) return
  if (event.key === 'j' || event.key === 'k') {
    const next = items[current + (event.key === 'j' ? 1 : -1)]
    if (next) {
      next.focus()
      next.click()
    }
  } else {
    const caret = target
      .closest('.book-row')
      ?.querySelector<HTMLButtonElement>('button.book-caret')
    const expanded = caret?.getAttribute('aria-expanded') === 'true'
    if (
      caret &&
      ((event.key === 'h' && expanded) || (event.key === 'l' && !expanded))
    )
      caret.click()
  }
  event.preventDefault()
}

function startGoal(id: string) {
  void run(goalCommands[id])
}

const pinnedCount = computed(
  () => store.workspaceNotes.filter((note) => note.pinned).length,
)
const unreadCount = computed(
  () => store.workspaceNotes.filter((note) => note.agentUnread).length,
)
</script>

<template>
  <aside class="sidebar" @keydown="onVimSidebarKey">
    <div class="brand title-drag">
      <img class="brand-mark" :src="brandMark" width="22" height="22" alt="" />
      <strong>Dotnote</strong>
      <AppMenuButton
        v-if="!ui.sidebarHidden && !ui.focus"
        button-id="openAppMenu"
      />
      <button
        id="openSettings"
        class="icon-button"
        @click="run('settings')"
        title="Settings (Ctrl+,)"
        aria-label="Settings"
      >
        <UiIcon name="settings" />
      </button>
    </div>
    <div class="sidebar-navigation">
      <GetStartedCard
        v-if="!preferences.guideHidden"
        :goals="goals"
        :completed="preferences.guideCompleted"
        @hide="preferences.setGuideHidden(true)"
        @open="run('gettingStarted')"
        @goal="startGoal"
      />
      <button
        v-if="store.workspaceId"
        id="leaveWorkspace"
        type="button"
        class="side-filter"
        :title="`Leave the ${store.notebookName(store.workspaceId)} workspace`"
        @click="store.leaveWorkspace()"
      >
        <UiIcon name="chevron-left" /> Leave workspace
      </button>
      <button
        id="allNotes"
        class="all-nav"
        :class="{ active: store.isAllNotes }"
        :aria-pressed="store.isAllNotes"
        @click="store.showAllNotes()"
      >
        <UiIcon name="file-text" /> All Notes
        <span id="allCount" class="count">{{
          store.workspaceNotes.length
        }}</span>
      </button>
      <button
        id="unreadNotes"
        class="side-filter"
        :class="{ active: store.unreadOnly }"
        :aria-pressed="store.unreadOnly"
        @click="store.showUnread()"
      >
        <UiIcon name="circle" /> Unread
        <span id="unreadCount" class="count">{{ unreadCount }}</span>
      </button>
      <button
        id="openTemplates"
        class="side-filter"
        :class="{ active: store.collection === 'templates' }"
        :aria-pressed="store.collection === 'templates'"
        @click="store.showCollection('templates')"
      >
        <UiIcon name="layout-template" /> Templates
      </button>
      <div class="section-head">
        <span>Notebooks</span>
        <div class="sidebar-head-actions">
          <button
            id="searchNotebooks"
            type="button"
            aria-controls="filterNotebooks"
            :aria-expanded="notebookSearch"
            aria-label="Search notebooks"
            title="Search notebooks"
            @click="notebookSearch = !notebookSearch"
          >
            <UiIcon name="search" />
          </button>
          <button
            id="newNotebook"
            type="button"
            @click="run('newNotebook')"
            title="New notebook"
            aria-label="New notebook"
          >
            <UiIcon name="circle-plus" />
          </button>
        </div>
      </div>
      <input
        v-show="notebookSearch"
        id="filterNotebooks"
        v-model="notebookFilter"
        class="sidebar-search"
        type="search"
        placeholder="Filter notebooks"
        aria-label="Filter notebooks"
      />
      <NotebookTree
        :rows="rows"
        :counts="store.notebookCounts"
        :active-id="store.notebookId"
        :filtering="Boolean(notebookFilter.trim())"
        :paused="sync.paused"
        @select="store.showNotebook"
        @toggle="store.toggleCollapsed"
        @move="
          (payload) =>
            store.moveNotebookDrop(
              payload.id,
              payload.targetId,
              payload.position,
            )
        "
        @context="modal.open({ kind: 'notebookContext', notebookId: $event })"
        @new-child="modal.open({ kind: 'notebookName', parentId: $event })"
        @rename="
          modal.open({
            kind: 'notebookName',
            parentId: null,
            renameId: $event,
          })
        "
      />
      <div class="section-head">
        <button
          id="toggleStatuses"
          class="sidebar-section-toggle"
          type="button"
          :aria-expanded="ui.statusesOpen"
          aria-controls="statuses"
          @click="ui.statusesOpen = !ui.statusesOpen"
        >
          Status <span class="sidebar-chevron" aria-hidden="true"></span>
        </button>
      </div>
      <SidebarFilterList
        v-show="ui.statusesOpen"
        id="statuses"
        kind="status"
        :entries="statusEntries"
        :active-value="store.status"
        @select="store.showStatus"
      />
      <div class="section-head">
        <button
          id="toggleTags"
          class="sidebar-section-toggle"
          type="button"
          :aria-expanded="ui.tagsOpen"
          aria-controls="tagSection"
          @click="ui.tagsOpen = !ui.tagsOpen"
        >
          Tags <span class="sidebar-chevron" aria-hidden="true"></span>
        </button>
        <div class="sidebar-head-actions">
          <button
            id="searchTags"
            type="button"
            aria-controls="filterTags"
            :aria-expanded="tagSearch"
            aria-label="Search tags"
            title="Search tags"
            @click="tagSearch = !tagSearch"
          >
            <UiIcon name="search" />
          </button>
        </div>
      </div>
      <div v-show="ui.tagsOpen" id="tagSection">
        <input
          v-show="tagSearch"
          id="filterTags"
          v-model="tagFilter"
          class="sidebar-search"
          type="search"
          placeholder="Filter tags"
          aria-label="Filter tags"
        />
        <SidebarFilterList
          id="tags"
          kind="tag"
          :entries="tagEntries"
          :active-value="store.tag"
          :empty-text="tagFilter.trim() ? 'No matching tags' : undefined"
          @select="store.showTag"
        />
      </div>
      <button
        id="openTrash"
        class="side-filter"
        :class="{ active: store.collection === 'trash' }"
        :aria-pressed="store.collection === 'trash'"
        @click="store.showCollection('trash')"
      >
        <UiIcon name="trash-2" /> Trash
        <span id="trashCount" class="count">{{
          store.trashedNotes.length
        }}</span>
      </button>
    </div>
    <AgentActivityPanel v-if="!ui.sidebarHidden" />
    <SidebarMenu
      :pinned-count="pinnedCount"
      :pinned-active="store.pinnedOnly"
      @pinned="store.showPinned()"
      @library="run('library')"
      @activity="run('activity')"
      @guide="run('gettingStarted')"
    />
  </aside>
</template>
