import { sleep, q, press } from './dom'
import type { ParityContext } from './context'

export const viewDistractionFreeHidesPanesAndEsc = {
  name: 'view: distraction free hides panes and Esc restores sizes',
  run: async ({ ui }: ParityContext) => {
    const before = {
      sidebar: (q('.sidebar') as HTMLElement).getBoundingClientRect().width,
      list: (q('.list-pane') as HTMLElement).getBoundingClientRect().width,
    }
    ui.toggleDistractionFree()
    await sleep(200)
    const hidden =
      q('.app')!.classList.contains('distraction-free') &&
      getComputedStyle(q('.sidebar')!).display === 'none' &&
      getComputedStyle(q('.list-pane')!).display === 'none'
    press(document, 'Escape')
    await sleep(200)
    const restored =
      !q('.app')!.classList.contains('distraction-free') &&
      Math.abs(
        (q('.sidebar') as HTMLElement).getBoundingClientRect().width -
          before.sidebar,
      ) < 1 &&
      Math.abs(
        (q('.list-pane') as HTMLElement).getBoundingClientRect().width -
          before.list,
      ) < 1
    return (hidden && restored) || `${hidden}/${restored}`
  },
}
