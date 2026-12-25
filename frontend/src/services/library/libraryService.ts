import {
  AddNotebook,
  BulkRestore,
  BulkUpdate,
  CreateNotebookFromTemplate,
  IndexStatus,
  DeleteNotebook,
  RenameNotebook,
  CreateNote,
  CreateNoteFromTemplate,
  ListNotebookTemplates,
  ListTemplates,
  DeleteNote,
  DuplicateNote,
  LoadLibrary,
  MoveNotebook,
  MarkNoteAgentUnread,
  MoveNote,
  ReorderNotebook,
  ReorderNotes,
  RestoreNote,
  RestoreRevision,
  SaveNoteEdit,
  SearchNotes,
  SetNotebookIcon,
  SetNotePinned,
  SetNoteStatus,
  SetNoteTags,
  TrashNote,
  UpdateNoteBody,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import { wailsadapter } from '../../../wailsjs/go/models'
import type { TemplateEntry } from '../../types/templates'
import type {
  BulkOp,
  Library,
  LibraryTemplate,
  Note,
  NoteQuery,
  NoteStatus,
  NoteText,
  Notebook,
  NotebookTemplateOption,
} from '../../types/library'

type RawNote = Awaited<ReturnType<typeof CreateNote>>['data']

function toNote(raw: RawNote): Note {
  return {
    id: raw.id,
    notebookId: raw.notebookId ?? null,
    title: raw.title ?? '',
    body: raw.body ?? '',
    tags: raw.tags ?? [],
    status: raw.status as NoteStatus,
    updatedAt: raw.updatedAt,
    ...(raw.createdAt != null && { createdAt: raw.createdAt }),
    ...(raw.pinned != null && { pinned: raw.pinned }),
    ...(raw.deletedAt != null && { deletedAt: raw.deletedAt }),
    ...(raw.sourceTemplateId != null && {
      sourceTemplateId: raw.sourceTemplateId,
    }),
    ...(raw.agentUnread && { agentUnread: true }),
    ...(raw.conflictCopy && { conflictCopy: true }),
    ...(raw.order != null && { order: raw.order }),
    ...(raw.published && {
      published: {
        gistId: raw.published.gistId,
        url: raw.published.url,
        updatedAt: raw.published.updatedAt,
      },
    }),
    ...(raw.revisions?.length && {
      revisions: raw.revisions.map((revision) => ({ ...revision })),
    }),
  }
}

const toNotebook = (book: {
  id: string
  name: string
  parentId?: string
  icon?: string
  order?: number
}): Notebook => ({
  id: book.id,
  name: book.name,
  parentId: book.parentId ?? null,
  ...(book.icon != null && { icon: book.icon }),
  ...(book.order != null && { order: book.order }),
})

const toRaw = (note: Note) => ({
  ...note,
  notebookId: note.notebookId ?? undefined,
})

export const libraryService = {
  async load(): Promise<Library> {
    const data =
      (await LoadLibrary())?.data ??
      ({} as Awaited<ReturnType<typeof LoadLibrary>>['data'])
    return {
      notebooks: (data.notebooks ?? []).map(toNotebook),
      notes: (data.notes ?? []).map(toNote),
      templates: (data.templates ?? []).map((template): LibraryTemplate => ({
        ...template,
      })),
      activity: Object.fromEntries(
        Object.entries(data.activity ?? {}).map(([day, value]) => [
          day,
          { created: value.created ?? 0, edited: value.edited ?? 0 },
        ]),
      ),
    }
  },
  async search(query: NoteQuery): Promise<string[]> {
    const result = await SearchNotes(
      wailsadapter.SearchNotesRequest.createFrom({
        ...query,
        notebookId: query.notebookId ?? undefined,
      }),
    )
    return (result?.data ?? []).map((note) => note.id)
  },
  async createNote(note: Note) {
    return toNote(
      (await CreateNote(wailsadapter.CreateNoteRequest.createFrom(toRaw(note))))
        .data,
    )
  },
  async createFromTemplate(
    templateId: string,
    notebookId: string | null,
    tags: string[],
    status: string,
  ) {
    const request = {
      templateId,
      notebookId: notebookId ?? undefined,
      tags,
      status,
    }
    return toNote(
      (
        await CreateNoteFromTemplate(
          wailsadapter.CreateNoteFromTemplateRequest.createFrom(request),
        )
      ).data,
    )
  },
  async listTemplates(): Promise<TemplateEntry[]> {
    const data = (await ListTemplates())?.data
    return (data ?? []).map((template) => ({
      id: template.id,
      title: template.title,
      body: template.body,
      category: template.category,
      status: template.status,
      meta: template.meta,
      ...(template.agentInstructions && {
        agentInstructions: template.agentInstructions,
      }),
      custom: false,
    }))
  },
  async duplicateNote(id: string) {
    return toNote((await DuplicateNote({ id })).data)
  },
  async saveNoteEdit(id: string, base: NoteText, edit: NoteText) {
    const { data } = await SaveNoteEdit(
      wailsadapter.SaveNoteEditRequest.createFrom({ id, base, edit }),
    )
    return {
      note: toNote(data.note as RawNote),
      copy: data.copy ? toNote(data.copy) : null,
    }
  },
  async updateNoteBody(id: string, body: string) {
    return toNote((await UpdateNoteBody({ id, body })).data)
  },
  async setStatus(id: string, status: string) {
    return toNote((await SetNoteStatus({ id, status })).data)
  },
  async setPinned(id: string, pinned: boolean) {
    return toNote((await SetNotePinned({ id, pinned })).data)
  },
  async markUnread(id: string, unread: boolean) {
    return toNote((await MarkNoteAgentUnread({ id, unread })).data)
  },
  async setTags(id: string, tags: string[]) {
    return toNote((await SetNoteTags({ id, tags })).data)
  },
  async moveNote(id: string, notebookId: string | null) {
    return toNote(
      (await MoveNote({ id, notebookId: notebookId ?? undefined })).data,
    )
  },
  async trashNote(id: string) {
    return toNote((await TrashNote({ id })).data)
  },
  async restoreNote(id: string) {
    return toNote((await RestoreNote({ id })).data)
  },
  deleteNote: (id: string) => DeleteNote({ id }),
  restoreRevision: (id: string, index: number) =>
    RestoreRevision({ id, index }),
  addNotebook: (book: Notebook) =>
    AddNotebook({ ...book, parentId: book.parentId ?? undefined }),
  async bulkUpdate(ids: string[], op: BulkOp) {
    const request = {
      ids,
      op: { ...op, notebookId: op.notebookId ?? undefined },
    }
    const { data } = await BulkUpdate(
      wailsadapter.BulkUpdateRequest.createFrom(request),
    )
    return ((data.notes ?? []) as RawNote[]).map(toNote)
  },
  async bulkRestore(notes: Note[]) {
    await BulkRestore(
      wailsadapter.BulkRestoreRequest.createFrom({ notes: notes.map(toRaw) }),
    )
  },
  setNotebookIcon: (id: string, icon: string | null) =>
    SetNotebookIcon({ id, icon: icon ?? undefined }),
  reorderNotes: (ids: string[]) => ReorderNotes({ ids }),
  async reorderNotebook(
    id: string,
    parentId: string | null,
    beforeId: string | null,
    afterId: string | null,
  ) {
    const request = {
      id,
      parentId: parentId ?? undefined,
      beforeId: beforeId ?? undefined,
      afterId: afterId ?? undefined,
    }
    return (await ReorderNotebook(request)).data
  },
  async notebookTemplates(): Promise<NotebookTemplateOption[]> {
    const { data } = await ListNotebookTemplates()
    return (data ?? []).map((item) => ({
      id: item.id,
      title: item.title,
      description: item.description ?? '',
    }))
  },
  async createFromNotebookTemplate(templateId: string) {
    return toNotebook((await CreateNotebookFromTemplate({ templateId })).data)
  },
  renameNotebook: (id: string, name: string) => RenameNotebook({ id, name }),
  deleteNotebook: (id: string) => DeleteNotebook({ id }),
  moveNotebook: (id: string, parentId: string | null) =>
    MoveNotebook({ id, parentId: parentId ?? undefined }),
  onChanged: (callback: () => void): (() => void) =>
    EventsOn('library:changed', callback),
  onIndexDisabled: (callback: (message: string) => void): (() => void) =>
    EventsOn('index:disabled', callback),
  indexStatus: async () => (await IndexStatus()).data,
}

export type LibraryService = typeof libraryService
