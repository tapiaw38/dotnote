<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { usePlatform } from '../../composables/usePlatform'
import { useUiStore } from '../../stores/uiStore'

const accountApi = reactive(useAccount())
const { isMobile } = usePlatform()
const ui = useUiStore()
const coreUrl = ref('')
const storageMessage = ref('')

const signedIn = computed(() => accountApi.session.signedIn)
const planName = computed(() => accountApi.account.plan?.name ?? 'No plan')
const entitlements = computed(() =>
  accountApi.account.entitlements.length
    ? accountApi.account.entitlements.join(', ')
    : 'None',
)
const storageLabel = computed(() => {
  const storage = accountApi.account.storage
  return `${formatBytes(storage.usedBytes)} of ${formatBytes(storage.quotaBytes)} used`
})
const aiLabel = computed(() => {
  const ai = accountApi.account.ai
  return `${formatUsd(ai.remainingMicroUsd)} remaining of ${formatUsd(ai.totalMicroUsd)}`
})
const profileError = computed(() => ui.prefsMessage || ui.error)
const defaultCoreUrl = 'https://api.dotnoteapp.com'
const customCoreUrl = computed(() => {
  const saved = accountApi.session.coreUrl.replace(/\/$/, '')
  return saved !== '' && saved !== defaultCoreUrl
})

function formatBytes(value: number) {
  if (value >= 1024 * 1024 * 1024)
    return `${(value / (1024 * 1024 * 1024)).toFixed(1)} GB`
  if (value >= 1024 * 1024) return `${(value / (1024 * 1024)).toFixed(1)} MB`
  return `${value} B`
}

function formatUsd(micro: number) {
  return `$${(micro / 1_000_000).toFixed(2)}`
}

async function saveCoreUrl() {
  storageMessage.value = ''
  try {
    await accountApi.saveEndpoints(coreUrl.value)
    coreUrl.value = accountApi.session.coreUrl
  } catch {
    return
  }
}

async function useDefaultCoreUrl() {
  storageMessage.value = ''
  try {
    await accountApi.saveEndpoints('')
    coreUrl.value = accountApi.session.coreUrl
  } catch {
    return
  }
}

async function signIn() {
  storageMessage.value = ''
  try {
    await accountApi.signIn()
  } catch {
    return
  }
}

async function cancelSignIn() {
  try {
    await accountApi.cancelSignIn()
  } catch {
    return
  }
}

async function checkStorage() {
  storageMessage.value = ''
  try {
    await accountApi.checkStorage()
    storageMessage.value = 'Cloud storage is ready.'
  } catch {
    return
  }
}

onMounted(async () => {
  ui.profileSurface = true
  try {
    await accountApi.load()
    coreUrl.value = accountApi.session.coreUrl
  } catch {
    coreUrl.value = accountApi.session.coreUrl
  }
})

onUnmounted(() => {
  ui.profileSurface = false
  if (accountApi.waiting) void accountApi.cancelSignIn()
})
</script>

<template>
  <h3>Profile</h3>
  <p class="dialog-hint">
    Sign in to Dotnote Cloud. Notes on
    {{ isMobile ? 'this device' : 'this computer' }} stay available when you are
    signed out. Cloud storage and Dotnote AI need this sign-in.
  </p>
  <p v-if="profileError" id="accountError" class="error" role="alert">
    {{ profileError }}
  </p>
  <template v-if="!signedIn && !accountApi.waiting">
    <div class="dialog-actions">
      <button
        id="accountSignIn"
        type="button"
        class="primary"
        :disabled="accountApi.busy"
        @click="signIn"
      >
        Sign in
      </button>
    </div>
  </template>
  <template v-else-if="accountApi.waiting">
    <p id="accountUserCode" class="dialog-hint">
      Approve this code in the browser: {{ accountApi.challenge?.userCode }}
    </p>
    <div class="dialog-actions">
      <button
        id="accountCancelSignIn"
        type="button"
        :disabled="accountApi.busy"
        @click="cancelSignIn"
      >
        Cancel
      </button>
    </div>
  </template>
  <template v-else>
    <p id="accountIdentity" class="dialog-hint">
      Signed in as
      {{ accountApi.account.user.name || accountApi.session.user.email }}
    </p>
    <p id="accountPlan" class="dialog-hint">Plan: {{ planName }}</p>
    <p id="accountEntitlements" class="dialog-hint">
      Rights: {{ entitlements }}
    </p>
    <p id="accountStorage" class="dialog-hint">Storage: {{ storageLabel }}</p>
    <p id="accountAiUsage" class="dialog-hint">Dotnote AI: {{ aiLabel }}</p>
    <div class="dialog-actions">
      <button id="accountCheckStorage" type="button" @click="checkStorage">
        Check cloud storage
      </button>
      <button
        id="accountSignOut"
        type="button"
        :disabled="accountApi.busy"
        @click="accountApi.signOut"
      >
        Sign out
      </button>
    </div>
    <p class="dialog-hint" role="status">{{ storageMessage }}</p>
  </template>
  <details id="accountAdvanced">
    <summary>Advanced</summary>
    <label>
      Dotnote Core URL
      <input id="accountCoreUrl" v-model="coreUrl" spellcheck="false" />
    </label>
    <p v-if="signedIn" id="accountCoreUrlNotice" class="dialog-hint">
      Changing the Core URL signs you out.
    </p>
    <div class="dialog-actions">
      <button id="saveAccountUrls" type="button" @click="saveCoreUrl">
        Save Core URL
      </button>
      <button
        v-if="customCoreUrl"
        id="useDefaultCoreUrl"
        type="button"
        @click="useDefaultCoreUrl"
      >
        Use default
      </button>
    </div>
  </details>
</template>
