<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { computed, onMounted, ref, reactive } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { activityStreaks, buildHeatmap } from '../../utils/activity'
import ModalForm from './ModalForm.vue'

const store = reactive(useLibrary())
const modal = useModalStore()
const dialog = ref<HTMLDialogElement | null>(null)

const activity = computed(() => store.library?.activity)
const today = new Date()
const columns = computed(() => buildHeatmap(activity.value, today))
const streaks = computed(() => activityStreaks(activity.value, today))
const max = computed(() => {
  let value = 0
  for (const column of columns.value)
    for (const cell of column) value = Math.max(value, cell.total)
  return value
})
const color = (total: number) => {
  if (!total) return 'var(--hover)'
  const level = Math.ceil((total / Math.max(1, max.value)) * 4)
  return [
    'var(--hover)',
    'color-mix(in srgb, var(--accent) 28%, var(--paper))',
    'color-mix(in srgb, var(--accent) 48%, var(--paper))',
    'color-mix(in srgb, var(--accent) 70%, var(--paper))',
    'var(--accent)',
  ][Math.min(4, level)]
}
const cellSize = 12
const gap = 2
const width = 52 * (cellSize + gap) - gap
const height = 7 * (cellSize + gap) - gap
onMounted(() => dialog.value?.showModal())
</script>

<template>
  <ModalForm
    title="Activity"
    icon="activity"
    :form="false"
    @close="modal.close()"
  >
    <div class="activity-summary">
      <span
        >Current streak:
        <strong id="currentStreak">{{ streaks.current }}</strong> days</span
      >
      <span
        >Longest streak:
        <strong id="longestStreak">{{ streaks.longest }}</strong> days</span
      >
    </div>
    <svg
      id="activityHeatmap"
      class="activity-heatmap"
      role="img"
      aria-label="Activity over the last 52 weeks"
      :viewBox="`0 0 ${width} ${height}`"
      :width="width"
      :height="height"
    >
      <g v-for="(column, week) in columns" :key="week">
        <rect
          v-for="(cell, day) in column"
          :key="cell.date"
          :x="week * (cellSize + gap)"
          :y="day * (cellSize + gap)"
          :width="cellSize"
          :height="cellSize"
          rx="2"
          :fill="color(cell.total)"
          :data-date="cell.date"
          :data-count="cell.total"
        >
          <title>
            {{ cell.date }}: {{ cell.created }} created,
            {{ cell.edited }} edited
          </title>
        </rect>
      </g>
    </svg>
    <p class="dialog-hint">
      Each column is a week; each cell is a day with created plus edited notes.
    </p>
  </ModalForm>
</template>
