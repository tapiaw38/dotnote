import { q, text, click, until } from './dom'
import type { AgentContext } from './context'

const name = 'pending proposal queue visible while collapsed'

export const pendingProposalQueueVisibleWhileCollapsed = {
  name,
  run: async ({ gate, check }: AgentContext) => {
    await check(name, async () => {
      click('#agentToggle')
      await until(
        () => q('#agentToggle')?.getAttribute('aria-expanded') === 'false',
      )
      const visible =
        (q('#agentReview')?.getBoundingClientRect().height ?? 0) > 0
      return (
        (visible && text('#agentReviewLabel') === 'Review 1 proposal') ||
        text('#agentReviewLabel')
      )
    })
    await gate('queue')
  },
}
