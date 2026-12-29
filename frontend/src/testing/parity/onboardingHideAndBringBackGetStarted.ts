import { q, text, click, until } from './dom'
import type { ParityContext } from './context'

export const onboardingHideAndBringBackGetStarted = {
  name: 'onboarding: hide and bring back Get started',
  run: async ({ run }: ParityContext) => {
    click('#hideGuide')
    const hidden = await until(() => !q('#getStarted'))
    await run('gettingStarted')
    const shown = await until(
      () =>
        Boolean(q('#getStarted')) &&
        text('#workspaceTitle') === 'Get started with Dotnote',
    )
    return (hidden && shown) || `${hidden}/${shown}`
  },
}
