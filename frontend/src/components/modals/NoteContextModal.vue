<script setup lang="ts">
import { usePublish } from '../../composables/usePublish'
import { useExport } from '../../composables/useExport'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import type { NoteContextModalProps } from './NoteContextModal.types'
import { computed, onMounted, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import { noteLinkText } from '../../utils/noteLinks'
import ModalForm from './ModalForm.vue'

const props = defineProps<NoteContextModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const ui = useUiStore()
const publishing = reactive(usePublish())
const { exportNoteHtml, exportNotePdf } = useExport()
const publishConfigured = computed(() => publishing.configured)
onMounted(() => void publishing.load().catch(() => undefined))

const note = computed(() =>
  store.allNotes.find((item) => item.id === props.noteId),
)

function go(action: () => void | Promise<void>) {
  modal.close()
  void action()
}

async function exportHtml() {
  if (note.value) await exportNoteHtml(note.value)
}

async function exportPdf() {
  if (note.value) await exportNotePdf(note.value)
}

async function copyID() {
  if (!note.value) return
  try {
    await navigator.clipboard.writeText(note.value.id)
    ui.notify('Note ID copied.')
  } catch (error) {
    ui.error = errorMessage(error)
  }
}

async function copyPublishedLink() {
  if (!note.value?.published?.url) return
  try {
    await navigator.clipboard.writeText(note.value.published.url)
    ui.notify('Public link copied.')
  } catch (error) {
    ui.error = errorMessage(error)
  }
}

async function copyLink() {
  if (!note.value) return
  try {
    await navigator.clipboard.writeText(noteLinkText(note.value))
    ui.notify('Markdown link copied.')
  } catch (error) {
    ui.error = errorMessage(error)
  }
}

async function select(action: () => Promise<void>) {
  await store.selectNoteById(props.noteId)
  await action()
}
</script>

<template>
  <ModalForm
    v-if="note"
    :title="note.title || 'Untitled note'"
    icon="file-text"
    :form="false"
    @close="modal.close()"
  >
    <div class="workspace-row">
      <div><strong>Organize</strong></div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="go(() => select(() => store.togglePinSelected()))"
        >
          {{ note.pinned ? 'Unpin' : 'Pin' }}
        </button>
        <button
          type="button"
          @click="go(() => select(() => store.duplicateSelected()))"
        >
          Duplicate
        </button>
        <button
          type="button"
          @click="
            go(() =>
              modal.open({ kind: 'moveTarget', target: 'note', id: note!.id }),
            )
          "
        >
          Move…
        </button>
      </div>
    </div>
    <div class="workspace-row">
      <div><strong>Share</strong></div>
      <div class="workspace-actions">
        <button type="button" @click="go(copyID)">Copy ID</button>
        <button type="button" @click="go(copyLink)">Copy Markdown link</button>
        <button type="button" id="exportNoteHtml" @click="go(exportHtml)">
          Export HTML…
        </button>
        <button type="button" id="exportNotePdf" @click="go(exportPdf)">
          Export PDF…
        </button>
        <button
          type="button"
          @click="
            go(() =>
              modal.open({
                kind: 'path',
                purpose: 'exportNote',
                noteId: note!.id,
              }),
            )
          "
        >
          Export Markdown
        </button>
        <template v-if="note.published">
          <button
            type="button"
            id="copyPublishedLink"
            @click="go(copyPublishedLink)"
          >
            Copy public link
          </button>
          <button
            type="button"
            id="updatePublished"
            @click="
              go(() =>
                modal.open({ kind: 'updatePublished', noteId: note!.id }),
              )
            "
          >
            Update published
          </button>
          <button
            type="button"
            id="unpublishNote"
            @click="
              go(() => modal.open({ kind: 'unpublishNote', noteId: note!.id }))
            "
          >
            Unpublish
          </button>
        </template>
        <template v-else>
          <button
            type="button"
            id="publishNote"
            :disabled="!publishConfigured"
            :title="
              publishConfigured
                ? 'Publish as a secret GitHub Gist'
                : 'Connect GitHub in Preferences to publish'
            "
            @click="
              go(() => modal.open({ kind: 'publishNote', noteId: note!.id }))
            "
          >
            Publish
          </button>
        </template>
      </div>
    </div>
    <p v-if="!publishConfigured && !note.published" class="dialog-hint">
      Connect GitHub in Preferences → Integrations to publish notes.
    </p>
    <div class="workspace-row">
      <div><strong>Remove</strong></div>
      <div class="workspace-actions">
        <button
          type="button"
          class="danger"
          @click="go(() => select(() => store.trashSelected()))"
        >
          Move to Trash
        </button>
      </div>
    </div>
  </ModalForm>
</template>
