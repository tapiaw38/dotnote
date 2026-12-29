<script setup lang="ts">
import { useSettings } from '../../composables/useSettings'
import { useCommands } from '../../composables/useCommands'
import { reactive } from 'vue'
import GetStartedCard from './GetStartedCard.vue'

const preferences = reactive(useSettings())
const { run } = useCommands()

const goals = [
  { id: 'note', title: 'Create a note' },
  { id: 'notebook', title: 'Create a notebook' },
  { id: 'template', title: 'Try a template' },
  { id: 'quick', title: 'Try Quick Open' },
]

const goalCommands: Record<string, string> = {
  note: 'newNote',
  notebook: 'newNotebook',
  template: 'templates',
  quick: 'quick',
}

function startGoal(id: string) {
  void run(goalCommands[id])
}
</script>

<template>
  <GetStartedCard
    v-if="!preferences.guideHidden"
    :goals="goals"
    :completed="preferences.guideCompleted"
    @hide="preferences.setGuideHidden(true)"
    @open="run('gettingStarted')"
    @goal="startGoal"
  />
</template>
