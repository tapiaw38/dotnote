export type TemplateMeta = {
  title?: string
  description?: string
  tags?: string[]
  notebook?: string
  status?: string
}

export type TemplateEntry = {
  id: string
  title: string
  body: string
  category?: string
  status?: string
  meta?: TemplateMeta
  agentInstructions?: string
  custom: boolean
}
