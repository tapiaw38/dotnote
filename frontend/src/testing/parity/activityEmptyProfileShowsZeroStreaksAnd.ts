import { q, qa, text, until } from './dom'
import type { ParityContext } from './context'

export const activityEmptyProfileShowsZeroStreaksAnd = {
  name: 'activity: empty profile shows zero streaks and heatmap',
  run: async ({ library, modal }: ParityContext) => {
    const before = library.library?.activity ?? {}
    library.library!.activity = {}
    modal.open({ kind: 'activity' })
    const opened = await until(() => Boolean(q('#activityHeatmap')))
    const zero =
      text('#currentStreak') === '0' &&
      text('#longestStreak') === '0' &&
      qa('#activityHeatmap rect').length === 52 * 7 &&
      qa('#activityHeatmap rect[data-count="0"]').length === 52 * 7
    modal.close()
    library.library!.activity = before
    return (opened && zero) || `${opened}/${zero}`
  },
}
