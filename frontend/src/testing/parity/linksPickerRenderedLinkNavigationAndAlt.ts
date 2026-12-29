import { q, click, until, press, byText } from './dom'
import type { ParityContext } from './context'

export const linksPickerRenderedLinkNavigationAndAlt = {
  name: 'links: picker, rendered link, navigation and Alt+Left/Right',
  run: async ({ library, ui, run }: ParityContext) => {
    const source = library.selectedNote!.title
    await run('link')
    await until(() =>
      Boolean(byText('#workspaceContent button', 'Insert link')),
    )
    click(byText('#workspaceContent button', 'Insert link'))
    ui.view = 'split'
    const rendered = await until(() =>
      Boolean(q('#preview a[href^="dotnote:"]')),
    )
    click('#preview a[href^="dotnote:"]')
    const moved = await until(
      () => q<HTMLInputElement>('#title')?.value !== source,
    )
    press(document, 'ArrowLeft', { altKey: true })
    const back = await until(
      () => q<HTMLInputElement>('#title')?.value === source,
    )
    press(document, 'ArrowRight', { altKey: true })
    const forward = await until(
      () => q<HTMLInputElement>('#title')?.value !== source,
    )
    ui.view = 'edit'
    return (
      (rendered && moved && back && forward) ||
      `${rendered}/${moved}/${back}/${forward}`
    )
  },
}
