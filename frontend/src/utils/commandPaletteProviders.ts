import type { PaletteEntry } from '../components/modals/CommandPalette.types'
import type { Note, Notebook, NoteStatus } from '../types/library'

type Command = { id: string; label: string }

export function headingEntries(
  lines: string[],
  goToLine: (line: number) => void,
): PaletteEntry[] {
  return lines.flatMap((line, at) => {
    const match = /^(#{1,6})\s+(.+)$/.exec(line)
    if (!match) return []
    return [
      {
        label: match[2].trim(),
        kind: 'Heading',
        group: 'Headings',
        detail: `H${match[1].length} · line ${at + 1}`,
        open: () => goToLine(at + 1),
      },
    ]
  })
}

export function todoEntries(
  lines: string[],
  goToLine: (line: number) => void,
  toggle: (line: number) => void,
): PaletteEntry[] {
  return lines.flatMap((line, at) => {
    const match = /^\s*[-*+]\s+\[([ xX])\]\s+(.*)$/.exec(line)
    if (!match) return []
    const checked = match[1].trim() !== ''
    return [
      {
        label: match[2].trim() || 'Task',
        kind: 'To-do',
        group: 'To-dos',
        detail: `${checked ? 'Done' : 'Open'} · line ${at + 1}`,
        open: () => goToLine(at + 1),
        alternative: () => toggle(at + 1),
        altHint: 'Ctrl+Enter toggles',
      },
    ]
  })
}

export function commandEntries<T extends Command>(
  commands: T[],
  group: string,
  shortcut: (command: T) => string,
  open: (id: string) => void,
): PaletteEntry[] {
  return commands.map((command) => ({
    label: command.label,
    kind: 'Command',
    group,
    detail: shortcut(command),
    open: () => open(command.id),
  }))
}

export function noteEntries(
  notes: Note[],
  group: string,
  notebookName: (id: string | null) => string,
  open: (id: string) => void,
): PaletteEntry[] {
  return notes.map((note) => ({
    label: note.title || 'Untitled note',
    kind: 'Note',
    group,
    detail: notebookName(note.notebookId),
    open: () => open(note.id),
  }))
}

type NotebookActions = {
  open: (id: string) => void
  openAsWorkspace: (id: string) => void
  moveOpenNote: (id: string) => boolean
}

export function notebookEntries(
  notebooks: Notebook[],
  notebookPath: (id: string) => string,
  counts: Map<string | null, number>,
  actions: NotebookActions,
): PaletteEntry[] {
  return notebooks.map((book) => ({
    label: book.name,
    icon: book.icon,
    kind: 'Notebook',
    group: 'Notebooks',
    detail: notebookPath(book.id),
    path: notebookPath(book.id),
    count: counts.get(book.id) ?? 0,
    open: () => actions.open(book.id),
    alternative: () => actions.openAsWorkspace(book.id),
    secondary: () => actions.moveOpenNote(book.id),
  }))
}

export function tagEntries(
  notes: Note[],
  open: (tag: string) => void,
): PaletteEntry[] {
  return [...new Set(notes.flatMap((note) => note.tags))].map(
    (tag): PaletteEntry => ({
      label: tag,
      kind: 'Tag',
      group: 'Tags',
      open: () => open(tag),
    }),
  )
}

export function statusEntries(
  statuses: readonly NoteStatus[],
  open: (status: NoteStatus) => void,
): PaletteEntry[] {
  return statuses.map((status) => ({
    label: status,
    kind: 'Status',
    group: 'Statuses',
    open: () => open(status),
  }))
}

export function themeEntries(
  open: (theme: 'system' | 'light' | 'dark') => void,
): PaletteEntry[] {
  return [
    ['system', 'Follow system'],
    ['light', 'Light'],
    ['dark', 'Dark'],
  ].map(([value, label]) => ({
    label,
    kind: 'Theme',
    group: 'Themes',
    detail: value,
    open: () => open(value as 'system' | 'light' | 'dark'),
  }))
}
