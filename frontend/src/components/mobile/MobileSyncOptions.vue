<script setup lang="ts">
import type {
  MobileSyncOptionsEmits,
  MobileSyncOptionsProps,
} from './MobileSyncOptions.types'

defineProps<MobileSyncOptionsProps>()
const emit = defineEmits<MobileSyncOptionsEmits>()
</script>

<template>
  <div class="mobile-sync-options">
    <button
      type="button"
      :aria-pressed="!enabled"
      :disabled="busy"
      @click="enabled && emit('disable')"
    >
      <span>Don't sync <span v-if="!enabled" aria-hidden="true">✓</span></span>
      <small>Store notes only on this device</small>
    </button>
    <button
      type="button"
      :aria-pressed="enabled"
      :disabled="busy"
      @click="!enabled && emit('enable')"
    >
      <span
        >Dotnote Cloud <span v-if="enabled" aria-hidden="true">✓</span></span
      >
      <small>End-to-end encrypted sync</small>
    </button>
  </div>
</template>
