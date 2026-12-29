import { sleep, q, qa, text, click, until, byText } from './dom'

export const listSortByMenuUpdatesTheOrder = {
  name: 'list: Sort by menu updates the order preference',
  run: async () => {
    click('#sortNote')
    await until(() => qa('.dn-select-option').length > 0)
    click(byText('.dn-select-option', 'Title: A → Z'))
    const sorted = await until(
      () =>
        text('#sortSummary') === 'Title A–Z' &&
        q('#sortNote')!.title === 'Title: A → Z',
    )
    click('#sortNote')
    await until(() => qa('.dn-select-option').length > 0)
    click(byText('.dn-select-option', 'Date Updated: New → Old'))
    await sleep(500)
    return sorted
  },
}
