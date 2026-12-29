import {
  IndexStatus,
  LoadLibrary,
} from '../../../wailsjs/go/wailsadapter/LibraryAPI'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import type { Library, LibraryTemplate } from '../../types/library'
import { toNote } from './toNote'
import { toNotebook } from './mappers'

export const libraryCalls = {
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
  onChanged: (callback: () => void): (() => void) =>
    EventsOn('library:changed', callback),
  onIndexDisabled: (callback: (message: string) => void): (() => void) =>
    EventsOn('index:disabled', callback),
  indexStatus: async () => (await IndexStatus()).data,
}
