<script setup lang="ts">
import { getEditorBridge, useCommands } from '../../composables/useCommands'
import type { BlockKind, FormatKind } from '../../editor/editor.types'
import UiIcon from '../common/UiIcon.vue'

const { run } = useCommands()
const table = '| Column | Column |\n| --- | --- |\n|  |  |'

const format = (kind: FormatKind) => () => getEditorBridge()?.format(kind)
const block = (kind: BlockKind) => () => getEditorBridge()?.block(kind)

const actions: { icon: string; label: string; act: () => unknown }[] = [
  { icon: 'undo-2', label: 'Undo', act: () => run('undo') },
  { icon: 'redo-2', label: 'Redo', act: () => run('redo') },
  { icon: 'bold', label: 'Bold', act: format('bold') },
  { icon: 'italic', label: 'Italic', act: format('italic') },
  {
    icon: 'strikethrough',
    label: 'Strikethrough',
    act: format('strikethrough'),
  },
  { icon: 'heading', label: 'Heading', act: block('heading') },
  { icon: 'list-checks', label: 'Task list', act: block('task') },
  { icon: 'list', label: 'Bullet list', act: block('bullet') },
  { icon: 'list-ordered', label: 'Numbered list', act: block('ordered') },
  { icon: 'indent-decrease', label: 'Outdent', act: block('outdent') },
  { icon: 'indent-increase', label: 'Indent', act: block('indent') },
  { icon: 'quote', label: 'Quote', act: block('quote') },
  { icon: 'link', label: 'Link', act: block('link') },
  { icon: 'image', label: 'Add photos', act: () => run('attachFiles') },
  { icon: 'code', label: 'Inline code', act: format('code') },
  { icon: 'square-code', label: 'Code block', act: block('fence') },
  {
    icon: 'table',
    label: 'Table',
    act: () => getEditorBridge()?.insertBlock(table),
  },
  {
    icon: 'minus',
    label: 'Horizontal rule',
    act: () => getEditorBridge()?.insertBlock('---'),
  },
]

function hideKeyboard() {
  if (document.activeElement instanceof HTMLElement)
    document.activeElement.blur()
}
</script>

<template>
  <div
    class="m-bar m-format"
    role="toolbar"
    aria-label="Markdown formatting"
    @mousedown.prevent
  >
    <button
      type="button"
      class="m-icon m-hide-keyboard"
      aria-label="Hide keyboard"
      @click="hideKeyboard"
    >
      <UiIcon name="chevron-down" />
    </button>
    <div class="m-format-scroll">
      <button
        v-for="action in actions"
        :key="action.icon"
        type="button"
        class="m-icon"
        :aria-label="action.label"
        @click="action.act"
      >
        <UiIcon :name="action.icon" />
      </button>
    </div>
  </div>
</template>
