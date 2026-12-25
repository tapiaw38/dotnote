<script setup lang="ts">
import { reactive } from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import { useTemplates } from '../../composables/useTemplates'
import { usePublish } from '../../composables/usePublish'
import type { ConfirmModalProps } from './ConfirmModal.types'
import { errorMessage } from '../../utils/errors'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import ModalForm from './ModalForm.vue'

const props = defineProps<ConfirmModalProps>()
const store = reactive({ ...useLibrary(), ...useTemplates(), ...usePublish() })
const modal = useModalStore()
const ui = useUiStore()

const note = store.allNotes.find((item) => item.id === props.targetId)
const template = store.allTemplates.find((item) => item.id === props.targetId)
const book = store.notebooks.find((item) => item.id === props.targetId)
const ids = book ? store.subtreeIds(book.id) : new Set<string>()
const children = ids.size - 1
const live = store.activeNotes.filter(
  (item) => item.notebookId && ids.has(item.notebookId),
).length
const scope = book
  ? children
    ? `“${book.name}” and its ${children} nested ${children === 1 ? 'notebook' : 'notebooks'}`
    : `“${book.name}”`
  : ''
const outcome = live
  ? `Its ${live} ${live === 1 ? 'note moves' : 'notes move'} to Trash, where you can restore ${live === 1 ? 'it' : 'them'} as unfiled.`
  : 'It has no notes.'

async function confirm() {
  modal.close()
  try {
    if (props.kind === 'deleteNote')
      await store.deleteNoteForever(props.targetId)
    else if (props.kind === 'deleteNotebook')
      await store.deleteNotebook(props.targetId)
    else if (props.kind === 'publishNote')
      await store.publishNote(props.targetId)
    else if (props.kind === 'updatePublished')
      await store.publishNote(props.targetId)
    else if (props.kind === 'unpublishNote')
      await store.unpublishNote(props.targetId)
    else await store.removeTemplate(props.targetId)
  } catch (error) {
    ui.error = errorMessage(error)
  }
}
</script>

<template>
  <ModalForm
    :title="
      kind === 'deleteNote'
        ? 'Delete permanently?'
        : kind === 'deleteNotebook'
          ? 'Delete notebook?'
          : kind === 'publishNote'
            ? 'Publish this note?'
            : kind === 'updatePublished'
              ? 'Update published note?'
              : kind === 'unpublishNote'
                ? 'Unpublish note?'
                : 'Remove custom template?'
    "
    icon="triangle-alert"
    @close="modal.close()"
  >
    <p v-if="kind === 'deleteNote'" class="dialog-hint">
      “{{ note?.title || 'Untitled note' }}” and its revisions will be removed.
      This cannot be undone.
    </p>
    <p v-else-if="kind === 'deleteNotebook'" class="dialog-hint">
      {{ scope }} will be deleted. {{ outcome }}
    </p>
    <p v-else-if="kind === 'publishNote'" class="dialog-hint">
      This uploads the rendered HTML and Markdown of “{{ note?.title }}” as a
      secret GitHub Gist. Anyone with the link can read it. Continue?
    </p>
    <p v-else-if="kind === 'updatePublished'" class="dialog-hint">
      This replaces the published Gist content with the current version of “{{
        note?.title
      }}”.
    </p>
    <p v-else-if="kind === 'unpublishNote'" class="dialog-hint">
      This deletes the remote Gist for “{{ note?.title }}” and removes the
      published link.
    </p>
    <p v-else class="dialog-hint">
      Remove “{{ template?.title }}”? Notes created from it will not change.
    </p>
    <template #actions>
      <button type="button" class="danger" data-autofocus @click="confirm">
        {{
          kind === 'deleteNote'
            ? 'Delete permanently'
            : kind === 'deleteNotebook'
              ? 'Delete notebook'
              : kind === 'publishNote'
                ? 'Publish'
                : kind === 'updatePublished'
                  ? 'Update published note'
                  : kind === 'unpublishNote'
                    ? 'Unpublish'
                    : 'Remove template'
        }}
      </button>
    </template>
  </ModalForm>
</template>
