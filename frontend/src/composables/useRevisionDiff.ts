import { computed, ref, shallowRef, watch } from 'vue'
import type { ComputedRef } from 'vue'
import type { RevisionDiffRequest, RevisionDiffResult } from '../types/diff'
import type { Note, Revision } from '../types/library'

export function useRevisionDiff(
  note: ComputedRef<Note | undefined>,
  revision: ComputedRef<Revision | undefined>,
) {
  const comparison = shallowRef<RevisionDiffResult | null>(null)
  const comparisonError = ref('')
  const fullText = ref(false)
  const page = ref(0)
  const pageCount = computed(() =>
    fullText.value
      ? (comparison.value?.fullPages.length ?? 0)
      : (comparison.value?.pages.length ?? 0),
  )

  watch(
    () =>
      [
        revision.value?.title,
        revision.value?.body,
        note.value?.title,
        note.value?.body,
      ] as const,
    (
      [beforeTitle, beforeBody, afterTitle, afterBody],
      _previous,
      onCleanup,
    ) => {
      comparison.value = null
      comparisonError.value = ''
      page.value = 0
      if (
        beforeTitle === undefined ||
        beforeBody === undefined ||
        afterTitle === undefined ||
        afterBody === undefined
      )
        return
      const worker = new Worker(
        new URL('../workers/revisionDiff.ts', import.meta.url),
        { type: 'module' },
      )
      onCleanup(() => worker.terminate())
      worker.onmessage = (event: MessageEvent<RevisionDiffResult>) => {
        comparison.value = event.data
        worker.terminate()
      }
      worker.onerror = () => {
        comparisonError.value = 'Could not compare this revision.'
        worker.terminate()
      }
      const request: RevisionDiffRequest = {
        beforeTitle,
        beforeBody,
        afterTitle,
        afterBody,
      }
      worker.postMessage(request)
    },
    { immediate: true },
  )

  function toggleText() {
    fullText.value = !fullText.value
    page.value = 0
  }

  function previousPage() {
    if (page.value > 0) page.value--
  }

  function nextPage() {
    if (page.value + 1 < pageCount.value) page.value++
  }

  return {
    comparison,
    comparisonError,
    fullText,
    page,
    pageCount,
    toggleText,
    previousPage,
    nextPage,
  }
}
