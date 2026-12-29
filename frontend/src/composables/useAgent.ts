import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import { agentService } from '../services/agent/agentService'
import { libraryService } from '../services/library/libraryService'
import { useAgentStore } from '../stores/agentStore'
import { useLibraryStore } from '../stores/libraryStore'
import { useUiStore } from '../stores/uiStore'
import type { AgentConfigureInput } from '../types/agent'
import { agentSessions } from '../utils/agentSessions'
import { errorMessage } from '../utils/errors'
import { useNotices } from './useNotices'

export function useAgent() {
  const store = useAgentStore(agentService)()
  const library = useLibraryStore(libraryService)()
  const { fail } = useNotices()
  const ui = useUiStore()
  const {
    agent,
    panel,
    now,
    busy,
    message,
    visible,
    expanded,
    summary,
    reviewLabel,
    highlights,
    arrivals,
  } = storeToRefs(store)

  const sessions = computed(() =>
    agentSessions(
      store.agent,
      new Map(library.allNotes.map((note) => [note.id, note.title])),
    ),
  )

  const panelInView = computed(
    () => store.visible && !ui.focus && !ui.distractionFree,
  )

  async function explain(task: () => Promise<void>) {
    try {
      await task()
      return true
    } catch (error) {
      store.message = errorMessage(error)
      return false
    }
  }

  async function configure(input: AgentConfigureInput) {
    let applied = false
    await explain(async () => {
      applied = await store.configure(input)
    })
    return applied
  }

  return {
    agent,
    panel,
    now,
    busy,
    message,
    visible,
    expanded,
    summary,
    reviewLabel,
    highlights,
    sessions,
    arrivals,
    panelInView,
    takeArrivals: store.takeArrivals,
    configure,
    load: () => store.load().catch(fail),
    subscribe: store.subscribe,
    toggle: store.toggle,
    apply: store.apply,
    resize: (height: number) => store.resize(height, window.innerHeight),
    setConnectionSound: (enabled: boolean) =>
      explain(() => store.setConnectionSound(enabled)),
    setProposalSound: (enabled: boolean) =>
      explain(() => store.setProposalSound(enabled)),
    playConnectionSound: store.playConnectionSound,
    playProposalSound: store.playProposalSound,
  }
}
