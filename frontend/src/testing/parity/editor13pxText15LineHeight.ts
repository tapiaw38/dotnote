import { style } from './dom'

export const editor13pxText15LineHeight = {
  name: 'editor: 13px text, 1.5 line height, larger headings',
  run: async () => {
    const body = style('.cm-scroller')
    return (
      (body.fontSize === '13px' &&
        body.lineHeight === '19.5px' &&
        style('.dn-md-h1').fontSize === '23.4px') ||
      `${body.fontSize}/${body.lineHeight}/${style('.dn-md-h1').fontSize}`
    )
  },
}
