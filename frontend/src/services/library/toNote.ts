import type { library } from '../../../wailsjs/go/models'
import type { Note, NoteOrigin, NoteStatus } from '../../types/library'

export function toNote(raw: library.NoteOutputData): Note {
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
    ...(raw.origin && { origin: { ...raw.origin } as NoteOrigin }),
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
