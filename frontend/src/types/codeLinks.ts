export type CodeEditorSettings = {
  editor: string
  terminal: string
  command: string
}

export type CodeEditorOptions = {
  settings: CodeEditorSettings
  editors: string[]
  terminals: string[]
}
