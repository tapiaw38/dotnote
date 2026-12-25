import { SetCaptureNotebook } from '../../../wailsjs/go/wailsadapter/App'
import { EventsOn } from '../../../wailsjs/runtime/runtime'

export const captureHostService = {
  setNotebook(id: string | null) {
    return SetCaptureNotebook({ notebookId: id ?? undefined })
  },
  onSaved(callback: () => void) {
    return EventsOn('capture:saved', callback)
  },
}
