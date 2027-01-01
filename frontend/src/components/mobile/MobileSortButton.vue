<script setup lang="ts">
import UiIcon from '../common/UiIcon.vue'
import type { MobileSortButtonProps } from './MobileSortButton.types'

defineProps<MobileSortButtonProps>()
const byCount = defineModel<boolean>({ required: true })
</script>

<template>
  <button
    type="button"
    class="m-icon m-sort-section"
    :aria-label="label"
    :aria-pressed="byCount"
    @click="byCount = !byCount"
  >
    <UiIcon :name="icon" />
  </button>
</template>
