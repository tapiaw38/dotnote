<script setup lang="ts">
import { useSystemShortcuts } from '../../composables/useSystemShortcuts'
import { useSettings } from '../../composables/useSettings'
import { errorMessage } from '../../utils/errors'
import { onMounted, reactive, ref, watch } from 'vue'
import { usePreferences } from '../../composables/usePreferences'
import { useUiStore } from '../../stores/uiStore'
import type { ShortcutBinding, ShortcutContext } from '../../types/editor'

const ui = useUiStore()
const preferences = reactive(useSettings())
const { commit } = usePreferences()

const options: [string, string][] = [
  ['newNote', 'New note'],
  ['templates', 'New from template'],
  ['quick', 'Quick Open'],
  ['goToNotebook', 'Go to Notebook…'],
  ['settings', 'Preferences'],
  ['preview', 'Toggle preview'],
  ['split', 'Toggle split view'],
  ['sidebar', 'Toggle sidebar'],
  ['focus', 'Focus mode'],
  ['search', 'Search notes'],
  ['selectNextOccurrence', 'Select next occurrence'],
  ['selectAllOccurrences', 'Select all occurrences'],
  ['reviewProposals', 'Review agent proposals'],
]
const defaults: Record<string, ShortcutBinding> = {
  newNote: { context: 'global', keys: 'Ctrl+N' },
  templates: { context: 'global', keys: 'Ctrl+T' },
  quick: { context: 'global', keys: 'Ctrl+K' },
  goToNotebook: { context: 'global', keys: '' },
  settings: { context: 'global', keys: 'Ctrl+,' },
  preview: { context: 'global', keys: 'Ctrl+E' },
  split: { context: 'global', keys: 'Ctrl+P' },
  sidebar: { context: 'global', keys: 'Ctrl+/' },
  focus: { context: 'global', keys: 'Ctrl+Shift+D' },
  search: { context: 'global', keys: 'Ctrl+F' },
  selectNextOccurrence: { context: 'editor', keys: 'Ctrl+Shift+J' },
  selectAllOccurrences: { context: 'editor', keys: 'Ctrl+Shift+L' },
  reviewProposals: { context: 'global', keys: 'Ctrl+Shift+A' },
}
const contexts: { value: ShortcutContext; label: string }[] = [
  { value: 'global', label: 'Global' },
  { value: 'editor', label: 'Editor' },
  { value: 'noteList', label: 'Note list' },
]

const clone = (value: Record<string, ShortcutBinding>) =>
  Object.fromEntries(
    Object.entries(value).map(([id, binding]) => [id, { ...binding }]),
  )

const draft = reactive<Record<string, ShortcutBinding>>(
  clone({ ...defaults, ...preferences.shortcuts }),
)
watch(
  () => preferences.shortcuts,
  (value) => Object.assign(draft, clone(value)),
  { deep: true },
)

async function save(values: Record<string, ShortcutBinding>) {
  if (await commit({ shortcuts: clone(values) })) {
    ui.prefsMessage = 'Shortcuts saved.'
  } else {
    Object.assign(draft, clone(preferences.shortcuts))
  }
}

function reset() {
  void save(defaults)
}

const {
  status: systemStatus,
  load: loadSystem,
  register,
} = useSystemShortcuts()
const showHideAccel = ref('<Super><Shift>d')
const quickNoteAccel = ref('<Super><Shift>n')
const systemMessage = ref('')
async function saveSystem() {
  try {
    await register(showHideAccel.value, quickNoteAccel.value)
    systemMessage.value = systemStatus.value?.message ?? ''
  } catch (error) {
    systemMessage.value = errorMessage(error)
  }
}
onMounted(async () => {
  try {
    await loadSystem()
    if (systemStatus.value?.showHideAccel)
      showHideAccel.value = systemStatus.value.showHideAccel
    if (systemStatus.value?.quickNoteAccel)
      quickNoteAccel.value = systemStatus.value.quickNoteAccel
  } catch (error) {
    systemMessage.value = errorMessage(error)
  }
})
</script>

<template>
  <section>
    <h3>Keyboard shortcuts</h3>
    <p class="dialog-hint">
      Use Ctrl+letter, Ctrl+Shift+letter, Ctrl+/, or Ctrl+, and sequences
      separated by a space such as Ctrl+K P. Undo and formatting shortcuts
      remain unchanged. Bindings must be unique within each context. The
      occurrence, agent proposal and Go to Notebook commands can be left empty.
    </p>
    <div id="shortcutFields">
      <label v-for="[id, title] in options" :key="id" class="shortcut-field">
        <span>{{ title }}</span>
        <select v-model="draft[id].context" aria-label="`${title} context`">
          <option
            v-for="context in contexts"
            :key="context.value"
            :value="context.value"
          >
            {{ context.label }}
          </option>
        </select>
        <input v-model="draft[id].keys" maxlength="40" />
      </label>
    </div>
    <div class="dialog-actions">
      <button id="resetShortcuts" type="button" @click="reset">Reset</button>
      <button
        id="saveShortcuts"
        type="button"
        class="primary"
        @click="save(draft)"
      >
        Save shortcuts
      </button>
    </div>
    <hr class="ai-divider" />
    <h3>System-wide shortcuts</h3>
    <template v-if="systemStatus?.available">
      <p class="dialog-hint">{{ systemStatus.message }}</p>
      <label class="shortcut-field">
        <span>Show/hide window</span>
        <input id="systemShowHide" v-model="showHideAccel" maxlength="80" />
      </label>
      <label class="shortcut-field">
        <span>Quick note</span>
        <input id="systemQuickNote" v-model="quickNoteAccel" maxlength="80" />
      </label>
      <div class="dialog-actions">
        <button
          id="saveSystemShortcuts"
          type="button"
          class="primary"
          @click="saveSystem"
        >
          Register shortcuts
        </button>
      </div>
    </template>
    <template v-else>
      <p id="systemShortcutsUnavailable" class="dialog-hint">
        {{
          systemStatus?.message ||
          systemMessage ||
          'Checking desktop global shortcuts…'
        }}
      </p>
      <p class="dialog-hint">
        Bind these commands in your desktop settings or compositor:
      </p>
      <pre id="systemShowHideCommand" class="agent-command">{{
        systemStatus?.showHideCommand
      }}</pre>
      <pre id="systemQuickNoteCommand" class="agent-command">{{
        systemStatus?.quickNoteCommand
      }}</pre>
    </template>
    <p v-if="systemMessage" class="dialog-hint" role="status">
      {{ systemMessage }}
    </p>
  </section>
</template>
