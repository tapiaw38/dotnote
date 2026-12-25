<script setup lang="ts">
import { computed } from 'vue'
import { uiLocale } from '../../utils/noteDisplay'
import type {
  CollectionItemCardEmits,
  CollectionItemCardProps,
} from './CollectionItemCard.types'

const props = defineProps<CollectionItemCardProps>()
const emit = defineEmits<CollectionItemCardEmits>()

const detail = computed(() => {
  if (props.trash) {
    return `Deleted ${new Date(props.item.deletedAt ?? 0).toLocaleDateString(uiLocale)}`
  }
  const excerpt = props.item.body.trim().replace(/\s+/g, ' ')
  if (excerpt) return excerpt.slice(0, 76)
  return props.item.template?.custom ? 'Custom template' : 'Built-in template'
})
</script>

<template>
  <button
    type="button"
    class="note-item collection-item"
    :class="{ selected }"
    :data-item="item.id"
    :aria-pressed="selected"
    :title="item.title || 'Untitled note'"
    @click="emit('select', item.id)"
  >
    <span class="collection-item-title-row">
      <span
        v-if="item.template?.status === 'active'"
        class="template-status-mark"
        title="Active"
        aria-label="Active"
      ></span>
      <span class="note-item-title">{{ item.title || 'Untitled note' }}</span>
    </span>
    <span class="note-excerpt">{{ detail }}</span>
  </button>
</template>
