export type TextDiffKind = 'added' | 'removed' | 'same'

export type TextDiffBlock = {
  kind: TextDiffKind
  text: string
}

export type TextDiffSection = {
  line: number
  blocks: TextDiffBlock[]
}

export type RevisionDiffRequest = {
  beforeTitle: string
  afterTitle: string
  beforeBody: string
  afterBody: string
}

export type RevisionDiffResult = {
  title: TextDiffSection[]
  pages: TextDiffSection[][]
  fullPages: string[]
  coarse: boolean
}
