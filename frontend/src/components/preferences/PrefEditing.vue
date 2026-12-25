<script setup lang="ts">
import { computed } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import { usePreferences } from '../../composables/usePreferences'
import { parseVimMappings } from '../../editor/vimMappings'
import DnDropdown from '../common/DnDropdown.vue'
import type { WrapMode } from '../../types/editor'

const ui = useUiStore()
const { editor, commit } = usePreferences()
const mappingErrors = computed(
  () => parseVimMappings(editor.settings.vimMappings).errors,
)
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

const clamp = (value: number, min: number, max: number, fallback: number) =>
  Number.isFinite(value) ? Math.max(min, Math.min(max, value)) : fallback

function toggle(
  key:
    | 'wrap'
    | 'highlightActiveLine'
    | 'statusBars'
    | 'spellcheck'
    | 'inlineImageWidgets'
    | 'vimMode'
    | 'vimRelativeLineNumbers'
    | 'vimSystemClipboard',
  event: Event,
) {
  void commit({ [key]: (event.target as HTMLInputElement).checked })
}

function number(
  key: 'fontSize' | 'lineHeight' | 'cursorScrollMargin',
  event: Event,
  min: number,
  max: number,
  fallback: number,
) {
  const input = event.target as HTMLInputElement
  const value = clamp(input.valueAsNumber, min, max, fallback)
  if (key === 'cursorScrollMargin') {
    const margin = Math.round(value)
    input.value = String(margin)
    void commit({ cursorScrollMargin: margin })
  } else {
    void commit({ [key]: value })
  }
}

async function compact() {
  editor.setLineNumbers(false)
  if (await commit({ highlightActiveLine: false, statusBars: false })) {
    ui.prefsMessage = 'Compact editor applied.'
  }
}
</script>

<template>
  <section>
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
          :display-label="
            editor.settings.cursorStyle === 'bar' ? 'Bar' : 'Block'
          "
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
                ($event.target as HTMLInputElement).value
                  .trim()
                  .toLowerCase() || 'normal',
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
  </section>
</template>
