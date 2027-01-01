import { App } from '@capacitor/app'
import { Browser } from '@capacitor/browser'
import { registerPlugin } from '@capacitor/core'
import type { Listener, MobileCore } from '../../types/bridge'
import { toBase64 } from '../../utils/base64'
import { setCapabilities } from './capabilities'

const core = registerPlugin<MobileCore>('DotnoteCore')
const mobileApis = [
  'App',
  'LibraryAPI',
  'SettingsAPI',
  'UIStateAPI',
  'MarkdownAPI',
  'AttachmentAPI',
  'AIAPI',
  'AccountAPI',
  'CloudSyncAPI',
  'WebPageAPI',
]
const listeners = new Map<string, Set<Listener>>()

function emit(name: string, values: unknown[]) {
  for (const listener of [...(listeners.get(name) ?? [])]) listener(...values)
}

function listen(name: string, listener: Listener, limit: number) {
  let left = limit
  const entry: Listener = (...values) => {
    if (left > 0 && --left === 0) listeners.get(name)?.delete(entry)
    listener(...values)
  }
  const group = listeners.get(name) ?? new Set<Listener>()
  listeners.set(name, group.add(entry))
  return () => void group.delete(entry)
}

function encode(api: string, method: string, values: unknown[]) {
  if (api !== 'AttachmentAPI' || method !== 'AddAttachment')
    return JSON.stringify(values)
  const [file] = values as [{ name: string; data: number[] }]
  return JSON.stringify([{ name: file.name, data: toBase64(file.data) }])
}

async function call(api: string, method: string, values: unknown[]) {
  const { response } = await core.call({
    requestId: crypto.randomUUID(),
    method: `${api}.${method}`,
    request: encode(api, method, values),
  })
  const envelope = JSON.parse(response) as { data?: unknown; code?: string }
  if (envelope.code) throw response
  return envelope.data
}

const members = <T>(read: (name: string) => T) =>
  new Proxy({} as Record<string, T>, {
    get: (_, name) => (typeof name === 'string' ? read(name) : undefined),
  })

const bindings = {
  wailsadapter: members((api) =>
    members(
      (method) =>
        (...values: unknown[]) =>
          call(api, method, values),
    ),
  ),
}

const runtime: Record<string, (...values: never[]) => unknown> = {
  EventsOnMultiple: listen,
  EventsOff: (...names: string[]) =>
    names.forEach((name) => listeners.delete(name)),
  EventsOffAll: () => listeners.clear(),
  EventsEmit: (name: string, ...values: unknown[]) => emit(name, values),
  BrowserOpenURL: (url: string) => void Browser.open({ url }),
  ClipboardSetText: async (text: string) => {
    await globalThis.navigator.clipboard.writeText(text)
    return true
  },
  ClipboardGetText: () => globalThis.navigator.clipboard.readText(),
  Quit: () => void App.exitApp(),
}

export async function installMobileHost() {
  const host = window as unknown as Record<string, unknown>
  if (import.meta.env.DEV && host.go) {
    setCapabilities(mobileApis)
    return
  }
  setCapabilities(mobileApis)
  host.go = bindings
  host.runtime = members((name) => runtime[name] ?? (() => undefined))
  await core.addListener('coreEvent', ({ name, payload }) =>
    emit(name, JSON.parse(payload) as unknown[]),
  )
  setCapabilities((await core.capabilities()).domains)
}
