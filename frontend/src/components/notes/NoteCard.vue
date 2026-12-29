<script setup lang="ts">
import { computed, ref } from 'vue'
import { useCardDetails } from '../../composables/useCardDetails'
import { noteLinkText } from '../../utils/noteLinks'
import { listDate, uiLocale } from '../../utils/noteDisplay'
import { setDragLabel } from '../../utils/dragLabel'
import StatusMark from '../common/StatusMark.vue'
import TagChip from '../common/TagChip.vue'
import NotebookIcon from '../common/NotebookIcon.vue'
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

const flashDelay = computed(() =>
  props.agentMark ? `-${Math.max(0, Date.now() - props.agentMark.at)}ms` : '',
)
const card = ref<HTMLElement | null>(null)
const { progress, titleParts, excerptParts } = useCardDetails(
  card,
  () => props.note.title || 'Untitled note',
  () => props.note.body,
  () => props.terms(),
)
</script>

<template>
  <button
    ref="card"
    type="button"
    class="note-item"
    :class="{
      selected: selected || bulkSelected,
      'bulk-selected': bulkSelected,
      dragging,
      unread: note.agentUnread,
      'agent-read': agentMark?.kind === 'read',
      'agent-write': agentMark?.kind === 'write',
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
      v-if="agentMark"
      :key="`${agentMark.kind}-${agentMark.at}`"
      class="note-agent-flash"
      :style="{ animationDelay: flashDelay }"
      aria-hidden="true"
    ></span>
    <span
      class="note-item-book"
      role="link"
      tabindex="0"
      @click.stop="emit('openNotebook', note.notebookId)"
      @keydown.enter.stop="emit('openNotebook', note.notebookId)"
    >
      <NotebookIcon :icon="notebookIcon" />{{
        showPath && notebookPath ? notebookPath : notebookName
      }}
    </span>
    <span class="note-item-top">
      <StatusMark :status="note.status" />
      <span class="note-item-title"
        >{{ note.pinned ? '★ ' : ''
        }}<template v-for="(part, at) in titleParts" :key="at"
          ><mark v-if="part.hit">{{ part.text }}</mark
          ><template v-else>{{ part.text }}</template></template
        ></span
      >
    </span>
    <span
      v-if="note.agentUnread"
      class="note-unread-dot"
      role="img"
      title="Changed by an agent"
      aria-label="Unread agent change"
    ></span>
    <span class="note-chips">
      <span
        class="note-time"
        :title="new Date(dateValue).toLocaleString(uiLocale)"
        >{{ listDate(dateValue) }}</span
      >
      <span
        v-if="progress"
        class="note-progress"
        :title="`${progress.done} of ${progress.total} tasks completed`"
        >{{ progress.done }} of {{ progress.total }}</span
      >
      <TagChip v-for="tag in note.tags.slice(0, 3)" :key="tag" :tag="tag" />
      <span v-if="note.published" class="note-published" title="Published"
        >Published</span
      >
    </span>
    <span class="note-excerpt"
      ><template v-for="(part, at) in excerptParts" :key="at"
        ><mark v-if="part.hit">{{ part.text }}</mark
        ><template v-else>{{ part.text }}</template></template
      ></span
    >
  </button>
</template>
