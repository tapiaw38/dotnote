<script setup lang="ts">
import '../styles/probe.css'
import { reactive, ref } from 'vue'
import PlatformProbe from './PlatformProbe.vue'
import { useDesktop } from '../composables/useDesktop'

const desktop = useDesktop()
const { minimize, toggleMaximize, quit } = desktop
const store = reactive(desktop)
const pastedImage = ref('')

function onPaste(event: ClipboardEvent) {
  const image = [...(event.clipboardData?.items ?? [])].find((item) =>
    item.type.startsWith('image/'),
  )
  const file = image?.getAsFile()
  if (!file) return
  const reader = new FileReader()
  reader.addEventListener('load', () => {
    pastedImage.value = typeof reader.result === 'string' ? reader.result : ''
  })
  reader.readAsDataURL(file)
}
</script>

<template>
  <main class="app-shell">
    <header class="titlebar" aria-label="Dotnote window controls">
      <div class="titlebar-drag" style="--wails-draggable: drag">
        <img class="app-icon" src="../assets/icons/dotnote-orbit.svg" alt="" />
        <strong>Dotnote</strong>
        <span class="profile-path">{{ store.profilePath }}</span>
      </div>
      <div class="window-controls">
        <button
          type="button"
          aria-label="Minimize"
          title="Minimize"
          @click="minimize"
        >
          −
        </button>
        <button
          type="button"
          :aria-label="store.maximized ? 'Restore' : 'Maximize'"
          :title="store.maximized ? 'Restore' : 'Maximize'"
          @click="toggleMaximize"
        >
          □
        </button>
        <button
          type="button"
          class="close"
          aria-label="Close"
          title="Close"
          @click="quit"
        >
          ×
        </button>
      </div>
    </header>
    <PlatformProbe
      :dropped-paths="store.droppedPaths"
      :pasted-image="pastedImage"
      @paste="onPaste"
    />
  </main>
</template>
