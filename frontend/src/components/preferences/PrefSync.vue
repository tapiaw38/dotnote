<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { useCloudSync } from '../../composables/useCloudSync'
import { usePlatform } from '../../composables/usePlatform'
import type { SyncSetup } from '../../types/cloudSync'
import { errorMessage, unexpectedErrorMessage } from '../../utils/errors'
import PrefSyncSetup from './PrefSyncSetup.vue'
import MobileSyncOptions from '../mobile/MobileSyncOptions.vue'
import PrefSyncActive from './PrefSyncActive.vue'

const sync = useCloudSync()
const { isMobile } = usePlatform()
const account = useAccount()
const mode = ref<SyncSetup['mode'] | null>(null)
const recoveryCode = ref('')
const error = ref('')
const loading = ref(true)
let disposed = false
let starting = false
const signedIn = computed(() => account.session.value.signedIn)

function grouped(code: string) {
  return (
    code
      .replace(/[\s-]/g, '')
      .match(/.{1,4}/g)
      ?.join('-') ?? ''
  )
}

async function retryStatus() {
  error.value = ''
  try {
    await sync.refresh()
  } catch {
    error.value = 'Could not load sync status. Try again.'
  }
}

async function start() {
  error.value = ''
  starting = true
  try {
    const setup = await sync.start()
    if (disposed) {
      await sync.cancel()
      return
    }
    mode.value = setup.mode
    recoveryCode.value =
      setup.mode === 'new' ? grouped(setup.recoveryCode ?? '') : ''
  } catch (cause) {
    if (!disposed) {
      const message = errorMessage(cause)
      error.value =
        message === unexpectedErrorMessage
          ? 'Could not start sync setup. Try again.'
          : message
    }
  } finally {
    starting = false
  }
}

async function complete(task: () => Promise<unknown>, message: string) {
  error.value = ''
  try {
    await task()
    mode.value = null
    recoveryCode.value = ''
    await sync.refresh().catch(() => undefined)
  } catch (cause) {
    if (!disposed) {
      const detail = errorMessage(cause)
      error.value = detail === unexpectedErrorMessage ? message : detail
    }
  }
}

async function cancel() {
  recoveryCode.value = ''
  mode.value = null
  error.value = ''
  try {
    await sync.cancel()
  } catch {
    error.value = 'Could not cancel setup.'
  }
}

async function copy() {
  try {
    await sync.copy(recoveryCode.value)
  } catch {
    error.value = 'Could not copy the recovery code.'
  }
}

onMounted(async () => {
  try {
    await account.load()
  } catch {
    if (!signedIn.value)
      error.value = 'Could not load your session. Open Profile to try again.'
  }
  if (signedIn.value) {
    try {
      await sync.refresh()
    } catch {
      error.value = 'Could not load sync status. Try again.'
    }
  }
  loading.value = false
})

onBeforeUnmount(() => {
  disposed = true
  recoveryCode.value = ''
  if (mode.value || starting) void sync.cancel().catch(() => undefined)
})
</script>

<template>
  <h3>Sync</h3>
  <p class="dialog-hint">
    Your synced notes are encrypted. Dotnote cannot read them. Dotnote AI
    receives the text you ask it to process.
  </p>
  <MobileSyncOptions
    v-if="isMobile && !loading && !mode"
    :enabled="sync.status.value.phase !== 'off'"
    :busy="sync.busy.value"
    @disable="complete(sync.disable, 'Could not turn off sync.')"
    @enable="signedIn ? start() : sync.openProfile()"
  />
  <p v-if="loading" class="dialog-hint" role="status">Loading sync…</p>
  <template v-else-if="!signedIn">
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <p class="dialog-hint">Sign in to use Cloud Sync.</p>
    <div class="dialog-actions">
      <button type="button" @click="sync.openProfile">Open Profile</button>
    </div>
  </template>
  <template v-else-if="!sync.available.value">
    <p class="error" role="alert">
      {{ error || 'Sync status is unavailable.' }}
    </p>
    <div class="dialog-actions">
      <button type="button" @click="retryStatus">Try again</button>
    </div>
  </template>
  <template v-else-if="mode">
    <PrefSyncSetup
      :mode="mode"
      :recovery-code="recoveryCode"
      :busy="sync.busy.value"
      :error="error"
      @confirm="
        (group) =>
          complete(
            () => sync.confirm(group),
            'The last group does not match. Try again.',
          )
      "
      @join="
        (code) =>
          complete(
            () => sync.join(code),
            'The recovery code is invalid or could not be used. Check it and try again.',
          )
      "
      @resume="complete(sync.resume, 'Could not resume sync. Try again.')"
      @cancel="cancel"
      @copy="copy"
      @hide="recoveryCode = ''"
    />
  </template>
  <template v-else-if="sync.status.value.phase === 'off'">
    <p class="dialog-hint">
      Sync keeps your notes available on your other devices. Save the recovery
      code: without it and an active device, your cloud notes cannot be
      recovered.
    </p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <div v-if="!isMobile" class="dialog-actions">
      <button
        type="button"
        class="primary"
        :disabled="sync.busy.value"
        @click="start"
      >
        Turn on
      </button>
    </div>
  </template>
  <PrefSyncActive v-else @recover="start" />
</template>
