import { sleep, q, qa, text } from './dom'
import type { AgentContext } from './context'

const name = 'restored: same access, no connections or proposals'

export const restoredSameAccessNoConnectionsOrProposals = {
  name,
  run: async ({ library, gate, check, openPrefs }: AgentContext) => {
    await check(name, async () => {
      await sleep(800)
      await openPrefs()
      const projects = library.notebooks.find(
        (book) => book.name === 'Projects',
      )
      const boxes = qa('#agentBooks input').filter(
        (box) => (box as HTMLInputElement).checked,
      )
      return (
        (text('#agentSummary') === 'No agents connected' &&
          !q('#agentReview') &&
          text('#enableAgent') === 'Update access' &&
          (q<HTMLInputElement>('#agentWrites')?.checked ?? false) &&
          (q<HTMLInputElement>('#agentRestore')?.checked ?? false) &&
          boxes.length === 1 &&
          (boxes[0] as HTMLInputElement).value === projects?.id &&
          Boolean(q('#agentCommand'))) ||
        `${text('#agentSummary')} ${text('#enableAgent')} ${boxes.length}`
      )
    })
    q('#agentMessage')?.scrollIntoView({ block: 'end' })
    await gate('restored')
    await gate('reconnect')
  },
}
