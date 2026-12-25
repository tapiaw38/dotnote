<script setup lang="ts">
import { useNoteList } from '../../composables/useNoteList'
import { useLibrary } from '../../composables/useLibrary'
import { computed, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const store = reactive({ ...useNoteList(), ...useLibrary() })
const modal = useModalStore()
const book = computed(() =>
  store.notebooks.find((item) => item.id === store.notebookId),
)

function go(open: Parameters<typeof modal.open>[0]) {
  modal.open(open)
}
</script>

<template>
  <ModalForm
    title="Library & backups"
    icon="folder"
    wide
    :cancel="null"
    @close="modal.close()"
  >
    <div class="workspace-row">
      <div>
        <strong>Import Markdown</strong>
        <p class="dialog-hint">
          Import a folder of Markdown files as a new notebook. Source files are
          not changed.
        </p>
      </div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="go({ kind: 'path', purpose: 'importFolderAsNotebook' })"
        >
          Choose folder…
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div>
        <strong>Export Markdown</strong>
        <p class="dialog-hint">
          {{
            book
              ? `Exports “${book.name}” and its children, or the entire library.`
              : 'Exports active notes and notebooks into a new folder.'
          }}
        </p>
      </div>
      <div class="workspace-actions">
        <button
          v-if="book"
          type="button"
          @click="
            go({ kind: 'path', purpose: 'exportTree', notebookId: book.id })
          "
        >
          This notebook…
        </button>
        <button
          type="button"
          @click="go({ kind: 'path', purpose: 'exportTree', notebookId: null })"
        >
          Whole library…
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div>
        <strong>Back up the library</strong>
        <p class="dialog-hint">
          Includes notes, links, metadata, Trash, templates, and note revisions.
        </p>
      </div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="go({ kind: 'path', purpose: 'backupSave' })"
        >
          Save backup…
        </button>
        <button
          type="button"
          @click="go({ kind: 'preferences', tab: 'backup' })"
        >
          Automatic backup…
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div>
        <strong>Restore the library</strong>
        <p class="dialog-hint">
          Replaces the library after confirmation and keeps a recovery copy of
          your current data.
        </p>
      </div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="go({ kind: 'path', purpose: 'backupRestore' })"
        >
          Restore backup…
        </button>
      </div>
    </div>
    <template #actions>
      <button type="button" @click="modal.close()">Close</button>
    </template>
  </ModalForm>
</template>
