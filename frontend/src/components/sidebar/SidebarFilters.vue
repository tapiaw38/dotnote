<script setup lang="ts">
import { useNoteList } from '../../composables/useNoteList'
import { computed, ref, reactive } from 'vue'
import { noteStatuses } from '../../types/library'
import { useUiStore } from '../../stores/uiStore'
import UiIcon from '../common/UiIcon.vue'
import SidebarFilterList from './SidebarFilterList.vue'
import type { SidebarFiltersProps } from './SidebarFilters.types'

const props = defineProps<SidebarFiltersProps>()
const store = reactive(useNoteList())
const ui = useUiStore()
const tagFilter = ref('')
const tagSearch = ref(false)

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
    .sort(([, a], [, b]) => (props.tagsByCount ? b - a : 0))
    .map(([value, count]) => ({ value, count }))
})
</script>

<template>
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
      <slot name="tag-actions"></slot>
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
</template>
