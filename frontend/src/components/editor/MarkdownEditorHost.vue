<script setup lang="ts">
import type { MarkdownEditorHostExpose } from './MarkdownEditorHost.types'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { ref, reactive } from 'vue'
import { usePasteAttachments } from '../../composables/useAttachments'
import { useMarkdownEditor } from '../../composables/useMarkdownEditor'
import ZoomViewer from '../common/ZoomViewer.vue'

const settings = reactive(useEditorSettings())
const host = ref<HTMLElement | null>(null)
const { focus, format, zoom } = useMarkdownEditor(host)
const { onPaste } = usePasteAttachments()

defineExpose<MarkdownEditorHostExpose>({ focus, format })
</script>

<template>
  <div
    id="body"
    ref="host"
    class="editor-host"
    :data-cursor-style="settings.settings.cursorStyle"
    style="--wails-drop-target: drop"
    :style="settings.hostStyle"
    @paste.capture="onPaste"
  ></div>
  <ZoomViewer
    v-if="zoom"
    kind="image"
    :src="zoom.src"
    :alt="zoom.alt"
    @close="zoom = null"
  />
</template>
