import {
  Configure,
  RegenerateToken,
  State,
} from '../../../wailsjs/go/wailsadapter/HTTPAPI'
import type { HttpApiConfig, HttpApiState } from '../../types/httpApi'

type RawState = Awaited<ReturnType<typeof State>>['data']

const toState = (raw: RawState): HttpApiState => ({
  enabled: raw.enabled === true,
  running: raw.running === true,
  port: raw.port,
  readOnly: raw.readOnly === true,
  addr: raw.addr ?? '',
  token: raw.token ?? '',
})

export const httpApiService = {
  state: async () => toState((await State()).data),
  configure: async (config: HttpApiConfig) =>
    toState((await Configure(config)).data),
  regenerateToken: async () => toState((await RegenerateToken()).data),
}

export type HttpApiService = typeof httpApiService
