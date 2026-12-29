<script setup lang="ts">
import { usePreview } from '../../composables/usePreview'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { ref, reactive } from 'vue'
import { usePreviewFind } from '../../composables/usePreviewFind'
import { usePreviewNavigation } from '../../composables/usePreviewNavigation'
import { useNotePreview } from '../../composables/useNotePreview'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import { noteLinkText } from '../../utils/noteLinks'
import { copyMenu } from '../../editor/copyLink'
import ZoomViewer from '../common/ZoomViewer.vue'

const preview = usePreview()
const { holdLink } = preview
const settings = reactive(useEditorSettings())
const article = ref<HTMLElement | null>(null)
useNotePreview(article)

const library = reactive({ ...useLibrary(), ...useNoteList() })
const ui = useUiStore()

const zoom = ref<{
  kind: 'image' | 'diagram'
  src?: string
  alt?: string
  source?: string
} | null>(null)
const {
  findOpen,
  findQuery,
  findCount,
  findIndex,
  findInput,
  openFind,
  closeFind,
  stepFind,
  onFindKey,
} = usePreviewFind(article, () => settings.previewHtml, preview.createFind)
const { onPreviewKeydown, resetPreviewKeys, follow } = usePreviewNavigation({
  article,
  vimMode: () => settings.settings.vimMode,
  openFind,
  preview,
  library,
})

function zoomTarget(event: MouseEvent) {
  const target = event.target as Element | null
  const image = target?.closest('img')
  if (image && article.value?.contains(image)) {
    event.preventDefault()
    zoom.value = {
      kind: 'image',
      src: image.getAttribute('src') ?? '',
      alt: image.getAttribute('alt') ?? '',
    }
    return
  }
  const diagram = target?.closest<HTMLElement>('[data-mermaid-source]')
  if (diagram && article.value?.contains(diagram)) {
    event.preventDefault()
    zoom.value = {
      kind: 'diagram',
      source: diagram.dataset.mermaidSource ?? '',
    }
  }
}

function previewMenu(event: MouseEvent) {
  holdLink(event)
  const target = event.target as Element | null
  const heading = target?.closest('h1, h2, h3, h4, h5, h6')
  const slug =
    heading?.getAttribute('data-heading') ??
    heading?.id.replace(/^dn-heading-/, '')
  const note = library.selectedNote
  if (
    !heading ||
    !slug ||
    !note ||
    heading.closest('#preview') !== article.value
  )
    return
  event.preventDefault()
  copyMenu(
    event.clientX,
    event.clientY,
    'Copy link to heading',
    noteLinkText(note, { id: slug, text: heading.textContent?.trim() ?? '' }),
  )
}
</script>

<template>
  <div
    v-if="findOpen"
    class="preview-find-bar"
    role="search"
    aria-label="Find in preview"
  >
    <input
      id="previewFindInput"
      ref="findInput"
      v-model="findQuery"
      type="search"
      placeholder="Find in preview"
      aria-label="Find in preview"
      @keydown="onFindKey"
    />
    <span class="preview-find-count">{{
      findCount ? `${findIndex + 1}/${findCount}` : '0/0'
    }}</span>
    <button type="button" title="Previous match" @click="stepFind(-1)">
      ↑
    </button>
    <button type="button" title="Next match" @click="stepFind(1)">↓</button>
    <button type="button" title="Close" @click="closeFind">×</button>
  </div>
  <article
    id="preview"
    ref="article"
    class="markdown"
    tabindex="0"
    @click="follow"
    @auxclick="holdLink"
    @dragstart="holdLink"
    @contextmenu="previewMenu"
    @dblclick="zoomTarget"
    @keydown="onPreviewKeydown"
    @blur="resetPreviewKeys"
    :style="settings.previewStyle"
  ></article>
  <p v-if="settings.previewError" class="error" role="alert">
    {{ settings.previewError }}
  </p>
  <ZoomViewer
    v-if="zoom"
    :kind="zoom.kind"
    :src="zoom.src"
    :alt="zoom.alt"
    :source="zoom.source"
    @close="zoom = null"
  />
</template>
