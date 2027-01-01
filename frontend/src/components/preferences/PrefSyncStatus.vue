<script setup lang="ts">
import { computed } from 'vue'
import { syncPauseHelp } from '../../utils/cloudSyncHelp'
import type {
  PrefSyncStatusEmits,
  PrefSyncStatusProps,
} from './PrefSyncStatus.types'

const props = defineProps<PrefSyncStatusProps>()
const emit = defineEmits<PrefSyncStatusEmits>()
const help = computed(() => syncPauseHelp(props.status.reason))
const lastSynced = computed(() =>
  props.status.lastSyncedAt == null
    ? 'Never'
    : new Date(props.status.lastSyncedAt).toLocaleString(),
)
const phaseLabel = computed(() => {
  if (props.status.phase === 'idle' && props.status.pending > 0)
    return 'Changes waiting'
  if (props.status.phase === 'idle' && props.status.lastSyncedAt == null)
    return 'Waiting for first sync'
  return {
    idle: 'Up to date',
    syncing: 'Syncing',
    retrying: 'Waiting to retry',
    paused: 'Paused',
    off: 'Off',
  }[props.status.phase]
})
</script>

<template>
  <p class="dialog-hint" aria-live="polite">Status: {{ phaseLabel }}</p>
  <p class="dialog-hint">Last synced: {{ lastSynced }}</p>
  <p v-if="status.pending > 0" class="dialog-hint">
    {{ status.pending }}
    {{ status.pending === 1 ? 'change' : 'changes' }} waiting.
  </p>
  <p v-if="status.conflicts > 0" class="dialog-hint">
    {{ status.conflicts }} {{ status.conflicts === 1 ? 'note' : 'notes' }} saved
    as “(conflicted copy)”.
  </p>
  <p v-if="status.skipped > 0" class="dialog-hint">
    {{ status.skipped }} {{ status.skipped === 1 ? 'item' : 'items' }} skipped.
  </p>
  <template v-if="status.phase === 'paused'">
    <p class="dialog-hint" role="status">{{ help.message }}</p>
    <div
      v-if="['profile', 'retry', 'recovery'].includes(help.action)"
      class="dialog-actions"
    >
      <button
        type="button"
        :disabled="busy"
        @click="emit('action', help.action)"
      >
        {{ help.label }}
      </button>
      <button
        v-if="['plan', 'free_ended', 'quota'].includes(status.reason)"
        type="button"
        :disabled="busy"
        @click="emit('retry')"
      >
        Try again
      </button>
    </div>
  </template>
</template>
