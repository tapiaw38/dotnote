import { getEditorBridge } from '../../composables/useCommands'
import { sleep, q, click, until } from './dom'
import type { ParityContext } from './context'

export const linksLineRangeLinkOpensWithLines = {
  name: 'links: line range link opens with lines selected',
  run: async ({ library, ui }: ParityContext) => {
    await library.showAllNotes()
    const source = library.activeNotes[0]
    const target = library.activeNotes.find((n) => n.id !== source.id)!
    await library.openNote(source.id)
    await library.editBody(
      source.id,
      `${source.body}\n\n[Line range](dotnote:${target.id}#L1-L2)`,
    )
    ui.requestEditorReload()
    await sleep(250)
    ui.view = 'split'
    const anchor = await until(() => Boolean(q('#preview a[href*="#L1-L2"]')))
    if (!anchor) return 'link not rendered'
    click(q('#preview a[href*="#L1-L2"]'))
    const opened = await until(() => library.noteId === target.id)
    await until(() => Boolean(getEditorBridge()?.captureRange()?.text), 4000)
    const selected = getEditorBridge()?.captureRange()
    ui.view = 'edit'
    return (
      (opened && (selected?.text?.length ?? 0) > 0) ||
      `${opened}/${selected?.text ?? ''}`
    )
  },
}
