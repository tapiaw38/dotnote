<script setup lang="ts">
import { computed, onMounted, reactive } from 'vue'
import { useAccount } from '../../composables/useAccount'
import { usePlatform } from '../../composables/usePlatform'
import { useAiProviderForm } from '../../composables/useAiProviderForm'
import DnDropdown from '../common/DnDropdown.vue'
import AiAccountNotice from './AiAccountNotice.vue'
import PrefAiSuggestions from './PrefAiSuggestions.vue'

const {
  ai,
  provider,
  form,
  current,
  isCustom,
  hasProvider,
  providerItems,
  authItems,
  reset,
  select,
  save,
} = useAiProviderForm()
const account = reactive(useAccount())
const { isMobile } = usePlatform()
const needsAccount = computed(
  () => current.value?.id === 'dotnote' && !account.session.signedIn,
)
onMounted(() => account.load())
</script>

<template>
  <h3>AI provider</h3>
  <p class="dialog-hint">
    <template v-if="isMobile">Connect an API key for AI editing.</template>
    <template v-else
      >Connect an API key for editing with Ctrl+Enter. This is separate from the
      MCP bridge below.</template
    >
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
    <label v-if="current?.id !== 'dotnote'">
      Model ID
      <input
        id="aiModel"
        v-model="form.model"
        maxlength="128"
        spellcheck="false"
        :disabled="!hasProvider || ai.busy"
      />
    </label>
    <label v-if="current?.id !== 'dotnote'">
      Suggestion model ID
      <input
        id="aiFastModel"
        v-model="form.fastModel"
        maxlength="128"
        spellcheck="false"
        :disabled="!hasProvider || ai.busy"
      />
    </label>
    <AiAccountNotice v-if="needsAccount" />
    <label v-if="current?.auth !== 'account' && current?.id !== 'dotnote'">
      API key
      <input
        id="aiKey"
        v-model="form.key"
        type="password"
        maxlength="512"
        autocomplete="off"
        spellcheck="false"
        :placeholder="
          current?.configured ? 'Saved in system keyring' : 'Enter your API key'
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
      :disabled="ai.busy || !hasProvider || needsAccount"
      @click="save"
    >
      Save &amp; use
    </button>
  </div>
  <p id="aiProviderStatus" class="dialog-hint" role="status">
    {{ ai.status }}
  </p>
  <PrefAiSuggestions />
</template>
