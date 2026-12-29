import { q } from './dom'

export const editorMarkdownSyntaxStylesAreRendered = {
  name: 'editor: Markdown syntax styles are rendered',
  run: async () => Boolean(q('.dn-md-h1') && q('.dn-md-inline-code')),
}
