import { q, text, click, until, setValue, byText } from './dom'
import type { ParityContext } from './context'

export const templatesSaveAsTemplateThenListIt = {
  name: 'templates: save as template then list it',
  run: async ({ run }: ParityContext) => {
    await run('saveTemplate')
    await until(() => Boolean(q('#templateName')))
    setValue('#templateName', 'My meetings')
    click(byText('#workspaceContent button', 'Save template'))
    return until(() => text('.template-picker-list').includes('My meetings'))
  },
}
