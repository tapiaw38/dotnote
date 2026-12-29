import { sleep, text, click, until, setValue, buttonByText } from './dom'
import type { AgentContext } from './context'

const name = 'stale proposal refused after a local edit'

export const staleProposalRefusedAfterALocalEdit = {
  name,
  run: async ({
    library,
    gate,
    check,
    rowFor,
    openQueue,
    reviewFirst,
  }: AgentContext) => {
    await check(name, async () => {
      click(rowFor('Weekend project'))
      await until(() => library.selectedNote?.title === 'Weekend project')
      setValue('#title', 'Weekend project edited')
      await until(() => library.saveStatus === 'saved')
      await sleep(500)
      if (!(await openQueue())) return 'queue'
      await reviewFirst()
      click(buttonByText('Accept change'))
      await until(() => /stale|changed/i.test(text('#workspaceContent')), 4000)
      return (
        /stale|changed/i.test(text('#workspaceContent')) ||
        text('#workspaceContent')
      )
    })
    await gate('stale')
  },
}
