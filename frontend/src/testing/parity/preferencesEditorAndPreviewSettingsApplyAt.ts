import { sleep, q, qa, text, style, click, until } from './dom'
import type { ParityContext } from './context'

export const preferencesEditorAndPreviewSettingsApplyAt = {
  name: 'preferences: editor and preview settings apply at once',
  run: async ({ ui, modal, editor }: ParityContext) => {
    modal.open({ kind: 'preferences', tab: 'editor' })
    await until(() => Boolean(q('#editorFontSize')))
    q<HTMLInputElement>('#editorFontSize')!.value = '19'
    q<HTMLInputElement>('#editorFontSize')!.dispatchEvent(
      new Event('change', { bubbles: true }),
    )
    click('#editorWrap')
    const applied = await until(
      () =>
        style('.cm-scroller').fontSize === '19px' &&
        !q('.cm-content')!.classList.contains('cm-lineWrapping'),
    )
    click('#editorCompactAppearance')
    const compact = await until(
      () => text('#themeMessage') === 'Compact editor applied.',
    )
    click('#editorStatusBars')
    const bars = await until(() => (q('.editor-foot')?.offsetHeight ?? 0) > 0)
    click('#editorStatusBars')
    click('#editorWrap')
    modal.close()
    ui.view = 'split'
    modal.open({ kind: 'preferences', tab: 'preview' })
    if (!(await until(() => Boolean(q('#previewFontSize')))))
      throw new Error(
        `no preview tab: current=${JSON.stringify(modal.current)} dialogs=${qa(
          'dialog',
        )
          .map((d) => `${d.id}:${(d as HTMLDialogElement).open}`)
          .join()} text=${text('#settingsDialog').slice(0, 120)}`,
      )
    q<HTMLInputElement>('#previewFontSize')!.value = '17'
    q<HTMLInputElement>('#previewFontSize')!.dispatchEvent(
      new Event('change', { bubbles: true }),
    )
    const preview = await until(
      () =>
        style('#preview').fontSize === '17px' &&
        style('.cm-scroller').fontSize === '19px',
    )
    q<HTMLInputElement>('#previewFontSize')!.value = '15'
    q<HTMLInputElement>('#previewFontSize')!.dispatchEvent(
      new Event('change', { bubbles: true }),
    )
    await sleep(500)
    modal.close()
    await editor.updateSettings({ fontSize: 13 })
    ui.view = 'edit'
    return (
      (applied && compact && bars && preview) ||
      `${applied}/${compact}/${bars}/${preview} size=${style('.cm-scroller').fontSize} content=${q('.cm-content')?.className} pv=${style('#preview').fontSize} host=${q('#body')?.getAttribute('style')}`
    )
  },
}
