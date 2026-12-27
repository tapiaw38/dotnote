<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import { noteStatuses } from '../../types/library'
import DnDropdown from '../common/DnDropdown.vue'
import StatusMark from '../common/StatusMark.vue'
import TagInput from './TagInput.vue'
import UiIcon from '../common/UiIcon.vue'
import { lucideName } from '../../utils/notebookIcons'
import { notebookLabel, notebookMenuItems } from '../../utils/notebookItems'
import type { NoteMetaEmits, NoteMetaProps } from './NoteMeta.types'

const props = defineProps<NoteMetaProps>()
const emit = defineEmits<NoteMetaEmits>()

const ui = useUiStore()
const title = ref<HTMLInputElement | null>(null)

watch(
  () => ui.titleFocus,
  async () => {
    await nextTick()
    title.value?.focus()
  },
)

const notebookItems = computed(() =>
  notebookMenuItems(props.notebooks, { root: 'Unfiled' }),
)
const statusItems = noteStatuses.map((value) => ({
  value,
  label: value,
  status: value,
}))
const notebook = computed(() =>
  props.notebooks.find((item) => item.id === props.note.notebookId),
)
const displayLabel = computed(() =>
  notebook.value ? notebookLabel(notebook.value) : 'Unfiled',
)
const ownIcon = computed(() => lucideName(notebook.value?.icon) !== null)
</script>

<template>
  <div class="editor-meta">
    <input
      id="title"
      ref="title"
      class="title-input"
      placeholder="Untitled note"
      aria-label="Note title"
      :value="note.title"
      @input="emit('title', ($event.target as HTMLInputElement).value)"
    />
    <div class="properties">
      <span
        v-if="note.published"
        id="publishedBadge"
        class="published-badge"
        :title="note.published.url"
        >Published</span
      >
      <label class="note-property-select">
        <UiIcon v-if="!ownIcon" name="notebook" />
        <DnDropdown
          label="Note notebook"
          :value="note.notebookId ?? ''"
          :items="notebookItems"
          :display-label="displayLabel"
          search-placeholder="Search notebooks..."
          empty-label="No notebooks found"
          bold
          @change="emit('notebook', $event || null)"
        />
      </label>
      <label class="note-property-select">
        <StatusMark id="statusMark" :status="note.status" />
        <DnDropdown
          label="Note status"
          :value="note.status"
          :items="statusItems"
          :display-label="note.status"
          @change="emit('status', $event)"
        />
      </label>
      <TagInput
        :tags="note.tags"
        :known="knownTags"
        @change="emit('tags', $event)"
      />
      <button
        v-if="backlinkCount"
        id="backlinkCount"
        type="button"
        class="note-backlinks"
        title="Show backlinks"
        :aria-label="`${backlinkCount} ${backlinkCount === 1 ? 'backlink' : 'backlinks'}`"
        @click="emit('backlinks')"
      >
        <UiIcon name="file-text" />{{ backlinkCount }}
        <span>{{ backlinkCount === 1 ? 'backlink' : 'backlinks' }}</span>
      </button>
    </div>
  </div>
</template>
