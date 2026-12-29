import { style } from './dom'

export const toolbarUsesBundledSvgIcons = {
  name: 'toolbar uses bundled SVG icons',
  run: async () => {
    const mask =
      style('#openSettings .ui-icon').getPropertyValue('-webkit-mask-image') ||
      style('#openSettings .ui-icon').getPropertyValue('mask-image')
    return (mask && mask !== 'none') || `mask=${mask}`
  },
}
