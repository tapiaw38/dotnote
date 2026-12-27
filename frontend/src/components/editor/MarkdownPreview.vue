<script setup lang="ts">
import { usePreview } from '../../composables/usePreview'
import { saveAttachmentAs } from '../../composables/useAttachments'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { nextTick, onBeforeUnmount, ref, watch, reactive } from 'vue'
import { useNoteNavigation } from '../../composables/useNoteNavigation'
import { useNotePreview } from '../../composables/useNotePreview'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import { noteLinkText, parseNoteLink } from '../../utils/noteLinks'
import { copyMenu } from '../../editor/copyLink'
import ZoomViewer from '../common/ZoomViewer.vue'

const { createFind, holdLink, linkAt, opensOutside, openExternal } =
  usePreview()
const settings = reactive(useEditorSettings())
const article = ref<HTMLElement | null>(null)
useNotePreview(article)

const library = reactive({ ...useLibrary(), ...useNoteList() })
const ui = useUiStore()
const { revealHeading, revealLines } = useNoteNavigation()

const zoom = ref<{
  kind: 'image' | 'diagram'
  src?: string
  alt?: string
  source?: string
} | null>(null)
const findOpen = ref(false)
const findQuery = ref('')
const findCount = ref(0)
const findIndex = ref(-1)
const findInput = ref<HTMLInputElement | null>(null)
let finder: ReturnType<typeof createFind> | undefined

function ensureFinder() {
  if (!finder && article.value) finder = createFind(article.value)
  return finder
}
function rerunFind() {
  if (!findOpen.value || !finder) return
  findCount.value = finder.search(findQuery.value)
  findIndex.value = finder.current()
}
function openFind() {
  findOpen.value = true
  void nextTick(() => {
    findInput.value?.focus()
    findInput.value?.select()
  })
}
function closeFind() {
  findOpen.value = false
  finder?.clear()
  findCount.value = 0
  findIndex.value = -1
}
function stepFind(direction: 1 | -1) {
  const active = ensureFinder()
  if (!active) return
  findIndex.value = active.next(direction)
}
let previewG = false
function onPreviewKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'f') {
    event.preventDefault()
    event.stopPropagation()
    openFind()
    return
  }
  const target = event.target as Element | null
  if (
    !settings.settings.vimMode ||
    target !== article.value ||
    event.altKey ||
    event.metaKey ||
    event.isComposing ||
    document.querySelector('dialog[open], [role="dialog"], [role="menu"]')
  ) {
    previewG = false
    return
  }
  const pane = article.value
  if (!pane) return
  let top: number | undefined
  if (event.ctrlKey && !event.shiftKey && event.key.toLowerCase() === 'u')
    top = pane.scrollTop - pane.clientHeight / 2
  else if (event.ctrlKey && !event.shiftKey && event.key.toLowerCase() === 'd')
    top = pane.scrollTop + pane.clientHeight / 2
  else if (event.ctrlKey && !event.shiftKey && event.key.toLowerCase() === 'b')
    top = pane.scrollTop - pane.clientHeight
  else if (!event.ctrlKey && event.key === 'j') top = pane.scrollTop + 30
  else if (!event.ctrlKey && event.key === 'k') top = pane.scrollTop - 30
  else if (!event.ctrlKey && event.key === 'G') top = pane.scrollHeight
  else if (!event.ctrlKey && event.key === 'g') {
    if (previewG) pane.scrollTop = 0
    previewG = !previewG
    event.preventDefault()
    return
  }
  previewG = false
  if (top !== undefined) {
    event.preventDefault()
    pane.scrollTop = top
  }
}
function onFindInput() {
  const active = ensureFinder()
  if (!active) return
  findCount.value = active.search(findQuery.value)
  findIndex.value = active.current()
}
function onFindKey(event: KeyboardEvent) {
  if (event.key === 'Enter') {
    event.preventDefault()
    stepFind(event.shiftKey ? -1 : 1)
  } else if (event.key === 'Escape') {
    event.preventDefault()
    closeFind()
  }
}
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

watch(
  () => settings.previewHtml,
  () => {
    finder = undefined
    if (findOpen.value) void nextTick(rerunFind)
  },
)
watch(findQuery, onFindInput)
onBeforeUnmount(() => finder?.clear())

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

async function follow(event: MouseEvent) {
  const link = linkAt(event)
  if (!link) return
  event.preventDefault()
  const href = link.getAttribute('href') ?? ''
  if (opensOutside(href)) {
    await openExternal(href)
    return
  }
  if (href.startsWith('dotnote-asset:')) {
    try {
      await saveAttachmentAs(href, link.textContent?.trim() || 'attachment')
    } catch (error) {
      ui.error = errorMessage(error)
    }
    return
  }
  if (!(href.startsWith('#') || /^dotnote:/i.test(href))) return
  if (link.matches('.footnote-ref, .footnote-backref')) {
    article.value
      ?.querySelector(`#${CSS.escape(decodeURIComponent(href.slice(1)))}`)
      ?.scrollIntoView({ block: 'center' })
    return
  }
  try {
    if (href.startsWith('#') && library.noteId) {
      await revealHeading(library.noteId, decodeURIComponent(href.slice(1)))
      return
    }
    const destination = parseNoteLink(href)
    if (
      !destination ||
      !library.activeNotes.some((note) => note.id === destination.id)
    ) {
      ui.error = 'Linked note not found or in Trash.'
      return
    }
    if (library.noteId !== destination.id)
      await library.openNote(destination.id)
    if (destination.lines) {
      await nextTick()
      await revealLines(
        destination.id,
        destination.lines.from,
        destination.lines.to,
      )
    } else if (destination.anchor) {
      await revealHeading(destination.id, destination.anchor)
    }
  } catch (error) {
    ui.error = errorMessage(error)
  }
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
    @blur="previewG = false"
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
