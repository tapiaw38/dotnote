import { nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import type { usePreview } from './usePreview'

export function usePreviewFind(
  article: Ref<HTMLElement | null>,
  previewHtml: () => string,
  createFind: ReturnType<typeof usePreview>['createFind'],
) {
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
  watch(previewHtml, () => {
    finder = undefined
    if (findOpen.value) void nextTick(rerunFind)
  })
  watch(findQuery, onFindInput)
  onBeforeUnmount(() => finder?.clear())

  return {
    findOpen,
    findQuery,
    findCount,
    findIndex,
    findInput,
    openFind,
    closeFind,
    stepFind,
    onFindKey,
  }
}
