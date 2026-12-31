export type CodeEditorSettings = {
  editor: string
  terminal: string
  command: string
}

export type CodeFolder = {
  folder: string
  linked: boolean
  inherited: boolean
}

export type CodeEditorOptions = {
  settings: CodeEditorSettings
  editors: string[]
  terminals: string[]
}
