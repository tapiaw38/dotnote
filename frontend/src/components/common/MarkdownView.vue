<script setup lang="ts">
import { nextTick, onMounted, ref, watch } from 'vue'
import { useUiStore } from '../../stores/uiStore'
import { usePreview } from '../../composables/usePreview'
import { errorMessage } from '../../utils/errors'
import type { MarkdownViewProps } from './MarkdownView.types'

const { render: renderMarkdown, hydrate } = usePreview()
const props = defineProps<MarkdownViewProps>()
const ui = useUiStore()
const article = ref<HTMLElement | null>(null)
const failure = ref('')
let version = 0

async function render() {
  const current = ++version
  const element = article.value
  if (!element) return
  if (!props.source) {
    element.replaceChildren()
    return
  }
  try {
    const html = await renderMarkdown(props.source)
    if (current !== version) return
    failure.value = ''
    element.innerHTML = html
    await nextTick()
    await hydrate(element, () => current === version)
  } catch (error) {
    if (current === version) failure.value = errorMessage(error)
  }
}

function block(event: MouseEvent) {
  if ((event.target as Element).closest('a')) event.preventDefault()
}

onMounted(render)
watch(() => props.source, render)
watch(() => ui.theme, render)
</script>

<template>
  <article ref="article" class="markdown" @click="block"></article>
  <p v-if="!source && empty" class="dialog-hint">{{ empty }}</p>
  <p v-if="failure" class="error" role="alert">{{ failure }}</p>
</template>
