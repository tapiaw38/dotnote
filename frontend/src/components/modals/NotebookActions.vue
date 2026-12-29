<script setup lang="ts">
import type { NotebookActionsProps } from './NotebookActions.types'
import { useNoteList } from '../../composables/useNoteList'
import { reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'

const props = defineProps<NotebookActionsProps>()
const store = reactive(useNoteList())
const modal = useModalStore()
const ui = useUiStore()

function go(action: () => void) {
  modal.close()
  action()
}

function toggleWorkspace() {
  go(() =>
    store.workspaceId === props.book.id
      ? void store.leaveWorkspace()
      : void store.enterWorkspace(props.book.id),
  )
}

async function copyID() {
  modal.close()
  try {
    await navigator.clipboard.writeText(props.book.id)
    ui.notify('Notebook ID copied.')
  } catch (error) {
    ui.error = errorMessage(error)
  }
}
</script>

<template>
  <div class="workspace-row">
    <div><strong>Notebook</strong></div>
    <div class="workspace-actions">
      <button id="toggleWorkspace" type="button" @click="toggleWorkspace">
        {{
          store.workspaceId === book.id
            ? 'Leave workspace'
            : 'Open as workspace'
        }}
      </button>
      <button type="button" @click="copyID">Copy ID</button>
      <button
        type="button"
        @click="
          go(() =>
            modal.open({
              kind: 'notebookName',
              parentId: book.parentId,
              renameId: book.id,
            }),
          )
        "
      >
        Rename
      </button>
      <button
        type="button"
        @click="
          go(() => modal.open({ kind: 'notebookName', parentId: book.id }))
        "
      >
        New child notebook
      </button>
      <button
        type="button"
        @click="
          go(() =>
            modal.open({
              kind: 'path',
              purpose: 'importFile',
              notebookId: book.id,
            }),
          )
        "
      >
        Import Markdown files…
      </button>
      <button
        type="button"
        @click="
          go(() =>
            modal.open({
              kind: 'path',
              purpose: 'importFolder',
              notebookId: book.id,
            }),
          )
        "
      >
        Import Markdown folder…
      </button>
    </div>
  </div>
</template>
