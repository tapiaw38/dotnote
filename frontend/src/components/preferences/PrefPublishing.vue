<script setup lang="ts">
import { usePublish } from '../../composables/usePublish'
import { errorMessage } from '../../utils/errors'
import { computed, onMounted, reactive, ref } from 'vue'

const publishing = reactive(usePublish())
const configured = computed(() => publishing.configured)
const token = ref('')
const message = ref('')
const busy = ref(false)

async function refresh() {
  try {
    await publishing.load()
  } catch (error) {
    message.value = errorMessage(error)
  }
}

async function connect() {
  if (!token.value.trim() || busy.value) return
  busy.value = true
  message.value = ''
  try {
    await publishing.connect(token.value)
    token.value = ''
    message.value = 'GitHub token stored in the system keyring.'
  } catch (error) {
    message.value = errorMessage(error)
  } finally {
    busy.value = false
  }
}

async function disconnect() {
  busy.value = true
  try {
    await publishing.disconnect()
    message.value = 'GitHub disconnected.'
  } catch (error) {
    message.value = errorMessage(error)
  } finally {
    busy.value = false
  }
}

onMounted(refresh)
</script>

<template>
  <section>
    <h3>Publishing (GitHub Gist)</h3>
    <p class="dialog-hint">
      Connect a GitHub token to publish a note as a secret Gist with rendered
      HTML. The token is kept only in the system keyring.
    </p>
    <label for="githubToken">GitHub token</label>
    <input
      id="githubToken"
      v-model="token"
      type="password"
      maxlength="512"
      autocomplete="off"
      spellcheck="false"
      :placeholder="configured ? 'Token connected' : 'ghp_…'"
      :disabled="busy || configured"
    />
    <div class="dialog-actions">
      <button
        v-if="configured"
        id="disconnectGithub"
        type="button"
        :disabled="busy"
        @click="disconnect"
      >
        Disconnect
      </button>
      <button
        v-else
        id="connectGithub"
        type="button"
        class="primary"
        :disabled="busy || !token.trim()"
        @click="connect"
      >
        Connect GitHub
      </button>
    </div>
    <p id="githubStatus" class="dialog-hint" role="status">{{ message }}</p>
  </section>
</template>
