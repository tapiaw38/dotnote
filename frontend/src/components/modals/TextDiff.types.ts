import type { TextDiffSection } from '../../types/diff'

export type TextDiffProps = {
  sections: TextDiffSection[]
  showLineNumbers?: boolean
}
