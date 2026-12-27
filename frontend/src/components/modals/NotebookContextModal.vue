<script setup lang="ts">
import { useExport } from '../../composables/useExport'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useFolderSync } from '../../composables/useFolderSync'
import type { NotebookContextModalProps } from './NotebookContextModal.types'
import { computed, onMounted, ref, reactive } from 'vue'
import type { FolderBinding, FolderCandidate } from '../../types/folderSync'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import NotebookIcon from '../common/NotebookIcon.vue'
import { lucideName } from '../../utils/notebookIcons'
import ModalForm from './ModalForm.vue'

const props = defineProps<NotebookContextModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const ui = useUiStore()
const sync = reactive(useFolderSync())
const { exportNotebookHtml } = useExport()
const candidates = ref<FolderCandidate[]>([])

const book = computed(() =>
  store.notebooks.find((item) => item.id === props.notebookId),
)
const binding = ref<FolderBinding | null>(null)
const syncText = ref('Checking folder sync…')
const syncKnown = ref(false)
const iconDraft = ref(
  lucideName(book.value?.icon) === null ? (book.value?.icon ?? '') : '',
)

onMounted(async () => {
  try {
    const items = await sync.status()
    binding.value =
      items.find((item) => item.notebookId === props.notebookId) ?? null
    syncKnown.value = true
    syncText.value =
      binding.value?.state === 'paused'
        ? `⚠ Sync paused · folder not found: ${binding.value.folder}`
        : binding.value?.lastError
          ? `⚠ Sync failed · ${binding.value.lastError}`
          : binding.value
            ? `● Sync enabled${binding.value.conflicts ? ` · ${binding.value.conflicts} conflict(s)` : ''} · ${binding.value.folder}`
            : '○ Sync is off.'
    if (binding.value && binding.value.state !== 'active')
      candidates.value = await sync.suggest(props.notebookId)
  } catch {
    syncText.value = 'Sync status unavailable.'
  }
})

function go(action: () => void) {
  modal.close()
  action()
}

function toggleWorkspace() {
  go(() =>
    store.workspaceId === props.notebookId
      ? void store.leaveWorkspace()
      : void store.enterWorkspace(props.notebookId),
  )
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

async function setIcon() {
  const icon = iconDraft.value.trim()
  if (!icon) return
  await store.setNotebookIcon(props.notebookId, icon)
  ui.notify('Notebook icon updated.')
}

async function removeIcon() {
  await store.setNotebookIcon(props.notebookId, null)
  iconDraft.value = ''
  ui.notify('Notebook icon cleared.')
}

async function copyID() {
  modal.close()
  try {
    await navigator.clipboard.writeText(props.notebookId)
    ui.notify('Notebook ID copied.')
  } catch (error) {
    ui.error = errorMessage(error)
  }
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
    <div class="workspace-row">
      <div>
        <strong>Icon <NotebookIcon :icon="book.icon" /></strong>
        <p class="dialog-hint">
          Choose an icon or use an emoji. Without one, the folder icon is shown.
        </p>
      </div>
      <div class="workspace-actions">
        <input
          id="notebookIcon"
          v-model="iconDraft"
          type="text"
          maxlength="8"
          aria-label="Notebook icon"
          placeholder="📚"
        />
        <button
          id="setNotebookIcon"
          type="button"
          :disabled="!iconDraft.trim()"
          @click="setIcon"
        >
          Set icon
        </button>
        <button
          id="chooseNotebookIcon"
          type="button"
          @click="
            go(() => modal.open({ kind: 'notebookIcon', notebookId: book!.id }))
          "
        >
          Choose icon…
        </button>
        <button
          v-if="book.icon"
          id="removeNotebookIcon"
          type="button"
          @click="removeIcon"
        >
          Remove icon
        </button>
      </div>
    </div>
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
                parentId: book!.parentId,
                renameId: book!.id,
              }),
            )
          "
        >
          Rename
        </button>
        <button
          type="button"
          @click="
            go(() => modal.open({ kind: 'notebookName', parentId: book!.id }))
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
                notebookId: book!.id,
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
                notebookId: book!.id,
              }),
            )
          "
        >
          Import Markdown folder…
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div>
        <strong>Folder sync</strong>
        <p class="dialog-hint">
          Keep Markdown files and this notebook synchronized. Conflicts and
          deletions are preserved.
        </p>
      </div>
      <div class="workspace-actions">
        <button
          type="button"
          :class="{ 'sync-on': Boolean(binding) }"
          @click="
            go(() =>
              modal.open({
                kind: 'path',
                purpose: 'syncFolder',
                notebookId: book!.id,
              }),
            )
          "
        >
          {{ binding ? 'Change sync folder…' : 'Enable sync…' }}
        </button>
        <button
          type="button"
          :class="{ 'sync-off': syncKnown && !binding }"
          @click="disableSync"
        >
          Disable sync
        </button>
      </div>
    </div>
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
