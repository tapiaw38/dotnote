import { sleep, qa, text, until, setValue } from './dom'

export const searchQualifiersFilterTheList = {
  name: 'search: qualifiers filter the list',
  run: async () => {
    setValue('#search', 'tag:ideas status:"On hold"')
    const ok = await until(
      () =>
        qa('#noteList .note-item').length === 1 &&
        text('#noteList').includes('Weekend project'),
    )
    setValue('#search', '')
    await sleep(400)
    return ok
  },
}
