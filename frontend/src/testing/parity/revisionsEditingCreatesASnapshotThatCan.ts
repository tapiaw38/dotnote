import { getEditorBridge } from '../../composables/useCommands'
import { sleep, click, until, byText } from './dom'
import type { ParityContext } from './context'

export const revisionsEditingCreatesASnapshotThatCan = {
  name: 'revisions: editing creates a snapshot that can be restored',
  run: async ({ run, firstLine }: ParityContext) => {
    getEditorBridge()?.insert('Temporary edit ')
    await sleep(1500)
    await run('revisions')
    await until(() => Boolean(byText('#workspaceContent button', 'View')))
    click(byText('#workspaceContent button', 'View'))
    await until(() =>
      Boolean(byText('#workspaceContent button', 'Restore this version')),
    )
    click(byText('#workspaceContent button', 'Restore this version'))
    return until(() => firstLine() === '## Attendees')
  },
}
