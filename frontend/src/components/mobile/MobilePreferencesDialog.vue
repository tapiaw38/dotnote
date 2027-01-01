<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { usePlatform } from '../../composables/usePlatform'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import UiIcon from '../common/UiIcon.vue'
import PrefAiProvider from '../preferences/PrefAiProvider.vue'
import PrefEditingInterface from '../preferences/PrefEditingInterface.vue'
import PrefEditingMarkdown from '../preferences/PrefEditingMarkdown.vue'
import PrefEditingText from '../preferences/PrefEditingText.vue'
import PrefNotes from '../preferences/PrefNotes.vue'
import PrefPreview from '../preferences/PrefPreview.vue'
import PrefProfile from '../preferences/PrefProfile.vue'
import PrefSync from '../preferences/PrefSync.vue'
import MobilePreferencesHome from './MobilePreferencesHome.vue'
import MobileThemes from './MobileThemes.vue'
import type { MobilePreferencesDialogProps } from './MobilePreferencesDialog.types'

const props = defineProps<MobilePreferencesDialogProps>()
const modal = useModalStore()
const ui = useUiStore()
const { has } = usePlatform()
const dialog = ref<HTMLDialogElement | null>(null)
const current = ref('')
const sections = computed(() =>
  [
    { id: 'appearance', label: 'Themes', icon: 'palette', available: true },
    {
      id: 'editor',
      label: 'Editing',
      icon: 'pencil',
      available: has('SettingsAPI'),
    },
    {
      id: 'preview',
      label: 'Markdown',
      icon: 'eye',
      available: has('SettingsAPI'),
    },
    {
      id: 'notes',
      label: 'Notes',
      icon: 'file-text',
      available: has('LibraryAPI'),
    },
    {
      id: 'integrations',
      label: 'AI',
      icon: 'sparkles',
      available: has('AIAPI'),
    },
    {
      id: 'profile',
      label: 'Profile',
      icon: 'circle-user-round',
      available: has('AccountAPI'),
    },
    {
      id: 'sync',
      label: 'Sync',
      icon: 'refresh-cw',
      available: has('CloudSyncAPI'),
    },
  ].filter((section) => section.available),
)
const title = computed(
  () =>
    sections.value.find((section) => section.id === current.value)?.label ??
    'Preferences',
)

function show(tab: string) {
  if (!sections.value.some((section) => section.id === tab)) return
  current.value = tab
  ui.prefsMessage = ''
  dialog.value?.querySelector('.preference-content')?.scrollTo(0, 0)
}
function back() {
  current.value = ''
  ui.prefsMessage = ''
}
watch(
  () => props.tab,
  (tab) => {
    if (tab) show(tab)
    else back()
  },
)
onMounted(() => {
  ui.prefsMessage = ''
  if (props.tab) show(props.tab)
  dialog.value?.showModal()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="settingsDialog"
      ref="dialog"
      class="mobile-preferences"
      aria-labelledby="settingsTitle"
      @cancel.prevent="current ? back() : modal.close()"
    >
      <div class="workspace-head">
        <button
          v-if="current"
          type="button"
          class="icon-button mobile-preferences-back"
          aria-label="Back to preferences"
          @click="back"
        >
          <UiIcon name="chevron-left" />
        </button>
        <button
          v-else
          id="closeSettings"
          type="button"
          class="icon-button"
          aria-label="Close preferences"
          @click="modal.close()"
        >
          <UiIcon name="x" />
        </button>
        <h2 id="settingsTitle">{{ title }}</h2>
        <button
          v-if="current"
          id="closeSettings"
          type="button"
          class="icon-button"
          aria-label="Close preferences"
          @click="modal.close()"
        >
          ×
        </button>
      </div>
      <MobilePreferencesHome v-if="!current" @select="show" />
      <div v-else class="preference-content" :data-section="current">
        <MobileThemes v-if="current === 'appearance'" />
        <section v-else-if="current === 'editor'">
          <PrefEditingInterface /><PrefEditingMarkdown /><PrefEditingText />
        </section>
        <PrefPreview v-else-if="current === 'preview'" />
        <PrefNotes v-else-if="current === 'notes'" />
        <PrefAiProvider v-else-if="current === 'integrations'" />
        <PrefProfile v-else-if="current === 'profile'" />
        <PrefSync v-else-if="current === 'sync'" />
        <p
          v-if="current !== 'profile'"
          id="themeMessage"
          class="dialog-hint"
          role="status"
        >
          {{ ui.prefsMessage }}
        </p>
      </div>
    </dialog>
  </Teleport>
</template>
