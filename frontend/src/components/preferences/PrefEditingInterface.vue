<script setup lang="ts">
import { useUiStore } from '../../stores/uiStore'
import { usePreferences } from '../../composables/usePreferences'
import { usePreferenceInputs } from '../../composables/usePreferenceInputs'
import DnDropdown from '../common/DnDropdown.vue'
import type { WrapMode } from '../../types/editor'

const ui = useUiStore()
const { editor, commit } = usePreferences()
const { toggle, number } = usePreferenceInputs(commit)
const cursorStyles = [
  { value: 'block', label: 'Block' },
  { value: 'bar', label: 'Bar' },
]
const wrapModes: { value: WrapMode; label: string }[] = [
  { value: 'off', label: 'Off' },
  { value: 'all', label: 'All lines' },
  { value: 'prose', label: 'Prose only' },
  { value: 'unwrap-at-cursor', label: 'Unwrap at cursor' },
]
function setWrapMode(value: string) {
  void commit({ wrapMode: value as WrapMode })
}

function setCursorStyle(value: string) {
  if (value === 'bar' || value === 'block') void commit({ cursorStyle: value })
}

async function compact() {
  editor.setLineNumbers(false)
  if (await commit({ highlightActiveLine: false, statusBars: false })) {
    ui.prefsMessage = 'Compact editor applied.'
  }
}
</script>

<template>
  <div class="preference-section">
    <h3>Interface</h3>
    <label class="preference-check">
      <input
        id="editorLineNumbers"
        type="checkbox"
        :checked="editor.lineNumbers"
        @change="
          editor.setLineNumbers(($event.target as HTMLInputElement).checked)
        "
      />
      <span
        >Line Numbers<small
          >Show line numbers next to the Markdown text.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorHighlightLine"
        type="checkbox"
        :checked="editor.settings.highlightActiveLine"
        @change="toggle('highlightActiveLine', $event)"
      />
      <span
        >Highlight Active Line<small
          >Highlight the line at the cursor.</small
        ></span
      >
    </label>
    <label class="preference-check">
      <input
        id="editorWrap"
        type="checkbox"
        :checked="editor.settings.wrap"
        @change="toggle('wrap', $event)"
      />
      <span
        >Line Wrapping<small>Wrap long lines to fit the editor.</small></span
      >
    </label>
    <div class="preference-row">
      <div>
        <label>Line Wrapping Mode</label>
        <p>
          Prose only unwraps tables and code blocks; Unwrap at cursor also
          unwraps the block containing the cursor.
        </p>
      </div>
      <DnDropdown
        id="editorWrapMode"
        variant="field"
        label="Line wrapping mode"
        :value="editor.settings.wrapMode"
        :items="wrapModes"
        :display-label="
          wrapModes.find((item) => item.value === editor.settings.wrapMode)
            ?.label ?? ''
        "
        @change="setWrapMode"
      />
    </div>
    <label class="preference-check">
      <input
        id="editorStatusBars"
        type="checkbox"
        :checked="editor.settings.statusBars"
        @change="toggle('statusBars', $event)"
      />
      <span
        >Status Bars<small
          >Show note counts and formatting buttons.</small
        ></span
      >
    </label>
    <div class="preference-row">
      <div>
        <label>Cursor Style</label>
        <p>Changes the shape of the cursor, not how typing works.</p>
      </div>
      <DnDropdown
        variant="field"
        label="Cursor Style"
        :value="editor.settings.cursorStyle"
        :items="cursorStyles"
        :display-label="editor.settings.cursorStyle === 'bar' ? 'Bar' : 'Block'"
        @change="setCursorStyle"
      />
    </div>
    <div class="preference-row">
      <div>
        <label for="editorCursorScrollMargin">Cursor Scroll Margin</label>
        <p id="editorCursorScrollMarginHint">
          Space in pixels to keep above and below the cursor while scrolling.
          Set to 0 to use normal scrolling.
        </p>
      </div>
      <input
        id="editorCursorScrollMargin"
        type="number"
        min="0"
        max="9999"
        step="1"
        aria-describedby="editorCursorScrollMarginHint"
        :value="editor.settings.cursorScrollMargin"
        @change="number('cursorScrollMargin', $event, 0, 9999, 0)"
      />
    </div>
    <div class="dialog-actions">
      <button id="editorCompactAppearance" type="button" @click="compact">
        Use compact editor
      </button>
    </div>
  </div>
</template>
