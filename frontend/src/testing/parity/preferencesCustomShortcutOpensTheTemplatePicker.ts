import { sleep, q, qa, text, click, until, press } from './dom'
import type { ParityContext } from './context'

export const preferencesCustomShortcutOpensTheTemplatePicker = {
  name: 'preferences: custom shortcut opens the template picker',
  run: async ({ modal }: ParityContext) => {
    modal.open({ kind: 'preferences', tab: 'keyboard' })
    await until(() => Boolean(q('#shortcutFields input')))
    const field = qa('#shortcutFields input')[1] as HTMLInputElement
    field.value = 'Ctrl+G'
    field.dispatchEvent(new Event('input', { bubbles: true }))
    click('#saveShortcuts')
    const saved = await until(
      () => text('#themeMessage') === 'Shortcuts saved.',
    )
    modal.close()
    await sleep(300)
    press(document, 'G', { ctrlKey: true })
    const opened = await until(
      () => text('#workspaceTitle') === 'New note from template',
    )
    modal.close()
    modal.open({ kind: 'preferences', tab: 'keyboard' })
    await until(() => Boolean(q('#resetShortcuts')))
    click('#resetShortcuts')
    await sleep(600)
    return (saved && opened) || `${saved}/${opened}`
  },
}
