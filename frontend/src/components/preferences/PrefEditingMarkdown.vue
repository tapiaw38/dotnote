<script setup lang="ts">
import { computed } from 'vue'
import { usePreferences } from '../../composables/usePreferences'
import { usePreferenceInputs } from '../../composables/usePreferenceInputs'
import { parseVimMappings } from '../../editor/vimMappings'

const { editor, commit } = usePreferences()
const { toggle } = usePreferenceInputs(commit)
const mappingErrors = computed(
  () => parseVimMappings(editor.settings.vimMappings).errors,
)
</script>

<template>
  <div class="preference-section">
    <h3>Markdown</h3>
    <label class="preference-check">
      <input
        id="editorVimMode"
        type="checkbox"
        :checked="editor.settings.vimMode"
        @change="toggle('vimMode', $event)"
      />
      <span
        >Vim keybindings<small
          >Off by default. Enables normal, insert and visual modes in the
          editor.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorVimClipboard"
        type="checkbox"
        :checked="editor.settings.vimSystemClipboard"
        :disabled="!editor.settings.vimMode"
        @change="toggle('vimSystemClipboard', $event)"
      />
      <span
        >Use system clipboard<small
          >Sync Vim's unnamed register with the system clipboard.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorVimRelative"
        type="checkbox"
        :checked="editor.settings.vimRelativeLineNumbers"
        :disabled="!editor.settings.vimMode"
        @change="toggle('vimRelativeLineNumbers', $event)"
      />
      <span
        >Relative line numbers<small
          >With Vim mode on, show distance from the cursor line.</small
        ></span
      >
    </label>
    <label for="editorVimMappings">Vim mappings</label>
    <textarea
      id="editorVimMappings"
      maxlength="16384"
      :value="editor.settings.vimMappings"
      :disabled="!editor.settings.vimMode"
      :aria-invalid="mappingErrors.length > 0"
      @change="
        commit({ vimMappings: ($event.target as HTMLTextAreaElement).value })
      "
    ></textarea>
    <small v-if="mappingErrors.length"
      >Invalid lines: {{ mappingErrors.join(', ') }}</small
    >
    <label class="preference-check">
      <input
        id="editorSpellcheck"
        type="checkbox"
        :checked="editor.settings.spellcheck"
        @change="toggle('spellcheck', $event)"
      />
      <span
        >Spellcheck<small
          >Enable spellcheck in the Markdown editor.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorInlineImages"
        type="checkbox"
        :checked="editor.settings.inlineImageWidgets"
        @change="toggle('inlineImageWidgets', $event)"
      />
      <span
        >Inline Images<small
          >Show attached images under their Markdown in the editor.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorTableToolbar"
        type="checkbox"
        :checked="!editor.settings.hideTableToolbar"
        @change="
          commit({
            hideTableToolbar: !($event.target as HTMLInputElement).checked,
          })
        "
      />
      <span
        >Table Toolbar<small
          >Show the editing buttons while the cursor is in a table.</small
        ></span
      >
    </label>
  </div>
</template>
