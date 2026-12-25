export type HttpApiState = {
  enabled: boolean
  running: boolean
  port: number
  readOnly: boolean
  addr: string
  token: string
}

export type HttpApiConfig = {
  enabled: boolean
  port: number
  readOnly: boolean
}
