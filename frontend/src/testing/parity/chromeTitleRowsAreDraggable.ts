import { style } from './dom'

export const chromeTitleRowsAreDraggable = {
  name: 'chrome: title rows are draggable',
  run: async () =>
    style('.editor-toolbar').getPropertyValue('--wails-draggable').trim() ===
      'drag' &&
    style('.list-top').getPropertyValue('--wails-draggable').trim() === 'drag',
}
