<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { PrefSyncUnusedItemProps } from './PrefSyncUnusedItem.types'

const props = defineProps<PrefSyncUnusedItemProps>()
const failed = ref(false)
const image = computed(() =>
  /^[a-f0-9]{64}\.(png|jpg|gif|webp)$/i.test(props.item.attachmentId)
    ? `/media/${props.item.attachmentId}`
    : '',
)
watch(
  () => props.item.attachmentId,
  () => {
    failed.value = false
  },
)
</script>

<template>
  <li class="unused-item">
    <img v-if="image && !failed" :src="image" alt="" @error="failed = true" />
    <span v-else class="missing">Not on this device</span>
    <span class="details">
      <span>{{ item.noteTitle || 'Unknown note' }}</span>
      <span class="dialog-hint">{{ size }}</span>
    </span>
  </li>
</template>

<style scoped>
.unused-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
}
img {
  width: 3rem;
  height: 3rem;
  object-fit: cover;
  border-radius: 0.3rem;
  background: var(--list);
  flex: none;
}
.missing {
  width: 5rem;
  flex: none;
  color: var(--muted);
  font-size: 0.75rem;
}
.details {
  display: grid;
  min-width: 0;
  overflow-wrap: anywhere;
}
</style>
