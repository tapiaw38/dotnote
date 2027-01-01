<script setup lang="ts">
import type { PreferencesDialogProps } from './PreferencesDialog.types'
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import PrefBackup from '../preferences/PrefBackup.vue'
import PrefEditing from '../preferences/PrefEditing.vue'
import PrefIntegrations from '../preferences/PrefIntegrations.vue'
import PrefKeybindings from '../preferences/PrefKeybindings.vue'
import PrefLibrary from '../preferences/PrefLibrary.vue'
import PrefNotes from '../preferences/PrefNotes.vue'
import PrefProfile from '../preferences/PrefProfile.vue'
import PrefSync from '../preferences/PrefSync.vue'
import PrefPreview from '../preferences/PrefPreview.vue'
import PrefThemes from '../preferences/PrefThemes.vue'
import UiIcon from '../common/UiIcon.vue'

const props = defineProps<PreferencesDialogProps>()
const modal = useModalStore()
const ui = useUiStore()
const dialog = ref<HTMLDialogElement | null>(null)
const current = ref(props.tab ?? 'appearance')

const tabs = [
  ['appearance', 'Themes', 'palette'],
  ['editor', 'Editing', 'pencil'],
  ['preview', 'Preview', 'eye'],
  ['keyboard', 'Keybindings', 'keyboard'],
  ['notes', 'Notes', 'file-text'],
  ['library', 'Library', 'notebook'],
  ['integrations', 'Integrations', 'plug'],
  ['profile', 'Profile', 'settings'],
  ['sync', 'Sync', 'refresh-cw'],
  ['backup', 'Backup', 'download'],
] as const

watch(
  () => props.tab,
  (tab) => tab && show(tab),
)

function show(tab: string) {
  current.value = tab
  ui.prefsMessage = ''
  document.querySelector('.preference-content')?.scrollTo(0, 0)
}

onMounted(() => {
  ui.prefsMessage = ''
  dialog.value?.showModal()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="settingsDialog"
      ref="dialog"
      aria-labelledby="settingsTitle"
      @cancel.prevent="modal.close()"
    >
      <div class="workspace-head">
        <h2 id="settingsTitle">Preferences</h2>
        <button
          id="closeSettings"
          type="button"
          class="icon-button"
          aria-label="Close preferences"
          @click="modal.close()"
        >
          ×
        </button>
      </div>
      <div class="preferences-layout">
        <nav class="preference-nav" aria-label="Preference sections">
          <button
            v-for="[id, label, icon] in tabs"
            :key="id"
            type="button"
            :aria-pressed="current === id"
            @click="show(id)"
          >
            {{ label }} <UiIcon :name="icon" />
          </button>
        </nav>
        <div class="preference-content">
          <PrefThemes v-if="current === 'appearance'" />
          <PrefEditing v-else-if="current === 'editor'" />
          <PrefPreview v-else-if="current === 'preview'" />
          <PrefKeybindings v-else-if="current === 'keyboard'" />
          <PrefNotes v-else-if="current === 'notes'" />
          <PrefLibrary v-else-if="current === 'library'" />
          <PrefIntegrations v-else-if="current === 'integrations'" />
          <PrefProfile v-else-if="current === 'profile'" />
          <PrefSync v-else-if="current === 'sync'" />
          <PrefBackup v-else />
          <p
            v-if="current !== 'profile'"
            id="themeMessage"
            class="dialog-hint"
            role="status"
          >
            {{ ui.prefsMessage }}
          </p>
        </div>
      </div>
    </dialog>
  </Teleport>
</template>
