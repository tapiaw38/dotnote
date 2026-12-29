<script setup lang="ts">
import { useExport } from '../../composables/useExport'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNotebookSyncStatus } from '../../composables/useNotebookSyncStatus'
import type { NotebookContextModalProps } from './NotebookContextModal.types'
import { computed, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'
import NotebookIconPicker from './NotebookIconPicker.vue'
import NotebookActions from './NotebookActions.vue'
import NotebookSyncSection from './NotebookSyncSection.vue'

const props = defineProps<NotebookContextModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const { exportNotebookHtml } = useExport()
const { sync, candidates, binding, syncText, syncKnown } =
  useNotebookSyncStatus(() => props.notebookId)

const book = computed(() =>
  store.notebooks.find((item) => item.id === props.notebookId),
)

function go(action: () => void) {
  modal.close()
  action()
}

async function exportNotebook() {
  modal.close()
  const ids = store.subtreeIds(props.notebookId)
  await exportNotebookHtml(
    store.activeNotes.filter(
      (note) => note.notebookId && ids.has(note.notebookId),
    ),
  )
}

async function useCandidate(folder: string) {
  modal.close()
  await sync.relink(props.notebookId, folder)
}

async function disableSync() {
  modal.close()
  await sync.disable(props.notebookId)
}
</script>

<template>
  <ModalForm
    v-if="book"
    :title="book.name"
    icon="notebook"
    :form="false"
    @close="modal.close()"
  >
    <NotebookIconPicker
      :book="book"
      @choose="
        go(() => modal.open({ kind: 'notebookIcon', notebookId: book!.id }))
      "
    />
    <NotebookActions :book="book" />
    <NotebookSyncSection
      :binding="binding"
      :sync-known="syncKnown"
      @choose="
        go(() =>
          modal.open({
            kind: 'path',
            purpose: 'syncFolder',
            notebookId: book!.id,
          }),
        )
      "
      @disable="disableSync"
    />
    <div class="workspace-row">
      <div><strong>Organize</strong></div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="
            go(() =>
              modal.open({
                kind: 'moveTarget',
                target: 'notebook',
                id: book!.id,
              }),
            )
          "
        >
          Move notebook…
        </button>
        <button type="button" id="exportNotebook" @click="exportNotebook">
          Export notebook HTML…
        </button>
        <button
          type="button"
          @click="
            go(() => {
              void store.showNotebook(book!.id)
              modal.open({ kind: 'library' })
            })
          "
        >
          Export options
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div><strong>Remove</strong></div>
      <div class="workspace-actions">
        <button
          type="button"
          class="danger"
          @click="
            go(() =>
              modal.open({ kind: 'deleteNotebook', notebookId: book!.id }),
            )
          "
        >
          Delete notebook…
        </button>
      </div>
    </div>
    <div
      v-for="candidate in candidates"
      :key="candidate.folder"
      class="workspace-row folder-candidate"
    >
      <div>
        <strong>{{ candidate.folder }}</strong>
        <p class="dialog-hint">
          {{ candidate.identical }} of {{ candidate.total }} files unchanged,
          {{ candidate.matched }} with the same name.
        </p>
      </div>
      <div class="workspace-actions">
        <button type="button" @click="useCandidate(candidate.folder)">
          Use this folder
        </button>
      </div>
    </div>
    <p
      class="dialog-hint folder-sync-status"
      :class="{
        'is-enabled': Boolean(binding && binding.state === 'active'),
        'is-disabled': syncKnown && !binding,
      }"
    >
      {{ syncText }}
    </p>
  </ModalForm>
</template>
