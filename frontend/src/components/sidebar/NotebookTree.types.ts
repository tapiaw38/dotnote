import type { NotebookRow } from '../../types/library'

export type NotebookTreeProps = {
  rows: NotebookRow[]
  counts: Map<string | null, number>
  activeId: string | null
  filtering: boolean
  paused: Set<string>
  branches: Map<string, string>
}

export type NotebookTreeEmits = {
  select: [id: string]
  toggle: [id: string]
  context: [id: string]
  newChild: [id: string]
  rename: [id: string]
  move: [
    payload: {
      id: string
      targetId: string
      position: 'before' | 'after' | 'inside'
    },
  ]
}
