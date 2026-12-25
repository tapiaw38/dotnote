<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useHttpApi } from '../../composables/useHttpApi'

const { state, busy, message, load, configure, regenerateToken, copyToken } =
  useHttpApi()

const enabled = ref(false)
const port = ref(19840)
const readOnly = ref(false)

watch(
  state,
  (next) => {
    if (!next) return
    enabled.value = next.enabled
    port.value = next.port
    readOnly.value = next.readOnly
  },
  { immediate: true },
)

const save = () =>
  configure({
    enabled: enabled.value,
    port: Number(port.value),
    readOnly: readOnly.value,
  })

onMounted(load)
</script>

<template>
  <section>
    <h3>Local HTTP API</h3>
    <p class="dialog-hint">
      Off by default. Listens only on 127.0.0.1 and requires a bearer token
      stored in the system keyring. Read-only mode rejects writes with 403.
    </p>
    <label class="preference-check">
      <input id="httpEnabled" v-model="enabled" type="checkbox" />
      <span>Enabled</span>
    </label>
    <label>
      Port number
      <input
        id="httpPort"
        v-model.number="port"
        type="number"
        min="1024"
        max="65535"
      />
    </label>
    <label class="preference-check">
      <input id="httpReadOnly" v-model="readOnly" type="checkbox" />
      <span>Read-only (reject POST/PATCH/DELETE with 403)</span>
    </label>
    <label>
      Bearer token
      <input
        id="httpToken"
        :value="state?.token ?? ''"
        type="text"
        readonly
        spellcheck="false"
      />
    </label>
    <div class="dialog-actions">
      <button
        id="copyHttpToken"
        type="button"
        :disabled="!state?.token"
        @click="copyToken"
      >
        Copy token
      </button>
      <button
        id="regenerateHttpToken"
        type="button"
        :disabled="busy"
        @click="regenerateToken"
      >
        Regenerate token
      </button>
      <button
        id="saveHttpApi"
        type="button"
        class="primary"
        :disabled="busy"
        @click="save"
      >
        {{ enabled ? 'Start / update server' : 'Stop server' }}
      </button>
    </div>
    <p id="httpApiMessage" class="dialog-hint" role="status">{{ message }}</p>
  </section>
</template>
