<script setup lang="ts">
import { tagColor } from '../../utils/noteDisplay'
import type { TagChipEmits, TagChipProps } from './TagChip.types'

defineProps<TagChipProps>()
const emit = defineEmits<TagChipEmits>()
</script>

<template>
  <span class="chip note-tag" :style="{ '--label-color': tagColor(tag) }">
    <span>{{ tag }}</span>
    <button
      v-if="removable"
      type="button"
      class="tag-remove"
      :aria-label="`Remove tag ${tag}`"
      @click="emit('remove', tag)"
    >
      ×
    </button>
  </span>
</template>
