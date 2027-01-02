<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref } from 'vue'
import { useCloudSync } from '../../composables/useCloudSync'
import type { SyncPauseHelp } from '../../types/cloudSync'
import PrefSyncStatus from './PrefSyncStatus.vue'
import PrefSyncCompression from './PrefSyncCompression.vue'
import PrefSyncUnused from './PrefSyncUnused.vue'
import { errorMessage, unexpectedErrorMessage } from '../../utils/errors'
import type { PrefSyncActiveEmits } from './PrefSyncActive.types'

const emit = defineEmits<PrefSyncActiveEmits>()
const sync = useCloudSync()
const code = ref('')
const error = ref('')
const confirming = ref(false)
const confirmation = ref('')
const confirmationInput = ref<HTMLInputElement | null>(null)
let disposed = false
const status = sync.status

async function act(task: () => Promise<unknown>, message: string) {
  error.value = ''
  try {
    await task()
    if (!disposed) await sync.refresh().catch(() => undefined)
    return true
  } catch (cause) {
    if (!disposed) {
      const detail = errorMessage(cause)
      error.value = detail === unexpectedErrorMessage ? message : detail
    }
    return false
  }
}

async function showCode() {
  error.value = ''
  try {
    const value = await sync.recoveryCode()
    if (!disposed)
      code.value =
        value
          .replace(/[\s-]/g, '')
          .match(/.{1,4}/g)
          ?.join('-') ?? ''
  } catch {
    if (!disposed) error.value = 'Could not show the recovery code.'
  }
}

async function copyCode() {
  try {
    await sync.copy(code.value)
  } catch {
    error.value = 'Could not copy the recovery code.'
  }
}

async function openDelete() {
  confirming.value = true
  confirmation.value = ''
  await nextTick()
  confirmationInput.value?.focus()
}

function cancelDelete() {
  confirming.value = false
  confirmation.value = ''
}

async function removeCloud() {
  if (confirmation.value !== 'DELETE') return
  if (await act(sync.deleteCloudCopy, 'Could not delete the cloud copy.')) {
    confirmation.value = ''
    confirming.value = false
  }
}

function pauseAction(action: SyncPauseHelp['action']) {
  if (action === 'profile') sync.openProfile()
  else if (action === 'retry') void act(sync.syncNow, 'Could not resume sync.')
  else if (action === 'recovery') emit('recover')
}

onBeforeUnmount(() => {
  disposed = true
  code.value = ''
  confirmation.value = ''
})
</script>

<template>
  <PrefSyncStatus
    :status="status"
    :busy="sync.busy.value"
    @action="pauseAction"
    @retry="act(sync.syncNow, 'Could not resume sync.')"
  />
  <PrefSyncCompression />
  <PrefSyncUnused />
  <p v-if="error" class="error" role="alert">{{ error }}</p>
  <div class="dialog-actions">
    <button
      type="button"
      :disabled="
        sync.busy.value ||
        status.phase === 'syncing' ||
        status.phase === 'paused'
      "
      @click="act(sync.syncNow, 'Could not sync now.')"
    >
      Sync now
    </button>
    <button
      v-if="!code"
      type="button"
      :disabled="sync.busy.value"
      @click="showCode"
    >
      Show recovery code
    </button>
    <button v-else type="button" @click="code = ''">Hide recovery code</button>
  </div>
  <template v-if="code">
    <p class="dialog-hint">
      Keep this code safe. Without it and an active device, your cloud notes
      cannot be recovered.
    </p>
    <p class="sync-code" aria-label="Recovery code">{{ code }}</p>
    <div class="dialog-actions">
      <button type="button" @click="copyCode">Copy</button>
    </div>
  </template>
  <div class="dialog-actions">
    <button
      type="button"
      :disabled="sync.busy.value"
      @click="act(sync.disable, 'Could not turn off sync.')"
    >
      Turn off
    </button>
    <button
      type="button"
      class="danger"
      :disabled="sync.busy.value"
      @click="openDelete"
    >
      Delete cloud copy
    </button>
  </div>
  <p class="dialog-hint">Turning off keeps your local notes and cloud copy.</p>
  <form
    v-if="confirming"
    @submit.prevent="removeCloud"
    @keydown.esc.prevent.stop="cancelDelete"
  >
    <p class="dialog-hint">
      This deletes the cloud copy. Notes on this device stay here. Type DELETE
      to confirm.
    </p>
    <label
      >Type DELETE
      <input ref="confirmationInput" v-model="confirmation" autocomplete="off"
    /></label>
    <div class="dialog-actions">
      <button
        type="submit"
        class="danger"
        :disabled="confirmation !== 'DELETE' || sync.busy.value"
      >
        Delete permanently
      </button>
      <button type="button" @click="cancelDelete">Cancel</button>
    </div>
  </form>
</template>

<style scoped src="./prefSync.css"></style>
