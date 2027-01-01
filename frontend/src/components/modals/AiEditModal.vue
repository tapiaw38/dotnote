<script setup lang="ts">
import { useAccount } from '../../composables/useAccount'
import { useAi } from '../../composables/useAi'
import AiAccountNotice from '../preferences/AiAccountNotice.vue'
import { useNoteList } from '../../composables/useNoteList'
import { computed, onMounted, ref, reactive } from 'vue'
import { getAiTarget, getEditorBridge } from '../../composables/useCommands'
import { useModalStore } from '../../stores/modalStore'
import { errorCode, errorMessage } from '../../utils/errors'
import ModalForm from './ModalForm.vue'

const ai = reactive(useAi())
const account = reactive(useAccount())
const library = reactive(useNoteList())
const modal = useModalStore()
const target = getAiTarget()
const provider = computed(() => ai.activeProvider)
const needsAccount = computed(
  () =>
    (provider.value?.id === 'dotnote' || provider.value?.auth === 'account') &&
    !account.session.signedIn,
)
onMounted(() => account.load())

const presets: [string, string][] = [
  ['Fix grammar', 'Fix spelling and grammar without changing the meaning.'],
  ['Make concise', 'Make this more concise without losing essential details.'],
  ['Summarize', 'Summarize the key points in a short Markdown paragraph.'],
  ['Make a list', 'Reformat this as a clear Markdown bullet list.'],
  [
    'Mermaid diagram',
    'Create a Mermaid diagram that represents the selected text. Start with a ```mermaid fence, then the diagram, then close the fence with ```. Use plain Mermaid syntax without custom styles or themes.',
  ],
  [
    'Convert to table',
    'Convert the selected text into a Markdown table, inferring sensible column headers from its content.',
  ],
  [
    'Task list',
    'Rewrite the selected text as a Markdown task list using "- [ ] " items.',
  ],
  [
    'Add headings',
    'Reorganize the selected text into a clear structure with appropriate Markdown headings.',
  ],
  [
    'Improve writing',
    'Improve the clarity, flow and word choice of the selected text while preserving its meaning, tone and Markdown formatting.',
  ],
  [
    'Reformat',
    'Reformat the selected text into clean, consistent Markdown without changing its wording or meaning.',
  ],
]

const instruction = ref('')
const status = ref('')
const usageLimited = ref(false)
const result = ref('')
const pending = ref(false)
const tooLong = (target?.text?.length ?? 0) > 16000

async function generate() {
  if (pending.value || !provider.value || !target) return
  if (!instruction.value.trim()) {
    status.value = 'Enter an instruction first.'
    return
  }
  pending.value = true
  result.value = ''
  usageLimited.value = false
  status.value = `Waiting for ${provider.value.name}…`
  try {
    result.value = await ai.rewrite(
      provider.value.id,
      instruction.value,
      target.text ?? '',
    )
    status.value = 'Review the result before applying it.'
  } catch (error) {
    status.value = errorMessage(error)
    usageLimited.value =
      errorCode(error) === 'ai:usage:forbidden' ||
      errorCode(error) === 'ai:free-usage:forbidden'
  } finally {
    pending.value = false
  }
}

function accept() {
  if (
    !result.value ||
    !target ||
    library.noteId !== target.id ||
    !getEditorBridge()?.applyRange(target, result.value)
  ) {
    status.value = 'The note changed. Reopen the assistant and try again.'
    return
  }
  modal.close()
  getEditorBridge()?.focus()
}

function openSettings() {
  modal.open({ kind: 'preferences', tab: 'integrations' })
}
</script>

<template>
  <ModalForm
    icon="square-pen"
    title="Edit with AI"
    :form="false"
    @close="modal.close()"
  >
    <template v-if="!provider">
      <p class="dialog-hint">
        Connect an AI provider before using the assistant.
      </p>
      <button type="button" class="primary" @click="openSettings">
        Open AI settings
      </button>
    </template>
    <p v-else-if="tooLong" class="dialog-hint">
      Select at most 16,000 characters and try again.
    </p>
    <AiAccountNotice v-else-if="needsAccount" />
    <template v-else>
      <p class="dialog-hint">{{ provider.name }} · {{ provider.model }}</p>
      <p class="dialog-hint">
        {{
          target?.text
            ? 'Only your selected text and instruction will be sent to this provider.'
            : 'Only your instruction will be sent. The result will be inserted at the cursor if you approve it.'
        }}
      </p>
      <textarea
        id="aiInstruction"
        v-model="instruction"
        maxlength="1500"
        placeholder="What should the assistant write or change?"
        aria-label="AI instruction"
        data-autofocus
        @keydown.ctrl.enter.prevent="generate"
      ></textarea>
      <div class="ai-presets" aria-label="Prompt presets">
        <button
          v-for="[label, prompt] in presets"
          :key="label"
          type="button"
          @click="instruction = prompt"
        >
          {{ label }}
        </button>
      </div>
      <p class="dialog-hint" role="status">{{ status }}</p>
      <button
        v-if="usageLimited"
        type="button"
        class="primary"
        @click="openSettings"
      >
        Change provider
      </button>
      <pre v-if="result" class="ai-result">{{ result }}</pre>
      <div class="workspace-row">
        <div></div>
        <div class="workspace-actions">
          <button
            type="button"
            class="primary"
            :disabled="pending"
            @click="generate"
          >
            Generate
          </button>
          <button v-if="result" type="button" class="primary" @click="accept">
            {{ target?.text ? 'Replace selection' : 'Insert at cursor' }}
          </button>
        </div>
      </div>
    </template>
  </ModalForm>
</template>
