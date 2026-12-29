import { sleep, q, text, click, until, pickSetup } from './dom'
import type { AgentContext } from './context'

const name = 'enable with one notebook and proposals'

export const enableWithOneNotebookAndProposals = {
  name,
  run: async ({ library, gate, check, closePrefs }: AgentContext) => {
    await check(name, async () => {
      const projects = library.notebooks.find(
        (book) => book.name === 'Projects',
      )
      click(`#agentBooks input[value="${projects?.id}"]`)
      click('#agentWrites')
      click('#agentRestore')
      click('#enableAgent')
      if (!(await until(() => Boolean(q('#agentCommand'))))) return 'no command'
      const profile = (q('#agentCommand')?.textContent ?? '').match(
        /--user-data-dir '([^']+)'/,
      )?.[1]
      const codex = text('#agentCommand')
      await pickSetup('Claude Code')
      await sleep(100)
      const claude = text('#agentCommand')
      await pickSetup('Other MCP client (stdio command)')
      await sleep(100)
      const stdio = text('#agentCommand')
      await pickSetup('Codex')
      await sleep(100)
      return (
        (codex.startsWith(
          'codex mcp add dotnote -- dotnote mcp --user-data-dir ',
        ) &&
          claude.startsWith(
            'claude mcp add dotnote --scope user -- dotnote mcp --user-data-dir ',
          ) &&
          stdio.startsWith('dotnote mcp --user-data-dir ') &&
          Boolean(profile) &&
          text('#agentMessage').includes('restored on launch')) ||
        `${codex} | ${claude} | ${stdio} | ${text('#agentMessage')}`
      )
    })
    q('#agentMessage')?.scrollIntoView({ block: 'end' })
    await gate('prefs-on')
    await closePrefs()
  },
}
