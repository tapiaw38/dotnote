import {
  CreateNoteFromTemplate,
  ListNotebookTemplates,
  ListTemplates,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { wailsadapter } from '../../../wailsjs/go/models'
import type { TemplateEntry } from '../../types/templates'
import type { NotebookTemplateOption } from '../../types/library'
import { toNote } from './toNote'

export const templateCalls = {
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
  async notebookTemplates(): Promise<NotebookTemplateOption[]> {
    const { data } = await ListNotebookTemplates()
    return (data ?? []).map((item) => ({
      id: item.id,
      title: item.title,
      description: item.description ?? '',
    }))
  },
}
