import {
  BulkRestore,
  BulkUpdate,
  ListBacklinks,
  CreateNote,
  DeleteNote,
  DuplicateNote,
  MarkNoteAgentUnread,
  MoveNote,
  ReorderNotes,
  RestoreNote,
  RestoreRevision,
  SaveNoteEdit,
  SearchNotes,
  SetNotePinned,
  SetNoteStatus,
  SetNoteTags,
  TrashNote,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { library, wailsadapter } from '../../../wailsjs/go/models'
import type {
  Backlink,
  BulkOp,
  Note,
  NoteQuery,
  NoteText,
  SearchResult,
  SearchTerm,
} from '../../types/library'
import { toNote } from './toNote'
import { toRaw } from './mappers'

export const noteCalls = {
  async search(query: NoteQuery): Promise<SearchResult> {
    const result = await SearchNotes(
      wailsadapter.SearchNotesRequest.createFrom({
        ...query,
        notebookId: query.notebookId ?? undefined,
      }),
    )
    return {
      ids: (result?.data ?? []).map((note) => note.id),
      terms: (result?.terms ?? []).map(({ field, value }): SearchTerm => ({
        field: field === 'title' ? 'title' : '',
        value,
      })),
    }
  },
  async backlinks(noteId: string): Promise<Backlink[]> {
    const data = (await ListBacklinks({ noteId }))?.data
    return (data ?? []).map((item) => ({
      noteId: item.noteId,
      title: item.title,
      notebookId: item.notebookId ?? null,
      lines: (item.lines ?? []).map(({ line, text }) => ({ line, text })),
    }))
  },
  async createNote(note: Note) {
    return toNote(
      (await CreateNote(wailsadapter.CreateNoteRequest.createFrom(toRaw(note))))
        .data,
    )
  },
  async duplicateNote(id: string) {
    return toNote((await DuplicateNote({ id })).data)
  },
  async saveNoteEdit(id: string, base: NoteText, edit: NoteText) {
    const { data } = await SaveNoteEdit(
      wailsadapter.SaveNoteEditRequest.createFrom({ id, base, edit }),
    )
    return {
      note: toNote(data.note as library.NoteOutputData),
      copy: data.copy ? toNote(data.copy) : null,
    }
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
  async bulkUpdate(ids: string[], op: BulkOp) {
    const request = {
      ids,
      op: { ...op, notebookId: op.notebookId ?? undefined },
    }
    const { data } = await BulkUpdate(
      wailsadapter.BulkUpdateRequest.createFrom(request),
    )
    return ((data.notes ?? []) as library.NoteOutputData[]).map(toNote)
  },
  async bulkRestore(notes: Note[]) {
    await BulkRestore(
      wailsadapter.BulkRestoreRequest.createFrom({ notes: notes.map(toRaw) }),
    )
  },
  reorderNotes: (ids: string[]) => ReorderNotes({ ids }),
}
