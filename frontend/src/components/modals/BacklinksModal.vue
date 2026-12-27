<script setup lang="ts">
import { onMounted, reactive } from 'vue'
import { useBacklinks } from '../../composables/useBacklinks'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'
import type { BacklinksModalProps } from './BacklinksModal.types'

const props = defineProps<BacklinksModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const links = reactive(useBacklinks())
const { flushSave } = useNoteSave()
const modal = useModalStore()

onMounted(async () => {
  await flushSave()
  await links.load(props.noteId)
})

function open(noteId: string) {
  modal.close()
  void store.openNote(noteId)
}
</script>

<template>
  <ModalForm
    icon="file-text"
    title="Backlinks"
    :form="false"
    @close="modal.close()"
  >
    <p v-if="!links.ready" class="dialog-hint">Looking for backlinks…</p>
    <p v-else-if="!links.backlinks.length" class="dialog-hint">
      No notes link to this one.
    </p>
    <div
      v-for="item in links.backlinks"
      :key="item.noteId"
      class="workspace-row backlink"
    >
      <div>
        <strong>{{ item.title || 'Untitled note' }}</strong>
        <p class="dialog-hint">{{ store.notebookPath(item.notebookId) }}</p>
        <p class="dialog-hint">
          Line {{ item.lines[0].line }} · {{ item.lines[0].text }}
        </p>
      </div>
      <div class="workspace-actions">
        <button
          type="button"
          :aria-label="`Open ${item.title || 'Untitled note'}`"
          @click="open(item.noteId)"
        >
          Open
        </button>
      </div>
    </div>
  </ModalForm>
</template>
