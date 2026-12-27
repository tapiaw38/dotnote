<script setup lang="ts">
import { computed, reactive, ref, shallowRef, watch } from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import { useModalStore } from '../../stores/modalStore'
import type { RevisionDiffRequest, RevisionDiffResult } from '../../types/diff'
import { uiLocale } from '../../utils/noteDisplay'
import ModalForm from './ModalForm.vue'
import TextDiff from './TextDiff.vue'
import type { RevisionsModalProps } from './RevisionsModal.types'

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
const comparison = shallowRef<RevisionDiffResult | null>(null)
const comparisonError = ref('')
const fullText = ref(false)
const page = ref(0)
const pageCount = computed(() =>
  fullText.value
    ? (comparison.value?.fullPages.length ?? 0)
    : (comparison.value?.pages.length ?? 0),
)

watch(
  () =>
    [
      revision.value?.title,
      revision.value?.body,
      note.value?.title,
      note.value?.body,
    ] as const,
  ([beforeTitle, beforeBody, afterTitle, afterBody], _previous, onCleanup) => {
    comparison.value = null
    comparisonError.value = ''
    page.value = 0
    if (
      beforeTitle === undefined ||
      beforeBody === undefined ||
      afterTitle === undefined ||
      afterBody === undefined
    )
      return
    const worker = new Worker(
      new URL('../../workers/revisionDiff.ts', import.meta.url),
      { type: 'module' },
    )
    onCleanup(() => worker.terminate())
    worker.onmessage = (event: MessageEvent<RevisionDiffResult>) => {
      comparison.value = event.data
      worker.terminate()
    }
    worker.onerror = () => {
      comparisonError.value = 'Could not compare this revision.'
      worker.terminate()
    }
    const request: RevisionDiffRequest = {
      beforeTitle,
      beforeBody,
      afterTitle,
      afterBody,
    }
    worker.postMessage(request)
  },
  { immediate: true },
)

function toggleText() {
  fullText.value = !fullText.value
  page.value = 0
}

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
    <p class="dialog-hint">
      Comparing this revision with the current note, including unsaved changes.
    </p>
    <button type="button" @click="toggleText">
      {{ fullText ? 'Show differences' : 'Show full text' }}
    </button>
    <p v-if="comparisonError" class="dialog-hint" role="alert">
      {{ comparisonError }}
    </p>
    <p v-else-if="!comparison" class="dialog-hint" role="status">Comparing…</p>
    <template v-else-if="fullText">
      <p class="dialog-hint">{{ revision.title || 'Untitled note' }}</p>
      <pre class="revision-preview">{{
        comparison.fullPages[page] || '(Empty note)'
      }}</pre>
    </template>
    <template v-else>
      <p
        v-if="!comparison.title.length && !comparison.pages.length"
        class="dialog-hint"
      >
        No differences.
      </p>
      <template v-if="comparison.title.length">
        <p class="dialog-hint">Title</p>
        <TextDiff :sections="comparison.title" />
      </template>
      <template v-if="comparison.pages.length">
        <p class="dialog-hint">Body</p>
        <p v-if="comparison.coarse" class="dialog-hint">
          Large changes are shown as whole text rather than line-by-line.
        </p>
        <TextDiff :sections="comparison.pages[page]" />
      </template>
    </template>
    <div v-if="pageCount > 1" class="workspace-actions">
      <button type="button" :disabled="page === 0" @click="page--">
        Previous page
      </button>
      <span aria-live="polite">Page {{ page + 1 }} of {{ pageCount }}</span>
      <button type="button" :disabled="page + 1 >= pageCount" @click="page++">
        Next page
      </button>
    </div>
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
