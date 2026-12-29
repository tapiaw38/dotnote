<script setup lang="ts">
import { usePreferences } from '../../composables/usePreferences'
import { usePreferenceInputs } from '../../composables/usePreferenceInputs'

const { editor, commit } = usePreferences()
const { number } = usePreferenceInputs(commit)
</script>

<template>
  <div class="preference-section">
    <h3>Text Appearance</h3>
    <div class="preference-row">
      <div>
        <label for="editorFontSize">Font Size</label>
        <p id="editorSizeHint">Height in pixels of editor text.</p>
      </div>
      <input
        id="editorFontSize"
        type="number"
        min="11"
        max="24"
        :value="editor.settings.fontSize"
        @change="number('fontSize', $event, 11, 24, 13)"
      />
    </div>
    <div class="preference-row preference-row-wide">
      <div>
        <label for="editorFontFamily">Font Family</label>
        <p id="editorFamilyHint">
          Enter font names in order, separated by commas. Clear the field to
          restore the default.
        </p>
      </div>
      <input
        id="editorFontFamily"
        type="text"
        maxlength="256"
        spellcheck="false"
        autocomplete="off"
        :value="editor.settings.fontFamily"
        @change="
          commit({ fontFamily: ($event.target as HTMLInputElement).value })
        "
        @keydown.enter="($event.target as HTMLInputElement).blur()"
      />
    </div>
    <div class="preference-row">
      <div>
        <label for="editorFontWeight">Font Weight</label>
        <p id="editorWeightHint">Normal, bold, or a weight from 1 to 1000.</p>
      </div>
      <input
        id="editorFontWeight"
        type="text"
        maxlength="6"
        spellcheck="false"
        :value="editor.settings.fontWeight"
        @change="
          commit({
            fontWeight:
              ($event.target as HTMLInputElement).value.trim().toLowerCase() ||
              'normal',
          })
        "
      />
    </div>
    <div class="preference-row">
      <div>
        <label for="editorLineHeight">Line Height</label>
        <p id="editorHeightHint">
          Height of a line as a multiplier of font size.
        </p>
      </div>
      <input
        id="editorLineHeight"
        type="number"
        min="0.8"
        max="3"
        step="0.1"
        :value="editor.settings.lineHeight"
        @change="number('lineHeight', $event, 0.8, 3, 1.5)"
      />
    </div>
  </div>
</template>
