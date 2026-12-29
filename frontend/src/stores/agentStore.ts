import { defineStore } from 'pinia'
import type { AgentService } from '../services/agent/agentService'
import type {
  AgentActivity,
  AgentConfigureInput,
  AgentMark,
  AgentPanelLayout,
  AgentState,
} from '../types/agent'

const highlightWindow = 9000
const highlightTypes = ['read', 'write', 'accepted']
const minHeight = 72
let unsubscribe: (() => void) | undefined
let highlightTimer: ReturnType<typeof setTimeout> | undefined
let ageTimer: ReturnType<typeof setInterval> | undefined

const emptyState = (): AgentState => ({
  enabled: false,
  socketPath: '',
  books: [],
  writes: false,
  directWrite: false,
  shareCustomTemplates: false,
  restoreOnLaunch: false,
  connectionSound: true,
  proposalSound: true,
  clients: [],
  pending: [],
  activity: [],
})

const highlightKey = (entry: AgentActivity) =>
  `${entry.noteId}|${entry.type}|${entry.at}`

const highlightable = (entry: AgentActivity) =>
  Boolean(entry.noteId) && highlightTypes.includes(entry.type)

function trackShownHighlights(
  activity: AgentActivity[],
  previous: Record<string, number>,
  now: number,
) {
  const shown: Record<string, number> = {}
  for (const entry of activity.filter(highlightable)) {
    const key = highlightKey(entry)
    const since =
      previous[key] ?? (now - entry.at < highlightWindow ? now : undefined)
    if (since !== undefined) shown[key] = since
  }
  return shown
}

function nextHighlightExpiry(shown: Record<string, number>, now: number) {
  const expiries = Object.values(shown)
    .map((since) => since + highlightWindow)
    .filter((expiry) => expiry > now)
  return expiries.length ? Math.min(...expiries) : undefined
}

export const useAgentStore = (agentService: AgentService) =>
  defineStore('agent', {
    state: () => ({
      agent: emptyState(),
      panel: { expanded: false, height: 199 } as AgentPanelLayout,
      now: Date.now(),
      busy: false,
      message: '',
      knownProposals: null as string[] | null,
      arrivals: [] as string[],
      shownHighlights: {} as Record<string, number>,
    }),
    getters: {
      visible: (state) => state.agent.enabled || state.agent.pending.length > 0,
      expanded: (state) =>
        state.panel.expanded && state.agent.clients.length > 0,
      summary: (state) => {
        const count = state.agent.clients.length
        if (!count) return 'No agents connected'
        return `${count} ${count === 1 ? 'agent' : 'agents'} connected`
      },
      reviewLabel: (state) => {
        const count = state.agent.pending.length
        return `Review ${count} ${count === 1 ? 'proposal' : 'proposals'}`
      },
      highlights: (state): Map<string, AgentMark> => {
        const marks = new Map<string, AgentMark>()
        for (const entry of state.agent.activity) {
          const since = state.shownHighlights[highlightKey(entry)]
          if (
            entry.noteId &&
            since !== undefined &&
            state.now - since < highlightWindow &&
            !marks.has(entry.noteId)
          )
            marks.set(entry.noteId, {
              kind: entry.type === 'read' ? 'read' : 'write',
              at: entry.at,
            })
        }
        return marks
      },
    },
    actions: {
      apply(state: AgentState) {
        const ids = state.pending.map((proposal) => proposal.id)
        const known = this.knownProposals && new Set(this.knownProposals)
        const held = new Set(this.arrivals)
        this.knownProposals = ids
        this.agent = state
        this.arrivals = ids.filter(
          (id) => held.has(id) || (known && !known.has(id)),
        )
        this.now = Date.now()
        this.shownHighlights = trackShownHighlights(
          state.activity,
          this.shownHighlights,
          this.now,
        )
        this.scheduleHighlightExpiry()
      },
      scheduleHighlightExpiry() {
        clearTimeout(highlightTimer)
        const expiry = nextHighlightExpiry(this.shownHighlights, Date.now())
        if (expiry === undefined) return
        highlightTimer = setTimeout(
          () => {
            this.now = Date.now()
            this.scheduleHighlightExpiry()
          },
          expiry - Date.now() + 50,
        )
      },
      takeArrivals() {
        const arrivals = this.arrivals
        this.arrivals = []
        return arrivals
      },
      async load() {
        this.apply(await agentService.state())
      },
      subscribe() {
        unsubscribe?.()
        unsubscribe = agentService.onState((state) => this.apply(state))
        clearInterval(ageTimer)
        ageTimer = setInterval(() => (this.now = Date.now()), 30000)
      },
      toggle() {
        if (!this.agent.clients.length) return
        this.panel.expanded = !this.panel.expanded
      },
      resize(height: number, available: number) {
        const max = Math.max(minHeight, available * 0.6)
        this.panel.height = Math.round(
          Math.max(minHeight, Math.min(height, max)),
        )
      },
      async setConnectionSound(enabled: boolean) {
        this.apply(await agentService.setConnectionSound(enabled))
      },
      playConnectionSound() {
        void agentService.playConnectionSound()
      },
      async setProposalSound(enabled: boolean) {
        this.apply(await agentService.setProposalSound(enabled))
      },
      playProposalSound() {
        void agentService.playProposalSound()
      },
      async configure(input: AgentConfigureInput) {
        if (this.busy) return false
        this.busy = true
        this.message = ''
        try {
          this.apply(await agentService.configure(input))
          this.message = input.enabled
            ? this.agent.restoreOnLaunch
              ? 'Enabled. It will be restored on launch. Copy the command, then use it in your agent.'
              : 'Enabled for this session. Copy the command, then use it in your agent.'
            : 'Agent access disabled.'
          return true
        } finally {
          this.busy = false
        }
      },
    },
  })
