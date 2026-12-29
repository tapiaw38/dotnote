import { sleep, style } from './dom'
import type { ParityContext } from './context'

export const themeLightAndDarkAppearance = {
  name: 'theme: light and dark appearance',
  run: async ({ setTheme }: ParityContext) => {
    setTheme('light')
    await sleep(300)
    const light =
      style('.sidebar').backgroundColor === 'rgb(244, 244, 246)' &&
      getComputedStyle(document.documentElement).colorScheme === 'light'
    setTheme('dark')
    await sleep(300)
    const dark =
      style('.sidebar').backgroundColor === 'rgb(23, 23, 23)' &&
      getComputedStyle(document.documentElement).colorScheme === 'dark'
    setTheme('system')
    return (light && dark) || `${light}/${dark}`
  },
}
