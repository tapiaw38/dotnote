import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { useModalStore } from '../stores/modalStore'
import { useAgent } from './useAgent'

const lifetime = 10000
const longestLifetime = 30000

export function useProposalNotice() {
  const agent = reactive(useAgent())
  const modal = useModalStore()
  const announced = ref<string[]>([])
  const hovered = ref(false)
  const focused = ref(false)
  let timer: ReturnType<typeof setTimeout> | undefined
  let startedAt = 0
  let shownFor = 0
  let remaining = 0

  const dialogOpen = computed(() => modal.current !== null || modal.quickOpen)
  const entries = computed(() =>
    agent.agent.pending.filter((entry) => announced.value.includes(entry.id)),
  )
  const message = computed(() => {
    const [first, ...rest] = entries.value
    if (!first || dialogOpen.value || agent.panelInView) return ''
    if (rest.length)
      return `${agent.agent.pending.length} proposals are waiting for your review.`
    return `${first.name} is waiting for your review: “${first.title || 'Untitled note'}”`
  })
  const counting = computed(
    () => Boolean(message.value) && !hovered.value && !focused.value,
  )

  function pause() {
    if (timer === undefined) return
    clearTimeout(timer)
    timer = undefined
    const spent = Date.now() - startedAt
    shownFor += spent
    remaining -= spent
  }

  function resume() {
    if (timer !== undefined || !counting.value) return
    startedAt = Date.now()
    timer = setTimeout(dismiss, Math.max(0, remaining))
  }

  function dismiss() {
    pause()
    announced.value = []
    hovered.value = false
    focused.value = false
  }

  function announce(ids: string[]) {
    pause()
    if (!announced.value.length) shownFor = 0
    announced.value = [...announced.value, ...ids]
    remaining = Math.min(lifetime, longestLifetime - shownFor)
    resume()
  }

  function review() {
    if (dialogOpen.value || agent.panelInView) return
    const [first, ...rest] = entries.value
    dismiss()
    if (!first) return
    modal.open(
      rest.length
        ? { kind: 'agentProposals' }
        : { kind: 'agentReview', proposalId: first.id },
    )
  }

  watch(
    [() => agent.arrivals, dialogOpen, () => agent.panelInView],
    () => {
      if (!agent.arrivals.length) return
      if (agent.panelInView) agent.takeArrivals()
      else if (!dialogOpen.value) announce(agent.takeArrivals())
    },
    { immediate: true },
  )
  watch(
    () => modal.current?.kind,
    (kind) => {
      if (kind === 'agentProposals' || kind === 'agentReview') dismiss()
    },
  )
  watch(
    () => agent.panelInView || !entries.value.length,
    (obsolete) => {
      if (obsolete) dismiss()
    },
  )
  watch(message, (value) => {
    if (value) return
    hovered.value = false
    focused.value = false
  })
  watch(counting, (value) => (value ? resume() : pause()))
  onBeforeUnmount(pause)

  return {
    message,
    review,
    dismiss,
    hover: (value: boolean) => (hovered.value = value),
    focus: (value: boolean) => (focused.value = value),
  }
}
