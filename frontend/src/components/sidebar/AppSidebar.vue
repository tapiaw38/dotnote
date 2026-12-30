<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useFolderSync } from '../../composables/useFolderSync'
import { useSidebarKeys } from '../../composables/useSidebarKeys'
import { computed, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { useNotebookTree } from '../../composables/useNotebookTree'
import AppMenuButton from '../common/AppMenuButton.vue'
import UiIcon from '../common/UiIcon.vue'
import { useCommands } from '../../composables/useCommands'
import AgentActivityPanel from './AgentActivityPanel.vue'
import SidebarGuide from './SidebarGuide.vue'
import SidebarFilters from './SidebarFilters.vue'
import NotebookTree from './NotebookTree.vue'
import SidebarMenu from './SidebarMenu.vue'
import brandMark from '../../assets/icons/dotnote-orbit.svg'

const store = reactive({ ...useLibrary(), ...useNoteList() })
const sync = reactive(useFolderSync())
const ui = useUiStore()

const { run } = useCommands()
const { onVimSidebarKey } = useSidebarKeys()
const modal = useModalStore()
const notebookFilter = ref('')
const notebookSearch = ref(false)
const { rows } = useNotebookTree(notebookFilter)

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
      <SidebarGuide />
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
        :branches="
          new Map(
            sync.bindings.map((binding) => [
              binding.notebookId,
              binding.branch,
            ]),
          )
        "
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
      <SidebarFilters />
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
