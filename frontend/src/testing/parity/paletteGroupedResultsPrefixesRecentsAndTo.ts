import { sleep, q, qa, text, until, setValue, press } from './dom'
import type { ParityContext } from './context'

export const paletteGroupedResultsPrefixesRecentsAndTo = {
  name: 'palette: grouped results, prefixes, recents and to-do toggle',
  run: async ({ library, ui, modal, run }: ParityContext) => {
    const note = library.selectedNote!
    await library.editBody(
      note.id,
      `${note.body}\n\n## Installation\n\n- [ ] Run setup`,
    )
    ui.requestEditorReload()
    await sleep(300)
    await run('quick')
    await until(() => Boolean(q('#quickQuery')))
    const recent = await until(() => text('#quickResults').includes('Recent'))
    setValue('#quickQuery', '@inst')
    const headings = await until(() =>
      text('#quickResults').includes('Installation'),
    )
    press(q('#quickQuery')!, 'Enter')
    await sleep(200)
    await run('quick')
    await until(() => Boolean(q('#quickQuery')))
    setValue('#quickQuery', '[]setup')
    const todos = await until(() => text('#quickResults').includes('Run setup'))
    press(q('#quickQuery')!, 'Enter', { ctrlKey: true })
    const toggled = await until(() =>
      (library.selectedNote?.body ?? '').includes('- [x] Run setup'),
    )
    await run('quick')
    await until(() => Boolean(q('#quickQuery')))
    setValue('#quickQuery', 'note')
    const grouped = await until(
      () =>
        qa('.quick-group').length >= 2 &&
        q<HTMLInputElement>('#quickQuery')?.value === 'note',
    )
    modal.closeQuick()
    setValue('#quickQuery', '')
    return (
      (recent && headings && todos && toggled && grouped) ||
      `${recent}/${headings}/${todos}/${toggled}/${grouped}`
    )
  },
}
