<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import PrefSyncCompression from './PrefSyncCompression.vue'
import type {
  PrefSyncSetupEmits,
  PrefSyncSetupProps,
} from './PrefSyncSetup.types'

defineProps<PrefSyncSetupProps>()
const emit = defineEmits<PrefSyncSetupEmits>()
const input = ref('')
const inputElement = ref<HTMLInputElement | null>(null)
onMounted(() => inputElement.value?.focus())
onBeforeUnmount(() => {
  input.value = ''
})
</script>

<template>
  <div v-if="mode === 'new'">
    <p class="dialog-hint">
      Save this recovery code somewhere safe. Without it and an active device,
      your cloud notes cannot be recovered.
    </p>
    <p v-if="recoveryCode" class="sync-code" aria-label="Recovery code">
      {{ recoveryCode }}
    </p>
    <div v-if="recoveryCode" class="dialog-actions">
      <button type="button" @click="emit('copy')">Copy</button>
      <button type="button" @click="emit('hide')">Hide code</button>
    </div>
    <PrefSyncCompression />
    <form @submit.prevent="emit('confirm', input)">
      <label
        >Last group of the recovery code
        <input
          ref="inputElement"
          v-model="input"
          autocomplete="off"
          spellcheck="false"
          required
        />
      </label>
      <div class="dialog-actions">
        <button type="button" :disabled="busy" @click="emit('cancel')">
          Cancel
        </button>
        <button type="submit" class="primary" :disabled="busy || !input.trim()">
          Confirm and turn on
        </button>
      </div>
    </form>
  </div>
  <form v-else-if="mode === 'join'" @submit.prevent="emit('join', input)">
    <p class="dialog-hint">Enter the recovery code from another device.</p>
    <label
      >Recovery code
      <input
        ref="inputElement"
        v-model="input"
        autocomplete="off"
        spellcheck="false"
        required
      />
    </label>
    <div class="dialog-actions">
      <button type="button" :disabled="busy" @click="emit('cancel')">
        Cancel
      </button>
      <button type="submit" class="primary" :disabled="busy || !input.trim()">
        Join
      </button>
    </div>
  </form>
  <div v-else>
    <p class="dialog-hint">This device has the recovery key. Resume sync?</p>
    <div class="dialog-actions">
      <button type="button" :disabled="busy" @click="emit('cancel')">
        Cancel
      </button>
      <button
        type="button"
        class="primary"
        :disabled="busy"
        @click="emit('resume')"
      >
        Resume
      </button>
    </div>
  </div>
  <p v-if="error" class="error" role="alert">{{ error }}</p>
</template>

<style scoped>
.sync-code {
  padding: 0.75rem;
  overflow-wrap: anywhere;
  color: var(--ink);
  background: var(--list);
  border: 1px solid var(--line);
  border-radius: 0.4rem;
  user-select: all;
}
</style>
