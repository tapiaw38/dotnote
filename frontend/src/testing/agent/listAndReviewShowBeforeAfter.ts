import { q, text, click, until } from './dom'
import type { AgentContext } from './context'

const name = 'list and review show before/after'

export const listAndReviewShowBeforeAfter = {
  name,
  run: async ({ gate, check, openQueue, reviewFirst }: AgentContext) => {
    await check(name, async () => {
      if (!(await openQueue())) return 'queue'
      const listed = text('#workspaceContent')
      await gate('proposals-list')
      if (!(await reviewFirst())) return 'review'
      const diff = text('.agent-diff')
      return (
        (listed.includes('Weekend project') &&
          listed.includes('Edit') &&
          diff.includes('Collect ideas') &&
          diff.includes('- [ ] Review ideas')) ||
        `${listed} | ${diff}`
      )
    })
    await gate('review')
    click('#closeWorkspace')
    await until(() => !q('#workspaceDialog'))
  },
}
