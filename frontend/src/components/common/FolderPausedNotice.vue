<script setup lang="ts">
import { reactive } from 'vue'
import { useFolderSync } from '../../composables/useFolderSync'
import { useLibrary } from '../../composables/useLibrary'
import { useModalStore } from '../../stores/modalStore'

const sync = reactive(useFolderSync())
const library = reactive(useLibrary())
const modal = useModalStore()

function choose(notebookId: string) {
  modal.open({ kind: 'path', purpose: 'syncFolder', notebookId })
}
</script>

<template>
  <div v-if="sync.notices.length" class="folder-paused-stack">
    <section
      v-for="notice in sync.notices"
      :key="notice.notebookId"
      class="folder-paused"
      role="status"
    >
      <p>
        <strong
          >Folder sync of “{{ library.notebookName(notice.notebookId) }}” is
          paused.</strong
        >
        Its folder is not there: {{ notice.folder }}
      </p>
      <p v-if="notice.suggestion">
        Found it? {{ notice.suggestion.folder }} holds
        {{ notice.suggestion.identical }} of {{ notice.suggestion.total }} files
        unchanged.
      </p>
      <div class="workspace-actions">
        <button
          v-if="notice.suggestion"
          type="button"
          class="primary folder-paused-use"
          @click="sync.relink(notice.notebookId, notice.suggestion.folder)"
        >
          Use this folder
        </button>
        <button type="button" @click="choose(notice.notebookId)">
          Choose folder…
        </button>
        <button type="button" @click="sync.disable(notice.notebookId)">
          Disable sync
        </button>
        <button type="button" @click="sync.dismiss(notice.notebookId)">
          Later
        </button>
      </div>
    </section>
  </div>
</template>
