<script setup lang="ts">
import { useAi } from '../../composables/useAi'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import PrefAgentBridge from './PrefAgentBridge.vue'
import PrefPublishing from './PrefPublishing.vue'
import PrefLocalAPI from './PrefLocalAPI.vue'
import DnDropdown from '../common/DnDropdown.vue'

const ai = reactive(useAi())
const provider = ref('')
const form = reactive({
  name: '',
  url: '',
  auth: 'bearer',
  model: '',
  fastModel: '',
  key: '',
})

const current = computed(() =>
  ai.ai.providers.find((item) => item.id === provider.value),
)
const isCustom = computed(
  () => provider.value === '__new__' || current.value?.custom === true,
)
const hasProvider = computed(
  () => Boolean(current.value) || provider.value === '__new__',
)
const providerItems = computed(() => [
  ...ai.ai.providers.map((item) => ({ value: item.id, label: item.name })),
  { value: '__new__', label: 'Custom (OpenAI-compatible)…' },
])
const authItems = [
  { value: 'bearer', label: 'Bearer token' },
  { value: 'api-key', label: 'API key header (Azure)' },
]

function reset() {
  const item = current.value
  form.model = item?.model ?? ''
  form.fastModel = item?.fastModel ?? ''
  form.key = ''
  form.name = item?.custom ? item.name : ''
  form.url = item?.custom ? item.url : ''
  form.auth = item?.custom ? item.auth || 'bearer' : 'bearer'
}

function select(id: string) {
  provider.value = id
  ai.status = ''
  reset()
}

async function save() {
  const input = {
    provider: provider.value,
    name: isCustom.value ? form.name : '',
    url: isCustom.value ? form.url : '',
    auth: isCustom.value ? form.auth : '',
    model: form.model,
    fastModel: form.fastModel,
    key: form.key,
  }
  form.key = ''
  await ai.save(input)
  if (ai.ai.active) provider.value = ai.ai.active
  reset()
}

onMounted(async () => {
  await ai.load()
  provider.value =
    ai.ai.active || ai.ai.pending || ai.ai.providers[0]?.id || '__new__'
  reset()
})
onBeforeUnmount(() => (form.key = ''))
watch(
  () => ai.ai.active,
  () => undefined,
)
</script>

<template>
  <section>
    <h3>AI provider</h3>
    <p class="dialog-hint">
      Connect an API key for editing with Ctrl+Enter. This is separate from the
      MCP bridge below.
    </p>
    <div class="ai-provider-fields">
      <label>Provider</label>
      <DnDropdown
        variant="field"
        label="Provider"
        :value="provider"
        :items="providerItems"
        :display-label="
          providerItems.find((item) => item.value === provider)?.label ?? ''
        "
        @change="select"
      />
      <div v-if="isCustom" class="ai-custom-fields">
        <label>
          Name
          <input
            id="aiProviderName"
            v-model="form.name"
            maxlength="80"
            spellcheck="false"
            placeholder="e.g. Azure OpenAI"
          />
        </label>
        <label>
          Base URL
          <input
            id="aiProviderUrl"
            v-model="form.url"
            maxlength="512"
            spellcheck="false"
            placeholder="https://…/chat/completions"
          />
        </label>
        <label>Auth</label>
        <DnDropdown
          variant="field"
          label="Auth"
          :value="form.auth"
          :items="authItems"
          :display-label="
            authItems.find((item) => item.value === form.auth)?.label ?? ''
          "
          @change="form.auth = $event"
        />
      </div>
      <label>
        Model ID
        <input
          id="aiModel"
          v-model="form.model"
          maxlength="128"
          spellcheck="false"
          :disabled="!hasProvider || ai.busy"
        />
      </label>
      <label>
        Suggestion model ID
        <input
          id="aiFastModel"
          v-model="form.fastModel"
          maxlength="128"
          spellcheck="false"
          :disabled="!hasProvider || ai.busy"
        />
      </label>
      <label>
        API key
        <input
          id="aiKey"
          v-model="form.key"
          type="password"
          maxlength="512"
          autocomplete="off"
          spellcheck="false"
          :placeholder="
            current?.configured
              ? 'Saved in system keyring'
              : 'Enter your API key'
          "
          :disabled="!hasProvider || ai.busy"
        />
      </label>
    </div>
    <p id="aiActive" class="dialog-hint">
      {{
        ai.activeProvider
          ? `Active: ${ai.activeProvider.name}`
          : ai.ai.pending
            ? 'Imported from the previous app. Enter the API key to activate it.'
            : 'No AI provider active.'
      }}
    </p>
    <div class="dialog-actions">
      <button
        id="removeAiProvider"
        type="button"
        :disabled="ai.busy || !current?.configured"
        @click="ai.remove(provider).then(reset)"
      >
        Remove key
      </button>
      <button
        id="testAiProvider"
        type="button"
        :disabled="ai.busy || !current?.configured"
        @click="ai.test(provider)"
      >
        Test connection
      </button>
      <button
        id="saveAiProvider"
        type="button"
        class="primary"
        :disabled="ai.busy || !hasProvider"
        @click="save"
      >
        Save &amp; use
      </button>
    </div>
    <p id="aiProviderStatus" class="dialog-hint" role="status">
      {{ ai.status }}
    </p>
    <label class="preference-check">
      <input
        id="aiSuggestions"
        type="checkbox"
        :checked="ai.ai.suggestions"
        :disabled="ai.busy || !ai.ai.active"
        @change="ai.setSuggestions(($event.target as HTMLInputElement).checked)"
      />
      Next edit suggestions
    </label>
    <p class="dialog-hint">
      Off by default. When enabled, pausing while typing sends the cursor line
      and up to 4 KiB of context from the active note (title, heading and nearby
      text) to the active AI provider. Other notes are not included unless you
      turn on the option below. Press Tab to accept or Escape to dismiss.
      Provider usage charges may apply.
    </p>
    <label class="preference-check">
      <input
        id="aiLinkedContext"
        type="checkbox"
        :checked="ai.ai.linkedContext"
        :disabled="ai.busy || !ai.suggestionsOn"
        @change="
          ai.setLinkedContext(($event.target as HTMLInputElement).checked)
        "
      />
      Use linked notes as context
    </label>
    <p class="dialog-hint">
      Off by default. When enabled, suggestions also send excerpts of other
      notes to the active AI provider: the titles and first lines of up to 3
      notes linked from or to the open one, at most 1 KiB of the 4 KiB. It turns
      off when you change the provider.
    </p>
    <hr class="ai-divider" />
    <PrefPublishing />
    <hr class="ai-divider" />
    <PrefLocalAPI />
    <hr class="ai-divider" />
    <PrefAgentBridge />
  </section>
</template>
