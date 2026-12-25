<script setup lang="ts">
import type {
  PlatformProbeEmits,
  PlatformProbeProps,
} from './PlatformProbe.types'

defineProps<PlatformProbeProps>()
const emit = defineEmits<PlatformProbeEmits>()
</script>

<template>
  <section class="platform-probe">
    <header class="probe-heading">
      <div>
        <p class="eyebrow">Desktop runtime · WebKitGTK</p>
        <h1>Platform compatibility probe</h1>
        <p class="subheading">
          Temporary verification surface for Wails and WebKitGTK.
        </p>
      </div>
      <img
        class="orbit-mark"
        src="../assets/icons/dotnote-orbit.svg"
        alt="Dotnote Orbit"
      />
    </header>

    <div class="probe-grid">
      <section class="probe-card">
        <h2>Clipboard and IME</h2>
        <label for="ime-input">Type accents and paste text or an image</label>
        <textarea
          id="ime-input"
          autocomplete="off"
          spellcheck="false"
          placeholder="Type á, é, í, ó, ú, ñ, 日本語… then paste"
          @paste="emit('paste', $event)"
        />
        <div v-if="pastedImage" class="image-result">
          <span>Pasted clipboard image</span>
          <img :src="pastedImage" alt="Image pasted from the clipboard" />
        </div>
      </section>

      <section class="probe-card drop-target" style="--wails-drop-target: drop">
        <h2>Native file drop</h2>
        <p>Drop a file from the desktop onto this marked area.</p>
        <p class="drop-status">
          {{
            droppedPaths.length ? 'Drop received' : 'Waiting for a file drop'
          }}
        </p>
        <ul v-if="droppedPaths.length">
          <li v-for="path in droppedPaths" :key="path">{{ path }}</li>
        </ul>
      </section>

      <section class="probe-card backdrop-test">
        <h2>Backdrop filter</h2>
        <p>
          The translucent panel should blur and saturate the gradient behind it.
        </p>
      </section>

      <section class="probe-card menu-test">
        <h2>Native menu</h2>
        <p>
          Use the application menu in the window title row to inspect native
          menu rendering.
        </p>
        <p>Right-click this area to inspect WebKitGTK’s context menu.</p>
      </section>
    </div>
  </section>
</template>
