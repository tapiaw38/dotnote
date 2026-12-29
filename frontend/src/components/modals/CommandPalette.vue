<script setup lang="ts">
import { useLibrary } from '../../composables/useLibrary'
import { useNoteSave } from '../../composables/useNoteSave'
import { useNoteList } from '../../composables/useNoteList'
import { useSettings } from '../../composables/useSettings'
import { useTheme } from '../../composables/useTheme'
import type { PaletteEntry } from './CommandPalette.types'
import {
  computed,
  nextTick,
  onBeforeUnmount,
  onMounted,
  ref,
  watch,
  reactive,
} from 'vue'
import { getEditorBridge, useCommands } from '../../composables/useCommands'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { commandRegistry } from '../../menus/commands'
import NotebookIcon from '../common/NotebookIcon.vue'
import { quickMatch } from '../../utils/fuzzy'
import { noteStatuses } from '../../types/library'

const store = reactive({ ...useLibrary(), ...useNoteSave(), ...useNoteList() })
const modal = useModalStore()
const ui = useUiStore()
const { setTheme } = useTheme()
const preferences = reactive(useSettings())
const { run } = useCommands()

const dialog = ref<HTMLDialogElement | null>(null)
const input = ref<HTMLInputElement | null>(null)
const query = ref('')
const index = ref(0)

const prefix = computed(() => {
  const value = query.value.trimStart()
  if (value.startsWith('>'))
    return { source: 'commands', text: value.slice(1).trim() }
  if (value.startsWith('[]'))
    return { source: 'todos', text: value.slice(2).trim() }
  if (value.startsWith('#'))
    return { source: 'tags', text: value.slice(1).trim() }
  if (value.startsWith('@'))
    return { source: 'headings', text: value.slice(1).trim() }
  if (value.startsWith('/'))
    return { source: 'notebooks', text: value.slice(1).trim() }
  return { source: 'all', text: value.trim() }
})

function noteLines() {
  const body = store.selectedNote?.body ?? ''
  return body.split('\n')
}

function headingEntries(): PaletteEntry[] {
  return noteLines().flatMap((line, at) => {
    const match = /^(#{1,6})\s+(.+)$/.exec(line)
    if (!match) return []
    return [
      {
        label: match[2].trim(),
        kind: 'Heading',
        group: 'Headings',
        detail: `H${match[1].length} · line ${at + 1}`,
        open: () => {
          modal.closeQuick()
          ui.view = ui.view === 'preview' ? 'edit' : ui.view
          void nextTick(() => getEditorBridge()?.goToLine(at + 1))
        },
      },
    ]
  })
}

function toggleTodoLine(lineNumber: number) {
  const note = store.selectedNote
  if (!note) return
  const lines = note.body.split('\n')
  const current = lines[lineNumber - 1] ?? ''
  const match = /^(\s*[-*+]\s+\[)([ xX])(\]\s+.*)$/.exec(current)
  if (!match) return
  const next = `${match[1]}${match[2].trim() ? ' ' : 'x'}${match[3]}`
  lines[lineNumber - 1] = next
  store.editBody(note.id, lines.join('\n'))
  ui.requestEditorReload()
}

function todoEntries(): PaletteEntry[] {
  return noteLines().flatMap((line, at) => {
    const match = /^\s*[-*+]\s+\[([ xX])\]\s+(.*)$/.exec(line)
    if (!match) return []
    const checked = match[1].trim() !== ''
    return [
      {
        label: match[2].trim() || 'Task',
        kind: 'To-do',
        group: 'To-dos',
        detail: `${checked ? 'Done' : 'Open'} · line ${at + 1}`,
        open: () => {
          modal.closeQuick()
          ui.view = ui.view === 'preview' ? 'edit' : ui.view
          void nextTick(() => getEditorBridge()?.goToLine(at + 1))
        },
        alternative: () => {
          modal.closeQuick()
          toggleTodoLine(at + 1)
        },
        altHint: 'Ctrl+Enter toggles',
      },
    ]
  })
}

const commandShortcut = (command: (typeof commandRegistry)[number]) =>
  preferences.shortcuts[command.id]?.keys ?? command.shortcut ?? ''

const providers = computed<Record<string, PaletteEntry[]>>(() => {
  const commands: PaletteEntry[] = commandRegistry
    .filter((command) => command.id !== 'leaveWorkspace' || store.workspaceId)
    .map((command) => ({
      label: command.label,
      kind: 'Command',
      group: 'Commands',
      detail: commandShortcut(command),
      open: () => {
        modal.closeQuick()
        void run(command.id)
      },
    }))
  const notes: PaletteEntry[] = store.activeNotes.map((note) => ({
    label: note.title || 'Untitled note',
    kind: 'Note',
    group: 'Notes',
    detail: store.notebookName(note.notebookId),
    open: () => {
      modal.closeQuick()
      void store.openNote(note.id)
    },
  }))
  const notebooks: PaletteEntry[] = store.notebooks.map((book) => ({
    label: book.name,
    icon: book.icon,
    kind: 'Notebook',
    group: 'Notebooks',
    detail: store.notebookPath(book.id),
    open: () => {
      modal.closeQuick()
      void store.openNotebook(book.id)
    },
  }))
  const tags = [...new Set(store.activeNotes.flatMap((note) => note.tags))].map(
    (tag): PaletteEntry => ({
      label: tag,
      kind: 'Tag',
      group: 'Tags',
      open: () => {
        modal.closeQuick()
        void store.openTag(tag)
      },
    }),
  )
  const statuses: PaletteEntry[] = noteStatuses.map((status) => ({
    label: status,
    kind: 'Status',
    group: 'Statuses',
    open: () => {
      modal.closeQuick()
      void store.showStatus(status)
    },
  }))
  const themes: PaletteEntry[] = [
    ['system', 'Follow system'],
    ['light', 'Light'],
    ['dark', 'Dark'],
  ].map(([value, label]) => ({
    label,
    kind: 'Theme',
    group: 'Themes',
    detail: value,
    open: () => {
      modal.closeQuick()
      setTheme(value as 'system' | 'light' | 'dark')
    },
  }))
  return {
    commands,
    notes,
    notebooks,
    tags,
    statuses,
    themes,
    headings: headingEntries(),
    todos: todoEntries(),
  }
})

const groupOrder: [string, string][] = [
  ['commands', 'Commands'],
  ['notes', 'Notes'],
  ['notebooks', 'Notebooks'],
  ['tags', 'Tags'],
  ['statuses', 'Statuses'],
  ['themes', 'Themes'],
  ['headings', 'Headings'],
  ['todos', 'To-dos'],
]

const visible = computed<PaletteEntry[]>(() => {
  const { source, text } = prefix.value
  if (source !== 'all') {
    const entries = providers.value[source] ?? []
    return text
      ? (quickMatch(entries, text, 40) as PaletteEntry[])
      : entries.slice(0, 40)
  }
  if (!text) {
    const recentCommands = ui.recentCommands
      .map((id) => commandRegistry.find((command) => command.id === id))
      .filter((command): command is (typeof commandRegistry)[number] =>
        Boolean(command),
      )
      .map((command) => ({
        label: command.label,
        kind: 'Command',
        group: 'Recent commands',
        detail: commandShortcut(command),
        open: () => {
          modal.closeQuick()
          void run(command.id)
        },
      }))
    const recentNotes = ui.recentNotes
      .map((id) => store.activeNotes.find((note) => note.id === id))
      .filter((note): note is NonNullable<typeof note> => Boolean(note))
      .map((note) => ({
        label: note.title || 'Untitled note',
        kind: 'Note',
        group: 'Recent notes',
        detail: store.notebookName(note.notebookId),
        open: () => {
          modal.closeQuick()
          void store.openNote(note.id)
        },
      }))
    return [...recentCommands, ...recentNotes]
  }
  const groups: PaletteEntry[] = []
  for (const [key, label] of groupOrder) {
    const matches = quickMatch(
      providers.value[key] ?? [],
      text,
      8,
    ) as PaletteEntry[]
    for (const match of matches) {
      match.group = label
      groups.push(match)
    }
  }
  return groups
})

watch(
  () => query.value,
  () => {
    index.value = 0
  },
)

function choose(at: number, alternate = false) {
  const entry = visible.value[at]
  if (!entry) return
  if (alternate && entry.alternative) entry.alternative()
  else entry.open()
  void preferences.completeGoal('quick')
}

function onKeyDown(event: KeyboardEvent) {
  if (event.isComposing) return
  if (event.key === 'Enter') {
    event.preventDefault()
    choose(index.value, event.ctrlKey || event.metaKey)
  } else if (event.key === 'Escape') {
    event.preventDefault()
    modal.closeQuick()
  } else if (
    visible.value.length &&
    ['ArrowUp', 'ArrowDown'].includes(event.key)
  ) {
    event.preventDefault()
    index.value =
      (index.value +
        (event.key === 'ArrowDown' ? 1 : -1) +
        visible.value.length) %
      visible.value.length
    void nextTick(() =>
      document
        .getElementById(`quickOption${index.value}`)
        ?.scrollIntoView({ block: 'nearest' }),
    )
  }
}

onMounted(() => {
  dialog.value?.showModal()
  input.value?.focus()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="quickDialog"
      ref="dialog"
      aria-labelledby="quickTitle"
      @cancel.prevent="modal.closeQuick()"
    >
      <h2 id="quickTitle">Search and run commands</h2>
      <input
        id="quickQuery"
        ref="input"
        v-model="query"
        type="search"
        placeholder="Search commands, notes, notebooks, tags, or…"
        aria-label="Command palette"
        aria-controls="quickResults"
        aria-expanded="true"
        role="combobox"
        autocomplete="off"
        @keydown="onKeyDown"
      />
      <div id="quickResults" role="listbox" aria-label="Search results">
        <template
          v-for="(entry, at) in visible"
          :key="`${entry.group}-${entry.kind}-${entry.label}-${at}`"
        >
          <div
            v-if="at === 0 || visible[at - 1]?.group !== entry.group"
            class="quick-group"
          >
            {{ entry.group }}
          </div>
          <div
            :id="`quickOption${at}`"
            class="quick-result"
            role="option"
            :aria-selected="at === index"
            @click="choose(at, $event.ctrlKey || $event.metaKey)"
          >
            <span>
              <span class="quick-label">
                <NotebookIcon v-if="entry.icon" :icon="entry.icon" />
                {{ entry.label }}
              </span>
              <small v-if="entry.detail" class="quick-detail">{{
                entry.detail
              }}</small>
              <small v-if="at === index && entry.altHint" class="quick-detail">
                {{ entry.altHint }}
              </small>
            </span>
            <span class="quick-kind">{{ entry.kind }}</span>
          </div>
        </template>
        <p v-if="!visible.length" class="dialog-hint">No matches.</p>
      </div>
      <p class="dialog-hint">
        Try `&gt;` commands · `#` tags · `@` headings · `[]` to-dos · `/`
        notebooks · ↑ ↓ Navigate · Enter Open · Esc Close
      </p>
    </dialog>
  </Teleport>
</template>
