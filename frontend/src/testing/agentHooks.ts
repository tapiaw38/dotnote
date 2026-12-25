import { reactive } from 'vue'
import { useLibrary } from '../composables/useLibrary'
import { useNoteList } from '../composables/useNoteList'
import { useNoteSave } from '../composables/useNoteSave'
import { useAgent } from '../composables/useAgent'
import { uiStateService } from '../services/uiState/uiStateService'
import { useModalStore } from '../stores/modalStore'
import { errorMessage } from '../utils/errors'

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))
const q = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)
const qa = (selector: string) => [
  ...document.querySelectorAll<HTMLElement>(selector),
]
const text = (selector: string) => q(selector)?.textContent?.trim() ?? ''
const click = (target: string | HTMLElement | null | undefined) =>
  (typeof target === 'string' ? q(target) : target)?.click()

async function until(condition: () => boolean, ms = 8000) {
  const end = Date.now() + ms
  while (Date.now() < end) {
    if (condition()) return true
    await sleep(80)
  }
  return false
}

function setValue(selector: string, value: string, type = 'input') {
  const input = q<HTMLInputElement | HTMLSelectElement>(selector)
  if (!input) throw new Error(`missing ${selector}`)
  input.value = value
  input.dispatchEvent(new Event(type, { bubbles: true }))
}

async function pickSetup(label: string) {
  click('#agentCommands .dn-select')
  await until(() => qa('.dn-select-option').length > 0)
  click(
    qa('.dn-select-option').find(
      (option) => option.textContent?.trim() === label,
    ),
  )
  await sleep(150)
}

const buttonByText = (label: string) =>
  qa('#workspaceContent button').find(
    (button) => button.textContent?.trim() === label,
  )

export async function runAgentScenario(restore: boolean) {
  const library = reactive({
    ...useLibrary(),
    ...useNoteList(),
    ...useNoteSave(),
  })
  const modal = useModalStore()
  const agent = reactive(useAgent())
  const settings = (await uiStateService.get()) as { agentGate?: string }
  const base = settings.agentGate ?? ''
  const results: Record<string, string> = {}

  const gate = async (name: string, data: unknown = {}) => {
    const response = await fetch(`${base}/gate/${name}`, {
      method: 'POST',
      body: JSON.stringify({ results, data }),
    })
    return (await response.json()) as Record<string, unknown>
  }
  const check = async (name: string, fn: () => Promise<boolean | string>) => {
    try {
      const value = await fn()
      results[name] = value === true ? 'OK' : `FAIL: ${value}`
    } catch (error) {
      results[name] = `FAIL: ${errorMessage(error)}`
    }
  }
  const rowFor = (title: string) =>
    qa('#noteList .note-item').find((item) =>
      item.querySelector('.note-item-title')?.textContent?.includes(title),
    )
  const openPrefs = async () => {
    modal.open({ kind: 'preferences', tab: 'integrations' })
    await until(() => Boolean(q('#enableAgent')))
  }
  const closePrefs = async () => {
    click('#closeSettings')
    await until(() => !q('#settingsDialog'))
  }
  const openQueue = async () => {
    click('#agentReview')
    return until(() => text('#workspaceTitle') === 'Agent proposals')
  }
  const reviewFirst = async () => {
    click(buttonByText('Review'))
    return until(() => text('#workspaceTitle') === 'Review agent proposal')
  }
  const acceptFirst = async () => {
    if (!(await openQueue())) return 'queue did not open'
    if (!(await reviewFirst())) return 'review did not open'
    click(buttonByText('Accept change'))
    const closed = await until(() => !q('#workspaceDialog'))
    return closed || `still open: ${text('#workspaceContent')}`
  }

  await until(() => Boolean(library.noteId && q('.cm-line')), 12000)
  await sleep(600)

  if (!restore) {
    await check('off by default: no activity panel, no command', async () => {
      await openPrefs()
      return (
        (!q('#agentActivity') &&
          !q('#agentCommands') &&
          text('#enableAgent') === 'Enable bridge' &&
          qa('#agentBooks input').length === library.notebooks.length) ||
        'unexpected initial state'
      )
    })
    q('#agentMessage')?.scrollIntoView({ block: 'end' })
    await gate('prefs-off')
    await check('enable with one notebook and proposals', async () => {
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
    await check(
      'enabled without clients shows an idle panel',
      async () =>
        (text('#agentSummary') === 'No agents connected' &&
          q('#agentToggle')?.getAttribute('aria-expanded') === 'false') ||
        text('#agentSummary'),
    )
    await gate('idle')
    await gate('connect')
    await check(
      'connected client shown with icon and read activity',
      async () => {
        if (
          !(await until(() => text('#agentSummary') === '2 agents connected'))
        )
          return text('#agentSummary')
        const icons = qa('#agentHeadIcons .agent-client-icon').length
        click('#agentToggle')
        await until(
          () => q('#agentToggle')?.getAttribute('aria-expanded') === 'true',
        )
        const titles = qa('.agent-session-title').map((item) =>
          item.textContent?.trim(),
        )
        const row = qa('.agent-event.agent-read').map(
          (item) => item.textContent,
        )
        const flashed =
          rowFor('Weekend project')?.classList.contains('agent-read')
        return (
          (icons === 2 &&
            titles.includes('MCP client · dotnote-agent-demo') &&
            titles.includes('Claude Code · notes-site') &&
            row.some((item) => item?.includes('Weekend project')) &&
            flashed === true) ||
          `${icons} ${titles} ${row} ${flashed}`
        )
      },
    )
    await gate('activity')
    await gate('propose1')
    await check('pending proposal queue visible while collapsed', async () => {
      click('#agentToggle')
      await until(
        () => q('#agentToggle')?.getAttribute('aria-expanded') === 'false',
      )
      const visible =
        (q('#agentReview')?.getBoundingClientRect().height ?? 0) > 0
      return (
        (visible && text('#agentReviewLabel') === 'Review 1 proposal') ||
        text('#agentReviewLabel')
      )
    })
    await gate('queue')
    await check('list and review show before/after', async () => {
      if (!(await openQueue())) return 'queue'
      const listed = text('#workspaceContent')
      await gate('proposals-list')
      if (!(await reviewFirst())) return 'review'
      const diff = text('.agent-diff')
      return (
        (listed.includes('Weekend project') &&
          listed.includes('Edit') &&
          diff.includes('Collect ideas') &&
          diff.includes('- [ ] Review ideas')) ||
        `${listed} | ${diff}`
      )
    })
    await gate('review')
    click('#closeWorkspace')
    await until(() => !q('#workspaceDialog'))
    await check('stale proposal refused after a local edit', async () => {
      click(rowFor('Weekend project'))
      await until(() => library.selectedNote?.title === 'Weekend project')
      setValue('#title', 'Weekend project edited')
      await until(() => library.saveStatus === 'saved')
      await sleep(500)
      if (!(await openQueue())) return 'queue'
      await reviewFirst()
      click(buttonByText('Accept change'))
      await until(() => /stale|changed/i.test(text('#workspaceContent')), 4000)
      return (
        /stale|changed/i.test(text('#workspaceContent')) ||
        text('#workspaceContent')
      )
    })
    await gate('stale')
    await check('rejecting returns to the queue', async () => {
      click(buttonByText('Reject'))
      const back = await until(
        () => text('#workspaceTitle') === 'Agent proposals',
      )
      return (
        (back && /No pending proposals/.test(text('#workspaceContent'))) ||
        text('#workspaceContent')
      )
    })
    click('#closeWorkspace')
    await until(() => !q('#workspaceDialog'))
    await gate('rejected')
    await gate('propose2')
    await check('accept applies the patch to the open editor', async () => {
      await until(() => agent.agent.pending.length === 1)
      const result = await acceptFirst()
      if (result !== true) return result
      const edited = await until(() =>
        (q('.cm-content')?.textContent ?? '').includes('- [ ] Review ideas'),
      )
      return (
        (edited &&
          library.selectedNote?.title === 'Weekend project edited' &&
          rowFor('Weekend project edited')?.classList.contains(
            'agent-write',
          ) === true) ||
        `${edited} ${library.selectedNote?.title}`
      )
    })
    await gate('accepted')
    await gate('propose3')
    await check('accept task check and new note', async () => {
      await until(() => agent.agent.pending.length === 2)
      await gate('queue2')
      for (let count = 0; count < 2; count++) {
        const result = await acceptFirst()
        if (result !== true) return result
        await sleep(300)
      }
      return (
        (agent.agent.pending.length === 0 &&
          Boolean(
            library.allNotes.find((note) => note.title === 'Agent note'),
          )) ||
        'pending left'
      )
    })
    await gate('accepted3')
    await gate('propose4')
    await check('accept status change', async () => {
      await until(() => agent.agent.pending.length === 1)
      const queue = await openQueue()
      const listed = text('#workspaceContent')
      click('#closeWorkspace')
      await until(() => !q('#workspaceDialog'))
      const result = await acceptFirst()
      if (result !== true) return result
      const note = library.allNotes.find(
        (item) => item.title === 'Weekend project edited',
      )
      return (
        (queue &&
          listed.includes('Change status') &&
          note?.status === 'Completed') ||
        `${listed} ${note?.status}`
      )
    })
    await gate('accepted4')
    await check('panel resizes with the keyboard and persists', async () => {
      const separator = q('#agentResize')
      const before = agent.panel.height
      separator?.focus()
      for (let step = 0; step < 3; step++)
        separator?.dispatchEvent(
          new KeyboardEvent('keydown', { key: 'ArrowUp', bubbles: true }),
        )
      await sleep(900)
      const persisted = (await uiStateService.get()) as {
        agentPanel?: { expanded: boolean; height: number }
      }
      return (
        (agent.panel.height === before + 48 &&
          persisted.agentPanel?.height === before + 48) ||
        `${before} -> ${agent.panel.height} / ${JSON.stringify(persisted.agentPanel)}`
      )
    })
    if (q('#agentToggle')?.getAttribute('aria-expanded') !== 'true') {
      click('#agentToggle')
      await sleep(300)
    }
    const rect = q('#agentResize')?.getBoundingClientRect()
    await gate('resize', {
      x: (rect?.left ?? 0) + (rect?.width ?? 0) / 2,
      y: (rect?.top ?? 0) + (rect?.height ?? 0) / 2,
      height: agent.panel.height,
      ratio: window.devicePixelRatio,
    })
    await check('pointer drag resizes the panel', async () => {
      await sleep(900)
      return agent.panel.height > 228 || `height ${agent.panel.height}`
    })
    await gate('restart', { height: agent.panel.height })
    return
  }

  await check(
    'restored: same access, no connections or proposals',
    async () => {
      await sleep(800)
      await openPrefs()
      const projects = library.notebooks.find(
        (book) => book.name === 'Projects',
      )
      const boxes = qa('#agentBooks input').filter(
        (box) => (box as HTMLInputElement).checked,
      )
      return (
        (text('#agentSummary') === 'No agents connected' &&
          !q('#agentReview') &&
          text('#enableAgent') === 'Update access' &&
          (q<HTMLInputElement>('#agentWrites')?.checked ?? false) &&
          (q<HTMLInputElement>('#agentRestore')?.checked ?? false) &&
          boxes.length === 1 &&
          (boxes[0] as HTMLInputElement).value === projects?.id &&
          Boolean(q('#agentCommand'))) ||
        `${text('#agentSummary')} ${text('#enableAgent')} ${boxes.length}`
      )
    },
  )
  q('#agentMessage')?.scrollIntoView({ block: 'end' })
  await gate('restored')
  await gate('reconnect')
  await check(
    'reconnected client keeps the persisted panel height',
    async () => {
      await closePrefs()
      if (!(await until(() => text('#agentSummary') === '1 agent connected')))
        return text('#agentSummary')
      return (
        (agent.panel.expanded &&
          q('#agentToggle')?.getAttribute('aria-expanded') === 'true') ||
        'panel not expanded'
      )
    },
  )
  await gate('panel-restored', { height: agent.panel.height })
  await check('disable removes the panel and the socket', async () => {
    await openPrefs()
    click('#disableAgent')
    await until(() => text('#agentMessage') === 'Agent access disabled.')
    await closePrefs()
    return (
      (!q('#agentActivity') && text('#enableAgent') !== 'Update access') ||
      'panel still shown'
    )
  })
  await gate('disabled')
  await uiStateService.update({ agentReport: results } as never)
  await fetch(`${base}/done`, { method: 'POST', body: JSON.stringify(results) })
}
