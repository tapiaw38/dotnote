<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import type { RevisionsModalProps } from './RevisionsModal.types'
import { computed, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { uiLocale } from '../../utils/noteDisplay'
import ModalForm from './ModalForm.vue'

const props = defineProps<RevisionsModalProps>()
const store = reactive(useLibrary())
const modal = useModalStore()

const note = computed(() =>
  store.allNotes.find((item) => item.id === props.noteId),
)
const revisions = computed(() => note.value?.revisions ?? [])
const revision = computed(() =>
  props.index === undefined ? undefined : revisions.value[props.index],
)

async function restore() {
  if (props.index === undefined) return
  modal.close()
  await store.restoreRevision(props.noteId, props.index)
}
</script>

<template>
  <ModalForm
    v-if="revision"
    title="Revision preview"
    icon="eye"
    :form="false"
    @close="modal.close()"
  >
    <p class="dialog-hint">{{ revision.title || 'Untitled note' }}</p>
    <pre class="revision-preview">{{ revision.body || '(Empty note)' }}</pre>
    <div class="workspace-row">
      <div></div>
      <div class="workspace-actions">
        <button
          type="button"
          @click="modal.open({ kind: 'revisions', noteId })"
        >
          Back
        </button>
        <button type="button" class="primary" data-autofocus @click="restore">
          Restore this version
        </button>
      </div>
    </div>
  </ModalForm>
  <ModalForm
    v-else
    title="Revision history"
    icon="file-text"
    :form="false"
    @close="modal.close()"
  >
    <p v-if="!revisions.length" class="dialog-hint">
      No earlier snapshots yet. Snapshots are kept locally as you edit.
    </p>
    <template v-else>
      <p class="dialog-hint">
        Restore an earlier title and body. The current version is kept as a
        snapshot.
      </p>
      <div v-for="(item, at) in revisions" :key="at" class="workspace-row">
        <div>
          <strong>{{ item.title || 'Untitled note' }}</strong>
          <p class="dialog-hint">
            {{ new Date(item.savedAt).toLocaleString(uiLocale) }}
          </p>
        </div>
        <div class="workspace-actions">
          <button
            type="button"
            @click="modal.open({ kind: 'revisionPreview', noteId, index: at })"
          >
            View
          </button>
        </div>
      </div>
    </template>
  </ModalForm>
</template>
