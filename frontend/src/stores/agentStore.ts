import { defineStore } from 'pinia'
import type { AgentService } from '../services/agent/agentService'
import type {
  AgentConfigureInput,
  AgentMark,
  AgentPanelLayout,
  AgentState,
} from '../types/agent'

const highlightWindow = 1600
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
          if (
            entry.noteId &&
            ['read', 'write', 'accepted'].includes(entry.type) &&
            state.now - entry.at < highlightWindow &&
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
        clearTimeout(highlightTimer)
        highlightTimer = setTimeout(
          () => (this.now = Date.now()),
          highlightWindow + 100,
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
