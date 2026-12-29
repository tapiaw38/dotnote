import { sleep, text, click, setValue } from './dom'

export const sidebarNotebookFilterKeepsTheAncestryOf = {
  name: 'sidebar: notebook filter keeps the ancestry of a match',
  run: async () => {
    click('#searchNotebooks')
    setValue('#filterNotebooks', 'Drafts')
    await sleep(250)
    const shown = text('#notebooks')
    setValue('#filterNotebooks', '')
    click('#searchNotebooks')
    return (
      ['Projects', 'Writing', 'Drafts'].every((name) => shown.includes(name)) ||
      shown
    )
  },
}
