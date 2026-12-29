import { q, qa, click, until, byText } from './dom'

export const noteMenuDuplicateWithoutReplacingTheSource = {
  name: 'note menu: duplicate without replacing the source',
  run: async () => {
    const title = q<HTMLInputElement>('#title')!.value
    q('.note-item.selected')!.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
    await until(() => Boolean(byText('#workspaceContent button', 'Duplicate')))
    click(byText('#workspaceContent button', 'Duplicate'))
    const copy = await until(
      () => q<HTMLInputElement>('#title')?.value === `${title} (copy)`,
    )
    return (
      (copy &&
        qa('.note-item-title').some((item) =>
          item.textContent?.endsWith(title),
        )) ||
      String(copy)
    )
  },
}
