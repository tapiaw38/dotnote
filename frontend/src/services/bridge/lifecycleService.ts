import { App } from '@capacitor/app'
import { SystemBars, SystemBarsStyle } from '@capacitor/core'

const watch = (add: Promise<{ remove: () => Promise<void> }>) => () =>
  void add.then((handle) => handle.remove())

export const lifecycleService = {
  onBack: (callback: () => void) =>
    watch(App.addListener('backButton', callback)),
  onPause: (callback: () => void) => watch(App.addListener('pause', callback)),
  onResume: (callback: () => void) =>
    watch(App.addListener('resume', callback)),
  minimize: () => App.minimizeApp(),
  setBars: (dark: boolean) =>
    SystemBars.setStyle({
      style: dark ? SystemBarsStyle.Dark : SystemBarsStyle.Light,
    }),
}
