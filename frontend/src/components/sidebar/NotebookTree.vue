<script setup lang="ts">
import { ref } from 'vue'
import { setDragLabel } from '../../utils/dragLabel'
import NotebookIcon from '../common/NotebookIcon.vue'
import UiIcon from '../common/UiIcon.vue'
import type { NotebookTreeEmits, NotebookTreeProps } from './NotebookTree.types'

const props = defineProps<NotebookTreeProps>()
const emit = defineEmits<NotebookTreeEmits>()
const dropTarget = ref<{
  id: string
  position: 'before' | 'after' | 'inside'
} | null>(null)

const draggedId = ref<string | null>(null)

function accepts(targetId: string) {
  const books = new Map(props.rows.map((row) => [row.book.id, row.book]))
  for (
    let id: string | null | undefined = targetId;
    id;
    id = books.get(id)?.parentId
  ) {
    if (id === draggedId.value) return false
  }
  return true
}
function onDragEnd() {
  draggedId.value = null
  dropTarget.value = null
}

function onDragOver(event: DragEvent, targetId: string) {
  if (!event.dataTransfer?.types.includes('application/x-dotnote-notebook'))
    return
  if (!accepts(targetId)) {
    dropTarget.value = null
    return
  }
  event.preventDefault()
  const row = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const ratio = (event.clientY - row.top) / Math.max(1, row.height)
  const position = ratio < 0.35 ? 'before' : ratio > 0.65 ? 'after' : 'inside'
  dropTarget.value = { id: targetId, position }
  event.dataTransfer.dropEffect = 'move'
}
function onDrop(event: DragEvent, targetId: string) {
  const id = event.dataTransfer?.getData('application/x-dotnote-notebook')
  if (!id || !accepts(targetId)) return
  event.preventDefault()
  const position =
    dropTarget.value?.id === targetId ? dropTarget.value.position : 'inside'
  dropTarget.value = null
  if (id !== targetId || position !== 'inside')
    emit('move', { id, targetId, position })
}
function onDragLeave(event: DragEvent) {
  if (
    (event.currentTarget as HTMLElement).contains(event.relatedTarget as Node)
  )
    return
  dropTarget.value = null
}

function onDrag(event: DragEvent, id: string, name: string) {
  if (!event.dataTransfer) return
  event.dataTransfer.clearData()
  event.dataTransfer.setData('text/plain', `${name} (${id})`)
  event.dataTransfer.setData('application/x-dotnote-notebook', id)
  event.dataTransfer.effectAllowed = 'copyMove'
  setDragLabel(event, name)
  draggedId.value = id
}

function onKey(event: KeyboardEvent, id: string) {
  if (event.key === 'ContextMenu' || (event.shiftKey && event.key === 'F10')) {
    event.preventDefault()
    emit('context', id)
  }
}
</script>

<template>
  <div id="notebooks" class="notebooks">
    <div
      v-for="row in rows"
      :key="row.book.id"
      class="book-row"
      :class="{
        active: activeId === row.book.id,
        dragging: draggedId === row.book.id,
        'drop-before':
          dropTarget?.id === row.book.id && dropTarget.position === 'before',
        'drop-after':
          dropTarget?.id === row.book.id && dropTarget.position === 'after',
        'drop-inside':
          dropTarget?.id === row.book.id && dropTarget.position === 'inside',
      }"
      :style="{ paddingInlineStart: `${Math.min(row.depth, 8) * 12}px` }"
      draggable="true"
      @dragstart="onDrag($event, row.book.id, row.book.name)"
      @dragover="onDragOver($event, row.book.id)"
      @dragleave="onDragLeave"
      @dragend="onDragEnd"
      @drop="onDrop($event, row.book.id)"
      @contextmenu.prevent="emit('context', row.book.id)"
      @keydown="onKey($event, row.book.id)"
    >
      <button
        v-if="row.nested"
        type="button"
        class="book-caret"
        :aria-expanded="!row.collapsed"
        :disabled="filtering"
        :title="`${row.collapsed ? 'Expand' : 'Collapse'} ${row.book.name}`"
        :aria-label="`${row.collapsed ? 'Expand' : 'Collapse'} ${row.book.name}`"
        @click="emit('toggle', row.book.id)"
      >
        {{ row.collapsed ? '▸' : '▾' }}
      </button>
      <span v-else class="book-caret"></span>
      <button
        type="button"
        class="book-select"
        :title="row.book.name"
        :aria-label="row.book.name"
        :aria-pressed="activeId === row.book.id"
        @click="emit('select', row.book.id)"
      >
        <NotebookIcon :icon="row.book.icon" />
        <span class="nav-label">{{ row.book.name }}</span>
        <span
          v-if="paused.has(row.book.id)"
          class="book-paused"
          title="Folder sync paused: folder not found"
          role="img"
          aria-label="Folder sync paused"
          ><UiIcon name="triangle-alert"
        /></span>
        <span
          v-if="branches.get(row.book.id)"
          class="book-branch"
          :title="branches.get(row.book.id)"
          :aria-label="`Branch ${branches.get(row.book.id)}`"
          >{{ branches.get(row.book.id) }}</span
        >
        <span class="count">{{ counts.get(row.book.id) ?? 0 }}</span>
      </button>
      <slot name="row-action" :book="row.book"></slot>
      <span class="book-actions">
        <button
          type="button"
          :title="`New nested notebook in ${row.book.name}`"
          :aria-label="`New nested notebook in ${row.book.name}`"
          @click="emit('newChild', row.book.id)"
        >
          +
        </button>
        <button
          type="button"
          :title="`Rename ${row.book.name}`"
          :aria-label="`Rename ${row.book.name}`"
          @click="emit('rename', row.book.id)"
        >
          ✎
        </button>
      </span>
    </div>
    <p v-if="filtering && !rows.length" class="sidebar-no-results">
      No matching notebooks
    </p>
  </div>
</template>
