import { sleep, qa, text, click, setValue } from './dom'

export const sidebarTagFilterNarrowsTagsNotThe = {
  name: 'sidebar: tag filter narrows tags, not the note list',
  run: async () => {
    const before = qa('#noteList .note-item').length
    click('#searchTags')
    setValue('#filterTags', 'idea')
    await sleep(250)
    const ok =
      text('#tags').includes('ideas') &&
      !text('#tags').includes('api') &&
      qa('#noteList .note-item').length === before
    setValue('#filterTags', '')
    click('#searchTags')
    return ok
  },
}
