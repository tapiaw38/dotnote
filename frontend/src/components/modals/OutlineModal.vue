<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import type { OutlineModalProps } from './OutlineModal.types'
import { onMounted, ref, reactive } from 'vue'
import { useNoteNavigation } from '../../composables/useNoteNavigation'
import { usePreview } from '../../composables/usePreview'
import { useModalStore } from '../../stores/modalStore'
import type { Heading } from '../../types/outline'
import { errorMessage } from '../../utils/errors'
import ModalForm from './ModalForm.vue'

const { outline } = usePreview()
const props = defineProps<OutlineModalProps>()
const store = reactive(useLibrary())
const modal = useModalStore()
const { revealHeading } = useNoteNavigation()
const headings = ref<Heading[] | null>(null)
const failure = ref('')

onMounted(async () => {
  const note = store.allNotes.find((item) => item.id === props.noteId)
  try {
    headings.value = await outline(note?.body ?? '')
  } catch (error) {
    failure.value = errorMessage(error)
  }
})

function go(heading: Heading) {
  modal.close()
  void revealHeading(props.noteId, heading.id)
}
</script>

<template>
  <ModalForm
    icon="file-text"
    title="Note outline"
    :form="false"
    @close="modal.close()"
  >
    <p v-if="failure" class="dialog-hint">{{ failure }}</p>
    <p v-else-if="!headings" class="dialog-hint">Reading headings…</p>
    <p v-else-if="!headings.length" class="dialog-hint">
      No Markdown headings in this note.
    </p>
    <div
      v-for="heading in headings ?? []"
      :key="heading.id"
      class="workspace-row"
    >
      <div>
        <strong>{{ heading.text }}</strong>
        <p class="dialog-hint">
          H{{ heading.level }} · Line {{ heading.line }}
        </p>
      </div>
      <div class="workspace-actions">
        <button type="button" @click="go(heading)">Go to</button>
      </div>
    </div>
  </ModalForm>
</template>
