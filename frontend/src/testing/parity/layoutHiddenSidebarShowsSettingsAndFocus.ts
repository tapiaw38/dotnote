import { sleep, q, click } from './dom'

export const layoutHiddenSidebarShowsSettingsAndFocus = {
  name: 'layout: hidden sidebar shows settings and focus mode leaves them to the menu',
  run: async () => {
    click('#toggleSidebar')
    await sleep(500)
    const first =
      q('#settingsCompact')!.offsetWidth > 0 &&
      (q('#resizeSidebar')?.offsetWidth ?? 0) === 0
    click('#toggleSidebar')
    await sleep(500)
    click('#toggleFocus')
    await sleep(500)
    const second =
      q('#settingsCompact')!.offsetWidth === 0 &&
      (q('#resizeList')?.offsetWidth ?? 0) === 0
    click('#toggleFocus')
    await sleep(300)
    return (first && second) || `${first}/${second}`
  },
}
