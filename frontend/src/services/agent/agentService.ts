import {
  Approve,
  Claim,
  Configure,
  Finish,
  Get,
  Review,
  PlayConnectionSound,
  PlayProposalSound,
  SetConnectionSound,
  SetProposalSound,
} from '../../../wailsjs/go/wailsadapter/AgentAPI'
import { wailsadapter } from '../../../wailsjs/go/models'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import type {
  AgentConfigureInput,
  AgentOutcome,
  AgentProposal,
  AgentProposalKind,
  AgentProposalSummary,
  AgentState,
} from '../../types/agent'

const stateEvent = 'agent:state'

type RawState = Awaited<ReturnType<typeof Get>>['data']
type RawSummary = RawState['pending'][number]
type RawProposal = Awaited<ReturnType<typeof Review>>['data']

function toSummary(raw: RawSummary): AgentProposalSummary {
  return {
    id: raw.id,
    notebookId: raw.notebookId,
    noteId: raw.noteId ?? '',
    title: raw.title ?? '',
    kind: raw.kind as AgentProposalKind,
    name: raw.name,
    sessionId: raw.sessionId,
    createdAt: raw.createdAt,
    busy: raw.busy === true,
  }
}

function toProposal(raw: RawProposal): AgentProposal {
  return {
    ...toSummary(raw),
    before: raw.before ?? '',
    after: raw.after ?? '',
    templateId: raw.templateId ?? '',
    expected: raw.expected
      ? {
          id: raw.expected.id,
          title: raw.expected.title,
          body: raw.expected.body,
          notebookId: raw.expected.notebookId ?? null,
          updatedAt: raw.expected.updatedAt,
          status: raw.expected.status,
        }
      : null,
    link: raw.link
      ? {
          folder: raw.link.folder,
          files: raw.link.files,
          subfolders: raw.link.subfolders ?? [],
          exports: raw.link.exports,
          name: raw.link.name ?? '',
          relink: raw.link.relink ?? null,
        }
      : null,
  }
}

function toState(value: RawState | null | undefined): AgentState {
  const raw = value ?? ({} as RawState)
  return {
    enabled: raw.enabled === true,
    socketPath: raw.socketPath ?? '',
    books: raw.books ?? [],
    writes: raw.writes === true,
    directWrite: raw.directWrite === true,
    restoreOnLaunch: raw.restoreOnLaunch === true,
    connectionSound: raw.connectionSound !== false,
    proposalSound: raw.proposalSound !== false,
    clients: (raw.clients ?? []).map((client) => ({ ...client })),
    pending: (raw.pending ?? []).map(toSummary),
    activity: (raw.activity ?? []).map((entry) => ({
      name: entry.name,
      type: entry.type,
      noteId: entry.noteId ?? null,
      sessionId: entry.sessionId,
      at: entry.at,
    })),
  }
}

export const agentService = {
  async state() {
    return toState((await Get())?.data)
  },
  async configure(input: AgentConfigureInput) {
    return toState(
      (await Configure(wailsadapter.ConfigureAgentRequest.createFrom(input)))
        .data,
    )
  },
  async review(id: string) {
    return toProposal((await Review({ id })).data)
  },
  async claim(id: string) {
    return toProposal((await Claim({ id })).data)
  },
  approve: async (id: string) => (await Approve({ id })).data,
  async setConnectionSound(enabled: boolean) {
    return toState((await SetConnectionSound({ enabled })).data)
  },
  playConnectionSound: () => PlayConnectionSound(),
  async setProposalSound(enabled: boolean) {
    return toState((await SetProposalSound({ enabled })).data)
  },
  playProposalSound: () => PlayProposalSound(),
  finish: (id: string, outcome: AgentOutcome, noteId = '') =>
    Finish({ id, outcome, noteId }),
  onState: (callback: (state: AgentState) => void) =>
    EventsOn(stateEvent, (raw: RawState) => callback(toState(raw))),
}

export type AgentService = typeof agentService
