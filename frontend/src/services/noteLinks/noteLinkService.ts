import { NoteLinksReady } from '../../../wailsjs/go/wailsadapter/App'
import { EventsOn } from '../../../wailsjs/runtime/runtime'
import type { ExternalNoteLinkEvent } from '../../types/noteLinks'

function event(value: unknown): ExternalNoteLinkEvent | null {
  if (!value || typeof value !== 'object') return null
  if (!('link' in value) || !('sequence' in value)) return null
  if (typeof value.link !== 'string' || typeof value.sequence !== 'number')
    return null
  if (value.link.length > 8192 || !Number.isSafeInteger(value.sequence))
    return null
  return { link: value.link, sequence: value.sequence }
}

export const noteLinkService = {
  async ready(): Promise<ExternalNoteLinkEvent | null> {
    return event(await NoteLinksReady())
  },
  onOpen(callback: (value: ExternalNoteLinkEvent) => void) {
    return EventsOn('note:open', (raw: unknown) => {
      const value = event(raw)
      if (value) callback(value)
    })
  },
}
