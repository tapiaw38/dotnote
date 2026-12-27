import { computed, onBeforeUnmount, onMounted, ref, watch, type Ref } from 'vue'
import type { SearchTerm, TaskProgress, TextPart } from '../types/library'
import { noteExcerpt } from '../utils/noteDisplay'
import {
  bodyNeedles,
  highlight,
  matchExcerpt,
  titleNeedles,
} from '../utils/searchHighlight'
import { taskProgress } from '../utils/taskProgress'
import { observeVisibility } from '../utils/visibility'

const settleDelay = 250

export function useCardDetails(
  card: Ref<HTMLElement | null>,
  title: () => string,
  body: () => string,
  terms: () => SearchTerm[],
) {
  const visible = ref(false)
  const settled = ref(body())
  let timer: ReturnType<typeof setTimeout> | undefined
  let stop: (() => void) | undefined
  let measured: { body: string; progress: TaskProgress | null } | undefined

  watch(body, (next) => {
    clearTimeout(timer)
    timer = setTimeout(() => (settled.value = next), settleDelay)
  })

  onMounted(() => {
    if (card.value)
      stop = observeVisibility(card.value, '.note-list', (next) => {
        visible.value = next
      })
  })
  onBeforeUnmount(() => {
    clearTimeout(timer)
    stop?.()
  })

  const progress = computed(() => {
    const text = settled.value
    if (visible.value && measured?.body !== text)
      measured = { body: text, progress: taskProgress(text) }
    return measured?.progress ?? null
  })

  const titleParts = computed<TextPart[]>(() =>
    visible.value
      ? highlight(title(), titleNeedles(terms()))
      : [{ text: title(), hit: false }],
  )

  const excerptParts = computed<TextPart[]>(() => {
    const found = visible.value
      ? matchExcerpt(settled.value, bodyNeedles(terms()))
      : null
    return found ?? [{ text: noteExcerpt(body()), hit: false }]
  })

  return { progress, titleParts, excerptParts }
}
