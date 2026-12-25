<script setup lang="ts">
import { computed } from 'vue'
import { noteLinkText } from '../../utils/noteLinks'
import { listDate, noteExcerpt, uiLocale } from '../../utils/noteDisplay'
import { setDragLabel } from '../../utils/dragLabel'
import StatusMark from '../common/StatusMark.vue'
import TagChip from '../common/TagChip.vue'
import UiIcon from '../common/UiIcon.vue'
import type { NoteCardEmits, NoteCardProps } from './NoteCard.types'

const props = defineProps<NoteCardProps>()
const emit = defineEmits<NoteCardEmits>()

function onDrag(event: DragEvent) {
  if (!event.dataTransfer) return
  event.dataTransfer.clearData()
  event.dataTransfer.setData('text/plain', noteLinkText(props.note))
  event.dataTransfer.setData('application/x-dotnote-note', props.note.id)
  event.dataTransfer.effectAllowed = 'copyMove'
  setDragLabel(event, props.note.title || 'Untitled note')
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) {
    event.preventDefault()
    emit('context', props.note.id)
  }
}

const title = computed(
  () =>
    `${props.note.pinned ? '★ ' : ''}${props.note.title || 'Untitled note'}`,
)
</script>

<template>
  <button
    type="button"
    class="note-item"
    :class="{
      selected: selected || bulkSelected,
      'bulk-selected': bulkSelected,
      dragging,
      unread: note.agentUnread,
      'agent-read': agentMark === 'read',
      'agent-write': agentMark === 'write',
      'drop-before': dropMark === 'before',
      'drop-after': dropMark === 'after',
    }"
    :data-note="note.id"
    :aria-pressed="selected || Boolean(bulkSelected)"
    :aria-description="`Status: ${note.status}`"
    @click="emit('select', note.id, $event)"
    draggable="true"
    @dragstart="onDrag"
    @contextmenu.prevent="emit('context', note.id)"
    @keydown="onKey"
  >
    <span
      class="note-item-book"
      role="link"
      tabindex="0"
      @click.stop="emit('openNotebook', note.notebookId)"
      @keydown.enter.stop="emit('openNotebook', note.notebookId)"
    >
      <span v-if="notebookIcon" class="book-icon">{{ notebookIcon }}</span>
      <UiIcon v-else name="notebook" />{{
        showPath && notebookPath ? notebookPath : notebookName
      }}
    </span>
    <span class="note-item-top">
      <StatusMark :status="note.status" />
      <span class="note-item-title">{{ title }}</span>
      <span
        v-if="note.agentUnread"
        class="note-unread-dot"
        title="Changed by an agent"
        aria-label="Unread agent change"
      ></span>
    </span>
    <span class="note-chips">
      <span
        class="note-time"
        :title="new Date(dateValue).toLocaleString(uiLocale)"
        >{{ listDate(dateValue) }}</span
      >
      <TagChip v-for="tag in note.tags.slice(0, 3)" :key="tag" :tag="tag" />
      <span v-if="note.published" class="note-published" title="Published"
        >Published</span
      >
    </span>
    <span class="note-excerpt">{{ noteExcerpt(note.body) }}</span>
  </button>
</template>
