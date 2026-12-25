import {
  DeleteTemplate,
  SaveTemplate,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { wailsadapter } from '../../../wailsjs/go/models'
import type { LibraryTemplate } from '../../types/library'

export const templateService = {
  save: (template: LibraryTemplate) =>
    SaveTemplate(wailsadapter.SaveTemplateRequest.createFrom(template)),
  remove: (id: string) => DeleteTemplate({ id }),
}

export type TemplateService = typeof templateService
