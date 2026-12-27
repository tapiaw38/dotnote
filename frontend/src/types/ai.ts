export type AiProvider = {
  id: string
  name: string
  model: string
  fastModel: string
  url: string
  auth: string
  custom: boolean
  configured: boolean
}

export type AiState = {
  active: string
  pending: string
  suggestions: boolean
  linkedContext: boolean
  providers: AiProvider[]
}

export type AiSaveInput = {
  provider: string
  name: string
  url: string
  auth: string
  model: string
  fastModel: string
  key: string
}
