<script setup lang="ts">
import { computed, reactive } from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteCopy } from '../../composables/useNoteCopy'
import { useNoteList } from '../../composables/useNoteList'
import { useModalStore } from '../../stores/modalStore'
import UiIcon from '../common/UiIcon.vue'
import ModalForm from '../modals/ModalForm.vue'
import type { MobileContextMenuProps } from './MobileContextMenu.types'

const props = defineProps<MobileContextMenuProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const note = computed(() =>
  props.kind === 'note'
    ? store.allNotes.find((item) => item.id === props.id)
    : undefined,
)
const book = computed(() =>
  props.kind === 'notebook'
    ? store.notebooks.find((item) => item.id === props.id)
    : undefined,
)
const { copyLink, copyContent, copyPublishedLink, shareNote } =
  useNoteCopy(note)
const title = computed(() =>
  note.value ? note.value.title || 'Untitled note' : (book.value?.name ?? ''),
)

const onNote = (action: () => unknown) => async () => {
  await store.selectNoteById(props.id)
  await action()
}

const noteActions = () => [
  {
    icon: note.value?.pinned ? 'pin-off' : 'pin',
    label: note.value?.pinned ? 'Unpin' : 'Pin to top',
    run: onNote(store.togglePinSelected),
  },
  {
    icon: 'folder',
    label: 'Move to…',
    run: () => modal.open({ kind: 'moveTarget', target: 'note', id: props.id }),
  },
  { icon: 'copy', label: 'Duplicate', run: onNote(store.duplicateSelected) },
  { icon: 'share-2', label: 'Share', run: shareNote },
  { icon: 'clipboard', label: 'Copy content', run: copyContent },
  ...(note.value?.published
    ? [{ icon: 'link', label: 'Copy public link', run: copyPublishedLink }]
    : []),
  { icon: 'link', label: 'Copy Markdown link', run: copyLink },
  {
    icon: 'trash-2',
    label: 'Move to Trash',
    danger: true,
    run: onNote(store.trashSelected),
  },
]

const notebookActions = () => [
  {
    icon: 'pencil',
    label: 'Rename',
    run: () =>
      modal.open({
        kind: 'notebookName',
        parentId: book.value?.parentId ?? null,
        renameId: props.id,
      }),
  },
  {
    icon: 'image',
    label: 'Change icon',
    run: () => modal.open({ kind: 'notebookIcon', notebookId: props.id }),
  },
  {
    icon: 'folder',
    label: 'Move to…',
    run: () =>
      modal.open({ kind: 'moveTarget', target: 'notebook', id: props.id }),
  },
  {
    icon: 'plus',
    label: 'New sub-notebook',
    run: () => modal.open({ kind: 'notebookName', parentId: props.id }),
  },
  {
    icon: 'trash-2',
    label: 'Delete notebook…',
    danger: true,
    run: () => modal.open({ kind: 'deleteNotebook', notebookId: props.id }),
  },
]

const actions = computed<
  {
    icon: string
    label: string
    danger?: boolean
    run: () => unknown
  }[]
>(() => (props.kind === 'note' ? noteActions() : notebookActions()))

function choose(action: () => unknown) {
  modal.close()
  void action()
}
</script>

<template>
  <ModalForm
    v-if="note || book"
    :title="title"
    :form="false"
    @close="modal.close()"
  >
    <div class="m-context">
      <button
        v-for="action in actions"
        :key="action.label"
        type="button"
        :class="{ danger: action.danger }"
        @click="choose(action.run)"
      >
        <UiIcon :name="action.icon" /> {{ action.label }}
      </button>
    </div>
  </ModalForm>
</template>
