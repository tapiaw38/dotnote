<script setup lang="ts">
import { useWindowControls } from '../../composables/useWindowControls'

const { maximized, minimize, toggleMaximize, close } = useWindowControls()
</script>

<template>
  <div class="window-controls" role="group" aria-label="Window controls">
    <button
      id="windowMin"
      title="Minimize"
      aria-label="Minimize"
      @click="minimize"
    >
      <span class="window-glyph minimize" aria-hidden="true"></span>
    </button>
    <button
      id="windowMax"
      :class="{ 'is-maximized': maximized }"
      :title="maximized ? 'Restore window' : 'Maximize'"
      :aria-label="maximized ? 'Restore window' : 'Maximize'"
      @click="toggleMaximize"
    >
      <span class="window-glyph maximize" aria-hidden="true"></span>
    </button>
    <button id="windowClose" title="Close" aria-label="Close" @click="close">
      <span class="window-glyph close" aria-hidden="true"></span>
    </button>
  </div>
</template>
