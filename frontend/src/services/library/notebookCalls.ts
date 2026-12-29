import {
  AddNotebook,
  CreateNotebookFromTemplate,
  DeleteNotebook,
  RenameNotebook,
  MoveNotebook,
  ReorderNotebook,
  SetNotebookIcon,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import type { Notebook } from '../../types/library'
import { toNotebook } from './mappers'

export const notebookCalls = {
  addNotebook: (book: Notebook) =>
    AddNotebook({ ...book, parentId: book.parentId ?? undefined }),
  setNotebookIcon: (id: string, icon: string | null) =>
    SetNotebookIcon({ id, icon: icon ?? undefined }),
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
  async createFromNotebookTemplate(templateId: string) {
    return toNotebook((await CreateNotebookFromTemplate({ templateId })).data)
  },
  renameNotebook: (id: string, name: string) => RenameNotebook({ id, name }),
  deleteNotebook: (id: string) => DeleteNotebook({ id }),
  moveNotebook: (id: string, parentId: string | null) =>
    MoveNotebook({ id, parentId: parentId ?? undefined }),
}
