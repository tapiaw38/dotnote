<script setup lang="ts">
import { reactive } from 'vue'
import { useSettings } from '../../composables/useSettings'
import { useCommands } from '../../composables/useCommands'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const modal = useModalStore()
const preferences = reactive(useSettings())
const { run } = useCommands()

const goals = [
  [
    'note',
    'Create a note',
    'Start a Markdown note with the compose button or Ctrl+N.',
    'newNote',
  ],
  [
    'notebook',
    'Create a notebook',
    'Create a notebook to group related notes.',
    'newNotebook',
  ],
  [
    'template',
    'Try a template',
    'Start with a reusable layout for meetings, projects, or daily notes.',
    'templates',
  ],
  [
    'quick',
    'Try Quick Open',
    'Use Ctrl+K to find a note, notebook, label, or command.',
    'quick',
  ],
] as const

function start(command: string) {
  modal.close()
  void run(command)
}
</script>

<template>
  <ModalForm
    title="Get started with Dotnote"
    icon="guide-rocket"
    :form="false"
    @close="modal.close()"
  >
    <p class="dialog-hint">Try these steps to set up your workspace.</p>
    <div
      v-for="[id, title, hint, command] in goals"
      :key="id"
      class="workspace-row"
    >
      <div>
        <strong>{{ title }}</strong>
        <p class="dialog-hint">{{ hint }}</p>
      </div>
      <div class="workspace-actions">
        <button type="button" @click="start(command)">
          {{ preferences.guideCompleted.includes(id) ? 'Try again' : 'Try it' }}
        </button>
      </div>
    </div>
  </ModalForm>
</template>
