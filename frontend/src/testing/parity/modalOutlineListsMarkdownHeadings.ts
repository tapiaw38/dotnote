import { text, until } from './dom'
import type { ParityContext } from './context'

export const modalOutlineListsMarkdownHeadings = {
  name: 'modal: outline lists Markdown headings',
  run: async ({ run }: ParityContext) => {
    await run('outline')
    return until(() => text('#workspaceContent').includes('A small plan'))
  },
}
