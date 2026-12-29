<script setup lang="ts">
import type {
  EditorToolbarEmits,
  EditorToolbarExpose,
} from './EditorToolbar.types'
import { useNoteList } from '../../composables/useNoteList'
import { useAgent } from '../../composables/useAgent'
import { useCommands } from '../../composables/useCommands'
import { reactive, ref } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import type { EditorView } from '../../types/layout'
import AppMenuButton from '../common/AppMenuButton.vue'
import UiIcon from '../common/UiIcon.vue'
import WindowControls from './WindowControls.vue'

const emit = defineEmits<EditorToolbarEmits>()
const store = reactive(useNoteList())
const ui = useUiStore()
const agent = reactive(useAgent())
const { run } = useCommands()
const toolsButton = ref<HTMLButtonElement | null>(null)
const views: { id: EditorView; label: string; title: string; icon: string }[] =
  [
    {
      id: 'edit',
      label: 'Edit',
      title: 'Toggle preview (Ctrl+E)',
      icon: 'pencil',
    },
    {
      id: 'split',
      label: 'Split view',
      title: 'Toggle split view (Ctrl+P)',
      icon: 'chrome-split',
    },
    {
      id: 'preview',
      label: 'Preview',
      title: 'Toggle preview (Ctrl+E)',
      icon: 'eye',
    },
  ]

defineExpose<EditorToolbarExpose>({ toolsButton })
</script>

<template>
  <div class="editor-toolbar title-drag">
    <div class="note-toolbar">
      <div class="toolbar-nav">
        <AppMenuButton v-if="ui.focus" button-id="openAppMenuFromEditor" />
        <button
          id="toggleFocus"
          class="icon-button"
          :title="
            ui.focus
              ? 'Exit focus mode (Ctrl+Shift+D)'
              : 'Focus mode (Ctrl+Shift+D)'
          "
          aria-label="Focus mode"
          :aria-pressed="ui.focus"
          @click="ui.toggleFocus()"
        >
          <UiIcon :name="ui.focus ? 'chrome-unfocus' : 'chrome-focus'" />
        </button>
        <button
          id="backNote"
          class="icon-button"
          title="Previous note (Alt+Left)"
          aria-label="Previous note"
          :disabled="store.trailStepIndex(-1) < 0"
          @click="store.stepNote(-1)"
        >
          <UiIcon name="chrome-back" />
        </button>
        <button
          id="forwardNote"
          class="icon-button"
          title="Next note (Alt+Right)"
          aria-label="Next note"
          :disabled="store.trailStepIndex(1) < 0"
          @click="store.stepNote(1)"
        >
          <UiIcon name="chrome-forward" />
        </button>
        <button
          id="settingsCompact"
          class="icon-button"
          @click="run('settings')"
          title="Settings"
          aria-label="Settings"
        >
          <UiIcon name="settings" />
        </button>
      </div>
      <div class="view-switch" aria-label="Editor view">
        <button
          v-for="view in views"
          :key="view.id"
          :class="{ selected: ui.view === view.id }"
          :aria-label="view.label"
          :title="view.title"
          @click="emit('view', view.id)"
        >
          <UiIcon :name="view.icon" />
        </button>
      </div>
      <div class="toolbar-actions">
        <button
          v-if="agent.agent.pending.length && !agent.panelInView"
          id="openPendingProposals"
          type="button"
          class="icon-button pending-proposals"
          :title="agent.reviewLabel"
          :aria-label="agent.reviewLabel"
          @click="run('reviewProposals')"
        >
          <UiIcon name="agent" />
          <span aria-hidden="true">{{ agent.agent.pending.length }}</span>
        </button>
        <button
          id="openNoteTools"
          ref="toolsButton"
          class="icon-button"
          aria-haspopup="menu"
          :aria-expanded="ui.toolsOpen"
          @click="ui.toolsOpen = !ui.toolsOpen"
          title="Note tools"
          aria-label="Note tools"
        >
          <UiIcon name="chrome-overflow" />
        </button>
      </div>
    </div>
    <WindowControls />
  </div>
</template>
