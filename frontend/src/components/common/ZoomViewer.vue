<script setup lang="ts">
import type { ZoomViewerProps, ZoomViewerEmits } from './ZoomViewer.types'
import { diagnosticText } from '../../utils/errors'
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { diagramFrame, diagramService } from '../../preview/diagramService'

const props = defineProps<ZoomViewerProps>()
const emit = defineEmits<ZoomViewerEmits>()
const content = ref<HTMLElement | null>(null)
const diagram = ref<HTMLElement | null>(null)
const scale = ref(1)
const tx = ref(0)
const ty = ref(0)
let dragging = false
let startX = 0
let startY = 0
let originalX = 0
let originalY = 0

function reset() {
  scale.value = 1
  tx.value = 0
  ty.value = 0
}
function onWheel(event: WheelEvent) {
  event.preventDefault()
  const factor = event.deltaY < 0 ? 1.1 : 0.9
  scale.value = Math.max(0.25, Math.min(8, scale.value * factor))
}
function onPointerDown(event: PointerEvent) {
  dragging = true
  startX = event.clientX
  startY = event.clientY
  originalX = tx.value
  originalY = ty.value
  ;(event.currentTarget as Element).setPointerCapture?.(event.pointerId)
}
function onPointerMove(event: PointerEvent) {
  if (!dragging) return
  tx.value = originalX + event.clientX - startX
  ty.value = originalY + event.clientY - startY
}
function onPointerUp() {
  dragging = false
}
function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    emit('close')
  }
}

async function drawDiagram() {
  if (props.kind !== 'diagram' || !props.source) return
  const dark = getComputedStyle(document.documentElement).colorScheme === 'dark'
  try {
    const svg = await diagramService.renderSvg(props.source, dark)
    await nextTick()
    if (diagram.value) diagram.value.replaceChildren(diagramFrame(svg))
  } catch (error) {
    if (diagram.value) {
      diagram.value.textContent = `Diagram error: ${diagnosticText(error)}`
    }
  }
}

onMounted(() => {
  reset()
  document.addEventListener('keydown', onKey, true)
  void drawDiagram()
})
onBeforeUnmount(() => document.removeEventListener('keydown', onKey, true))
watch(
  () => props.source,
  () => {
    reset()
    void drawDiagram()
  },
)
</script>

<template>
  <div
    class="zoom-viewer"
    role="dialog"
    aria-modal="true"
    :aria-label="kind === 'image' ? 'Image viewer' : 'Diagram viewer'"
    @click.self="emit('close')"
  >
    <div class="zoom-viewer-toolbar">
      <span>{{ kind === 'image' ? 'Image' : 'Diagram' }}</span>
      <button type="button" @click="reset">Fit</button>
      <button type="button" @click="emit('close')">Close</button>
    </div>
    <div
      ref="content"
      class="zoom-viewer-content"
      @wheel="onWheel"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @pointercancel="onPointerUp"
      :style="{
        transform: `translate(${tx}px, ${ty}px) scale(${scale})`,
      }"
    >
      <img
        v-if="kind === 'image'"
        referrerpolicy="no-referrer"
        :src="src"
        :alt="alt || 'Image'"
        draggable="false"
      />
      <div v-else ref="diagram" class="zoom-viewer-diagram"></div>
    </div>
  </div>
</template>
