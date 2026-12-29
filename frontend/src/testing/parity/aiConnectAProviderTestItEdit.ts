import { reactive } from 'vue'
import { useAi } from '../../composables/useAi'
import { getEditorBridge } from '../../composables/useCommands'
import { q, text, click, until, setValue, press, byText } from './dom'
import type { ParityContext } from './context'

export const aiConnectAProviderTestItEdit = {
  name: 'ai: connect a provider, test it, edit a selection and use suggestions',
  run: async ({
    library,
    firstLine,
    cmContent,
    noteByTitle,
  }: ParityContext) => {
    const ai = reactive(useAi())
    await ai.save({
      provider: '__new__',
      name: 'Mock',
      url: 'http://127.0.0.1:8777/v1',
      auth: 'bearer',
      model: 'gpt-mock',
      fastModel: 'gpt-fast',
      key: 'fake-key',
    })
    const connected = await until(() => Boolean(ai.activeProvider), 8000)
    const id = ai.activeProvider?.id ?? ''
    await ai.test(id)
    const tested = ai.status.startsWith('Connection successful')
    await library.openNote(noteByTitle('Today')!.id)
    await until(() => firstLine().startsWith('## Notes for today'))
    getEditorBridge()?.command('selectAll')
    press(cmContent(), 'Enter', { ctrlKey: true })
    await until(() => Boolean(q('#aiInstruction')))
    setValue('#aiInstruction', 'Rename the heading')
    click(byText('#workspaceContent button', 'Generate'))
    const generated = await until(
      () => text('.ai-result').startsWith('REWRITTEN'),
      8000,
    )
    click(byText('#workspaceContent button', 'Replace selection'))
    const applied = await until(() => firstLine().startsWith('REWRITTEN'))
    await ai.setSuggestions(true)
    const enabled = ai.suggestionsOn
    getEditorBridge()?.typeText('\nSee also')
    const ghost = await until(() => Boolean(q('.ai-ghost')), 8000)
    press(cmContent(), 'Tab')
    const accepted = await until(() =>
      (library.selectedNote?.body ?? '').includes('suggested text'),
    )
    getEditorBridge()?.typeText('\nAnd also')
    const ghostAgain = await until(() => Boolean(q('.ai-ghost')), 8000)
    press(cmContent(), 'Escape')
    const dismissed = await until(() => !q('.ai-ghost'))
    await ai.setSuggestions(false)
    return (
      (connected &&
        tested &&
        generated &&
        applied &&
        enabled &&
        ghost &&
        accepted &&
        ghostAgain &&
        dismissed) ||
      `${connected}/${tested}/${generated}/${applied}/${enabled}/${ghost}/${accepted}/${ghostAgain}/${dismissed} status=${ai.status}`
    )
  },
}
