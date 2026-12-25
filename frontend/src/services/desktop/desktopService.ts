import { ProfilePath, SetDragText } from '../../../wailsjs/go/wailsadapter/App'
import {
  EventsEmit,
  OnFileDrop,
  OnFileDropOff,
  Quit,
  WindowFullscreen,
  WindowIsFullscreen,
  WindowIsMaximised,
  WindowMinimise,
  WindowToggleMaximise,
  WindowUnfullscreen,
} from '../../../wailsjs/runtime/runtime'

export const desktopService = {
  emit: (event: string, payload: unknown) => EventsEmit(event, payload),
  isCaptureWindow: () => {
    const host = window as unknown as {
      go?: { wailsadapter?: Record<string, unknown> }
    }
    const bindings = Object.keys(host.go?.wailsadapter ?? {})
    return bindings.includes('CaptureAPI') && !bindings.includes('App')
  },
  profilePath: () => ProfilePath(),
  setDragText: (text: string) => SetDragText({ text }),
  isMaximized: () => WindowIsMaximised(),
  minimize: () => WindowMinimise(),
  toggleMaximize: () => WindowToggleMaximise(),
  quit: () => Quit(),
  toggleFullscreen: async () =>
    (await WindowIsFullscreen()) ? WindowUnfullscreen() : WindowFullscreen(),
  onFileDrop: (callback: (x: number, y: number, paths: string[]) => void) => {
    OnFileDrop(callback, true)
    return () => OnFileDropOff()
  },
  offFileDrop: () => OnFileDropOff(),
}
