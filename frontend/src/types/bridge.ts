export type Listener = (...values: unknown[]) => void

export type CoreEvent = { name: string; payload: string }

export type MobileCore = {
  call: (options: {
    requestId: string
    method: string
    request: string
  }) => Promise<{ response: string }>
  capabilities: () => Promise<{ domains: string[] }>
  addListener: (
    name: 'coreEvent',
    listener: (event: CoreEvent) => void,
  ) => Promise<unknown>
}
