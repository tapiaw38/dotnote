<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useCodeLinks } from '../../composables/useCodeLinks'
import type { CodeEditorSettings } from '../../types/codeLinks'

const { options, loadEditor, setEditor } = useCodeLinks()
const draftEditor = ref('')

onMounted(() => void loadEditor())

function save(patch: Partial<CodeEditorSettings>) {
  void setEditor({ ...options.value.settings, ...patch })
}

function chooseEditor(event: Event) {
  const editor = (event.target as HTMLSelectElement).value
  draftEditor.value =
    editor === 'custom' ||
    (editor === 'nvim' && !options.value.settings.terminal)
      ? editor
      : ''
  if (!draftEditor.value) save({ editor })
}

async function updateTerminal(event: Event) {
  await setEditor({
    ...options.value.settings,
    editor: draftEditor.value || options.value.settings.editor,
    terminal: (event.target as HTMLSelectElement).value,
  })
  draftEditor.value = ''
}

function updateCommand(event: Event) {
  void setEditor({
    ...options.value.settings,
    editor: draftEditor.value || options.value.settings.editor,
    command: (event.target as HTMLInputElement).value,
  })
}
</script>

<template>
  <div class="preference-section">
    <h3>Code Links</h3>
    <div class="preference-row">
      <div>
        <label for="codeLinkEditor">Editor</label>
        <p>Choose the editor used when opening code links from notes.</p>
      </div>
      <select
        id="codeLinkEditor"
        :value="draftEditor || options.settings.editor"
        @change="chooseEditor"
      >
        <option value="">Choose an editor</option>
        <option v-for="editor in options.editors" :key="editor" :value="editor">
          {{ editor }}
        </option>
        <option value="custom">Custom command</option>
      </select>
    </div>
    <div
      v-if="draftEditor === 'custom' || options.settings.editor === 'custom'"
      class="preference-row preference-row-wide"
    >
      <div>
        <label for="codeLinkCommand">Command</label>
        <p>
          Use {file} and {line}. Arguments are passed directly, without a shell.
        </p>
      </div>
      <input
        id="codeLinkCommand"
        type="text"
        autocomplete="off"
        spellcheck="false"
        :value="options.settings.command"
        @change="updateCommand"
        @keydown.enter="($event.target as HTMLInputElement).blur()"
      />
    </div>
    <div
      v-if="draftEditor === 'nvim' || options.settings.editor === 'nvim'"
      class="preference-row"
    >
      <div>
        <label for="codeLinkTerminal">Terminal</label>
        <p>Open Neovim in a new terminal window.</p>
      </div>
      <select
        id="codeLinkTerminal"
        :value="options.settings.terminal"
        @change="updateTerminal"
      >
        <option value="">Choose a terminal</option>
        <option
          v-for="terminal in options.terminals"
          :key="terminal"
          :value="terminal"
        >
          {{ terminal }}
        </option>
      </select>
    </div>
  </div>
</template>
