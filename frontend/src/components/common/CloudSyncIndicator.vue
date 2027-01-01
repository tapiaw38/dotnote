<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useCloudSync } from '../../composables/useCloudSync'
import UiIcon from './UiIcon.vue'

const sync = useCloudSync()
const label = computed(() =>
  sync.status.value.phase === 'idle' && sync.status.value.pending > 0
    ? 'Changes waiting'
    : sync.status.value.phase === 'idle' &&
        sync.status.value.lastSyncedAt == null
      ? 'Waiting for first sync'
      : {
          off: 'Sync off',
          idle: 'Sync up to date',
          syncing: 'Syncing',
          retrying: 'Sync waiting to retry',
          paused: 'Sync paused',
        }[sync.status.value.phase],
)
let stop: (() => void) | undefined
let lastFocusSync = 0

function focus() {
  const now = Date.now()
  if (
    sync.status.value.phase !== 'idle' ||
    sync.busy.value ||
    now - lastFocusSync < 30_000
  )
    return
  lastFocusSync = now
  void sync.syncNow().catch(() => undefined)
}

onMounted(() => {
  try {
    stop = sync.listen(sync.apply)
  } catch {
    stop = undefined
  }
  void sync.refresh().catch(() => undefined)
  window.addEventListener('focus', focus)
})
onBeforeUnmount(() => {
  stop?.()
  window.removeEventListener('focus', focus)
})
</script>

<template>
  <button
    v-if="sync.available.value && sync.status.value.phase !== 'off'"
    type="button"
    class="sync-indicator"
    :aria-label="label"
    :title="label"
    @click="sync.openPreferences"
  >
    <UiIcon name="refresh-cw" /><span aria-live="polite">{{ label }}</span>
  </button>
</template>

<style scoped>
.sync-indicator {
  display: inline-flex;
  gap: 0.25rem;
  align-items: center;
  color: var(--muted);
  font-size: 11px;
}
.sync-indicator:hover {
  color: var(--ink);
}
</style>
