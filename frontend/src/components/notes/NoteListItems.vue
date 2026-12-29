<script setup lang="ts">
import type { NoteListItemsProps } from './NoteListItems.types'
import { useNoteList } from '../../composables/useNoteList'
import { useLibrary } from '../../composables/useLibrary'
import { useAgent } from '../../composables/useAgent'
import { computed, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import CollectionItemCard from '../collections/CollectionItemCard.vue'
import NoteCard from './NoteCard.vue'

defineProps<NoteListItemsProps>()
const store = reactive({ ...useNoteList(), ...useLibrary() })
const agent = reactive(useAgent())
const modal = useModalStore()

const searchTerms = () => store.terms

const dateOf = (note: { createdAt?: number; updatedAt: number }) =>
  store.order.startsWith('created-')
    ? (note.createdAt ?? note.updatedAt)
    : note.updatedAt
const emptyText = computed(() =>
  store.search || store.tag || store.status
    ? 'No matching notes.'
    : 'No notes here yet.',
)
const mixedNotebooks = computed(() => {
  if (store.collection) return false
  const mixedScope = Boolean(
    store.isAllNotes ||
    store.tag ||
    store.status ||
    store.search ||
    store.unreadOnly ||
    store.pinnedOnly,
  )
  if (!mixedScope) return false
  const books = new Set(store.scopedNotes.map((note) => note.notebookId))
  return books.size > 1
})
function setSelectHandler(id: string, event: MouseEvent) {
  store.handleNoteSelect(id, event)
}
</script>

<template>
  <template v-if="store.collection">
    <p v-if="!store.collectionItems.length" class="list-empty">
      {{
        store.search
          ? 'No matching items.'
          : store.collection === 'trash'
            ? 'Trash is empty.'
            : 'No templates.'
      }}
    </p>
    <template v-for="(item, index) in store.collectionItems" :key="item.id">
      <p
        v-if="
          item.group && item.group !== store.collectionItems[index - 1]?.group
        "
        class="collection-group"
      >
        {{ item.group }}
      </p>
      <CollectionItemCard
        :item="item"
        :trash="store.collection === 'trash'"
        :selected="store.collectionId === item.id"
        @select="store.selectCollectionItem"
      />
    </template>
  </template>
  <template v-else>
    <p v-if="!store.scopedNotes.length" class="list-empty">
      {{ emptyText }}
    </p>
    <NoteCard
      v-for="note in store.scopedNotes"
      :key="note.id"
      :note="note"
      :terms="searchTerms"
      :notebook-name="store.notebookName(note.notebookId)"
      :notebook-path="store.notebookPath(note.notebookId)"
      :notebook-icon="store.notebookIcon(note.notebookId)"
      :show-path="mixedNotebooks"
      :selected="store.selection.length < 2 && store.noteId === note.id"
      :bulk-selected="store.selection.includes(note.id)"
      :date-value="dateOf(note)"
      :agent-mark="agent.highlights.get(note.id)"
      :dragging="draggedId === note.id"
      :drop-mark="dropTarget?.id === note.id ? dropTarget.position : undefined"
      @select="setSelectHandler"
      @open-notebook="(id) => id && store.showNotebook(id)"
      @context="modal.open({ kind: 'noteContext', noteId: $event })"
    />
  </template>
</template>
