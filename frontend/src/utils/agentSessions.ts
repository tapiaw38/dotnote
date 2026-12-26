import type {
  AgentActivity,
  AgentActivityType,
  AgentEventRow,
  AgentSession,
  AgentState,
} from '../types/agent'
import { agentClientName } from './agentClients'

const sessionRows = 12
const eventKinds: Partial<
  Record<AgentActivityType, { icon: string; label: string }>
> = {
  read: { icon: 'eye', label: 'Read' },
  proposed: { icon: 'pencil', label: 'Proposed a change' },
  write: { icon: 'pencil', label: 'Wrote without review' },
  accepted: { icon: 'pencil', label: 'Wrote' },
  rejected: { icon: 'x', label: 'Proposal rejected' },
}

function toRow(
  entry: AgentActivity,
  kind: { icon: string; label: string },
  title: string,
  key: string,
): AgentEventRow {
  return {
    key,
    noteId: entry.noteId ?? '',
    type: entry.type,
    icon: kind.icon,
    label: kind.label,
    title: title || 'Untitled note',
    at: entry.at,
  }
}

export function agentSessions(
  agent: AgentState,
  titles: Map<string, string>,
): AgentSession[] {
  return agent.clients.map((client) => {
    const seen = new Set<string>()
    const rows: AgentEventRow[] = []
    for (const entry of agent.activity) {
      const kind = eventKinds[entry.type]
      const key = `${entry.noteId}|${entry.type}`
      if (
        entry.sessionId !== client.id ||
        !kind ||
        !entry.noteId ||
        seen.has(key) ||
        rows.length >= sessionRows
      )
        continue
      seen.add(key)
      const title = titles.get(entry.noteId)
      if (title === undefined) continue
      rows.push(toRow(entry, kind, title, key))
    }
    return {
      id: client.id,
      title: [agentClientName(client.name), client.project]
        .filter(Boolean)
        .join(' · '),
      clientName: client.name,
      rows,
    }
  })
}
