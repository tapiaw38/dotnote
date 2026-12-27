import { ProfilePath, SetDragText } from '../../../wailsjs/go/wailsadapter/App'
import {
  BrowserOpenURL,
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

const rejectedByRuntime = /[;|`$\\<>*{}[\]()~!\s]/g

const percentEncoded = (value: string) =>
  `%${value.charCodeAt(0).toString(16).padStart(2, '0').toUpperCase()}`

function acceptedByRuntime(address: string) {
  const [, origin = '', rest = address] =
    /^(https?:\/\/[^/?#]*)(.*)$/i.exec(address) ?? []
  return origin + rest.replace(rejectedByRuntime, percentEncoded)
}

export const desktopService = {
  openExternal: (address: string) => BrowserOpenURL(acceptedByRuntime(address)),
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
