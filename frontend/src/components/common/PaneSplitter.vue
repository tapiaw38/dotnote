<script setup lang="ts">
import type { PaneSplitterEmits, PaneSplitterProps } from './PaneSplitter.types'

defineProps<PaneSplitterProps>()
const emit = defineEmits<PaneSplitterEmits>()
</script>

<template>
  <div
    :id="id"
    role="separator"
    aria-orientation="vertical"
    tabindex="0"
    title="Drag or use arrows. Double-click to reset."
    :aria-label="label"
    :aria-valuemin="min"
    :aria-valuemax="max"
    :aria-valuenow="now"
    :aria-valuetext="`${now} pixels`"
    @pointerdown="emit('start', pane, $event)"
    @dblclick="emit('reset', pane)"
    @keydown="emit('key', pane, $event)"
  ></div>
</template>
