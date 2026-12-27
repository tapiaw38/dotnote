import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath =
  process.env.CHROME ??
  (existsSync(cache)
    ? readdirSync(cache)
        .filter((name) => /^chromium-\d+$/.test(name))
        .sort()
        .reverse()
        .map((name) => join(cache, name, 'chrome-linux64/chrome'))
        .find(existsSync)
    : undefined)

const stub = () => {
  const proposal = {
    id: 'p1', notebookId: 'b', title: 'specs', kind: 'link', name: 'Claude', sessionId: 's', createdAt: Date.now(),
    link: { folder: '/repo/openspec/changes/dark-mode', files: 4, subfolders: ['specs'], exports: 0, name: 'specs' },
  }
  const note = { id: 'n', notebookId: 'b', title: 'beta', body: 'text', tags: [], status: 'Active', updatedAt: 1, createdAt: 1 }
  const answers = {
    'AgentAPI.Get': { enabled: true, writes: true, books: ['b'], clients: [{ id: 's', name: 'claude-code' }], pending: [proposal], activity: [] },
    'AgentAPI.Review': proposal,
    'AgentAPI.Approve': { conflicts: 0 },
    'LibraryAPI.LoadLibrary': { notebooks: [{ id: 'b', name: 'Book' }], notes: [note] },
    'LibraryAPI.SearchNotes': [note],
    'LibraryAPI.ListTemplates': [],
    'LibraryAPI.ListNotebookTemplates': [],
    'LibraryAPI.IndexStatus': '',
    'FolderSyncAPI.Status': [],
    'DialogAPI.ChooseSaveFile': '',
    'MarkdownAPI.RenderNote': '',
  }
  window.calls = []
  window.go = new Proxy({}, { get: () => new Proxy({}, { get: (_, api) => new Proxy({}, { get: (_, method) => async (...args) => {
    window.calls.push({ name: `${api}.${method}`, args })
    const answer = answers[`${api}.${method}`] ?? {}
    return { data: typeof answer === 'function' ? await answer(...args) : answer }
  } }) }) })
  window.listeners = {}
  window.answers = answers
  window.runtime = new Proxy({}, { get: (_, name) => (event, callback) => {
    if (name === 'EventsOnMultiple' || name === 'EventsOn') (window.listeners[event] ??= []).push(callback)
    return () => {}
  } })
}

const server = await createServer({ server: { host: '127.0.0.1', port: 0 }, logLevel: 'error' })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage({ viewport: { width: 1200, height: 800 } })
  await page.addInitScript(stub)
  await page.goto(server.resolvedUrls.local[0])
  const called = (name) => page.evaluate((name) => window.calls.filter((call) => call.name === name), name)
  const approvals = async () => (await called('AgentAPI.Approve')).length
  const dialog = page.locator('dialog[open]')
  const review = async () => {
    await page.locator('#agentReview').click()
    await page.getByRole('button', { name: 'Review', exact: true }).click()
    await page.getByRole('button', { name: 'Link folder', exact: true }).waitFor()
  }

  await page.locator('#agentReview').waitFor()
  await page.evaluate(async () => (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences' }))
  await dialog.waitFor()
  await page.locator('#closeSettings').click()
  await dialog.waitFor({ state: 'detached' })
  assert.equal(await approvals(), 0, 'closing Preferences does not link the folder')

  await review()
  await page.locator('#closeWorkspace').click()
  await dialog.waitFor({ state: 'detached' })
  assert.equal(await approvals(), 0, 'closing the review does not link the folder')

  await review()
  await page.keyboard.press('Enter')
  await dialog.waitFor({ state: 'detached' })
  assert.equal(await approvals(), 0, 'Enter on the opened review does not link the folder')

  await review()
  await page.keyboard.press('Escape')
  await dialog.waitFor({ state: 'detached' })
  assert.equal(await approvals(), 0, 'Escape does not link the folder')

  await page.locator('#agentReview').click()
  await page.getByRole('button', { name: 'Review', exact: true }).dblclick()
  await page.getByRole('button', { name: 'Link folder', exact: true }).waitFor()
  assert.equal(await approvals(), 0, 'a double click on Review does not link the folder')

  await page.getByRole('button', { name: 'Link folder', exact: true }).click()
  await dialog.waitFor({ state: 'detached' })
  assert.deepEqual((await called('AgentAPI.Approve')).map((call) => call.args), [[{ id: 'p1' }]], 'Link folder approves it once')

  await page.evaluate(async () => (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'noteContext', noteId: 'n' }))
  await page.getByRole('button', { name: /Export PDF/ }).click()
  await page.waitForFunction(() => window.calls.some((call) => call.name === 'DialogAPI.ChooseSaveFile'))
  const [saveDialog] = await called('DialogAPI.ChooseSaveFile')
  assert.equal(saveDialog.args[0].defaultName, 'beta.pdf')
  assert.deepEqual(saveDialog.args[0].filters.map(({ name, pattern }) => ({ name, pattern })), [{ name: 'PDF', pattern: '*.pdf' }])
  console.log('PASS agent link approval and PDF file name')

  const notebookReview = async (linked) => {
    await page.evaluate(async (linked) => {
      const proposal = { id: 'book-proposal', notebookId: 'b', title: 'API', kind: 'notebook', name: 'Claude', sessionId: 's', createdAt: 1, linked }
      window.answers['AgentAPI.Review'] = proposal
      for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], pending: [proposal] })
      ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'agentProposals' })
    }, linked)
    await dialog.getByText('Claude · New notebook').waitFor()
    await dialog.getByRole('button', { name: 'Review', exact: true }).click()
    await dialog.getByRole('button', { name: 'Create notebook', exact: true }).waitFor()
    await dialog.getByText('Claude · API · Book').waitFor()
    await dialog.getByText(/Other notebooks inside its parent will not be shared automatically/).waitFor()
  }
  await notebookReview(true)
  await dialog.getByRole('alert').getByText(/notes will also be synchronized/).waitFor()
  assert.equal(await dialog.locator('.text-diff').count(), 0, 'a notebook is not a note diff')
  await page.locator('#closeWorkspace').click()
  await dialog.waitFor({ state: 'detached' })
  assert.equal(await approvals(), 1, 'closing the notebook review does not create it')
  await notebookReview(false)
  assert.equal(await dialog.getByRole('alert').count(), 0, 'unlinked notebooks have no folder warning')
  await dialog.getByRole('button', { name: 'Create notebook', exact: true }).click()
  await dialog.waitFor({ state: 'detached' })
  assert.deepEqual((await called('AgentAPI.Approve')).map((call) => call.args), [[{ id: 'p1' }], [{ id: 'book-proposal' }]])
  console.log('PASS notebook proposals show sharing and linked-folder warnings')

  const change = (body, extra) =>
    page.evaluate(
      ({ body, extra }) => {
        const [note] = window.answers['LibraryAPI.LoadLibrary'].notes
        window.answers['LibraryAPI.LoadLibrary'] = {
          notebooks: [{ id: 'b', name: 'Book' }],
          notes: [{ ...note, ...extra, body }],
        }
        for (const listener of window.listeners['library:changed']) listener()
      },
      { body, extra },
    )
  await page.locator('.note-item').first().click()
  await page.locator('.cm-content', { hasText: 'text' }).waitFor()
  await change('edited by folder sync', { updatedAt: 2 })
  await page.locator('.cm-content', { hasText: 'edited by folder sync' }).waitFor()
  assert.equal(await page.locator('.cm-agent-added, .cm-agent-removed').count(), 0, 'folder sync changes are not marked')
  await change('edited by an agent', { updatedAt: 3, agentUnread: true })
  await page.locator('.cm-agent-added', { hasText: 'edited by an agent' }).waitFor()
  assert.deepEqual(await page.locator('.cm-agent-removed-line').allInnerTexts(), ['edited by folder sync'])
  for (const [colorScheme, color] of [['dark', 'rgb(27, 70, 50)'], ['light', 'rgb(211, 240, 221)']]) {
    await page.emulateMedia({ colorScheme })
    const background = await page.evaluate(() => {
      const probe = document.body.appendChild(document.createElement('div'))
      probe.style.background = 'var(--agent-added-bg)'
      const { backgroundColor } = getComputedStyle(probe)
      probe.remove()
      return backgroundColor
    })
    assert.equal(background, color, `changes have a color when the theme follows a ${colorScheme} system`)
  }
  console.log('PASS agent changes are marked in the editor')

  await page.locator('.cm-content').click()
  await page.keyboard.press('Control+End')
  await page.keyboard.type(' and typed')
  await page.evaluate(async () => {
    const [note] = window.answers['LibraryAPI.LoadLibrary'].notes
    window.answers['LibraryAPI.SaveNoteEdit'] = ({ edit }) => {
      Object.assign(note, edit, { updatedAt: 4 })
      return { note }
    }
    window.answers['AgentAPI.Review'] = { id: 'p2', notebookId: 'b', noteId: 'n', title: 'beta', kind: 'patch', name: 'Claude', sessionId: 's', createdAt: 1, before: 'edited by an agent', after: 'accepted text' }
    window.answers['AgentAPI.Accept'] = () => {
      throw JSON.stringify({ code: 'agent:proposal-outdated:conflict', message: 'The note changed since the agent read it.' })
    }
    window.calls = []
    ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'agentReview', proposalId: 'p2' })
  })
  await page.getByRole('button', { name: 'Accept change' }).click()
  await dialog.getByRole('status').getByText('The note changed since the agent read it.').waitFor()
  const order = await page.evaluate(() => window.calls.map((call) => call.name).filter((name) => /SaveNoteEdit|Accept/.test(name)))
  assert.deepEqual(order, ['LibraryAPI.SaveNoteEdit', 'AgentAPI.Accept'], 'pending text is saved before accepting')
  assert.match(await page.locator('.cm-content').innerText(), /edited by an agent and typed/, 'a conflict keeps the note')
  assert.equal(await page.getByRole('button', { name: 'Reject' }).isEnabled(), true, 'a conflict keeps the proposal')
  await page.evaluate(() => {
    const [note] = window.answers['LibraryAPI.LoadLibrary'].notes
    window.answers['AgentAPI.Accept'] = () => {
      Object.assign(note, { body: 'accepted text', updatedAt: 5, agentUnread: true })
      return { ...note }
    }
  })
  await page.getByRole('button', { name: 'Accept change' }).click()
  await dialog.waitFor({ state: 'detached' })
  await page.locator('.cm-agent-added', { hasText: 'accepted text' }).waitFor()
  assert.equal(await page.locator('.cm-content .cm-line').innerText(), 'accepted text', 'the editor shows the accepted text')
  await page.evaluate(async () => {
    window.answers['AgentAPI.Review'] = { id: 'p3', notebookId: 'b', title: 'fresh', kind: 'create', name: 'Claude', sessionId: 's', createdAt: 1, after: 'brand new' }
    window.answers['AgentAPI.Accept'] = () => {
      const note = { id: 'fresh', notebookId: 'b', title: 'fresh', body: 'brand new', tags: [], status: 'Active', updatedAt: 6, createdAt: 6, agentUnread: true }
      window.answers['LibraryAPI.SearchNotes'] = [note, ...window.answers['LibraryAPI.LoadLibrary'].notes]
      return note
    }
    ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'agentReview', proposalId: 'p3' })
  })
  await page.getByRole('button', { name: 'Accept change' }).click()
  await dialog.waitFor({ state: 'detached' })
  await page.locator('.note-item', { hasText: 'fresh' }).waitFor()
  await page.locator('.cm-content', { hasText: 'brand new' }).waitFor()
  await page.locator('.note-item', { hasText: 'beta' }).click()
  console.log('PASS accepting a proposal saves, marks and shows the change')

  await page.evaluate(() => {
    const answer = window.answers['LibraryAPI.LoadLibrary']
    answer.notes = [...answer.notes, { ...answer.notes[0], id: 'gone', title: 'trashed note', deletedAt: 7 }]
    for (const listener of window.listeners['library:changed']) listener()
    const entry = (noteId) => ({ name: 'claude-code', type: 'write', noteId, sessionId: 's', at: Date.now() })
    for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], activity: [entry('n'), entry('gone')] })
  })
  await page.locator('#agentToggle').click()
  await page.locator('.agent-event.agent-write', { hasText: 'beta' }).waitFor()
  await page.locator('.note-item.agent-write', { hasText: 'beta' }).waitFor()
  await page.locator('.agent-event.agent-write', { hasText: 'trashed note' }).click()
  await page.locator('#openTrash.active').waitFor()
  await page.locator('.agent-event.agent-write', { hasText: 'beta' }).click()
  await page.locator('#openTrash:not(.active)').waitFor()
  await page.locator('#agentToggle').click()
  console.log('PASS direct writes are listed in the agent activity')

  const wrongDiffs = await page.evaluate(async () => {
    const { textDiff } = await import('/src/utils/textDiff.ts')
    const pick = (from) => from[Math.floor(Math.random() * from.length)]
    const wrong = []
    for (let run = 0; run < 400; run++) {
      const size = 1 + Math.floor(Math.random() * 30)
      const before = Array.from({ length: size }, () => pick(['', 'a', 'b', '  c ', '<b>x</b>']))
      const after = before.flatMap((line) => pick([[line], [line], [line], [line], [], ['new'], [line, 'more']]))
      if (before.join('\n') === after.join('\n')) continue
      const old = before.join('\n'), next = after.join('\n')
      const sections = textDiff(old, next)
      const rebuilt = []
      let copied = 0
      for (const { line, blocks } of old && next ? sections : []) {
        rebuilt.push(...after.slice(copied, line - 1))
        copied = line - 1
        for (const { kind, text } of blocks) {
          const lines = text.slice(0, -1).split('\n')
          if (kind !== 'added') rebuilt.push(...lines)
          if (kind === 'removed') continue
          if (lines.join('\n') !== after.slice(copied, copied + lines.length).join('\n')) wrong.push([old, next])
          copied += lines.length
        }
      }
      rebuilt.push(...after.slice(copied))
      if (old && next && rebuilt.join('\n') !== old) wrong.push([old, next])
    }
    return wrong
  })
  assert.deepEqual(wrongDiffs, [], 'the diff explains every change exactly')

  const showProposal = async (proposal) => {
    await page.evaluate(async (proposal) => {
      window.answers['AgentAPI.Review'] = { id: 'p4', notebookId: 'b', noteId: 'n', title: 'beta', kind: 'patch', name: 'Claude', sessionId: 's', createdAt: 1, ...proposal }
      ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'agentReview', proposalId: 'p4' })
    }, proposal)
    await page.locator('.text-diff').waitFor()
  }
  const hideProposal = async () => {
    await page.locator('#closeWorkspace').click()
    await dialog.waitFor({ state: 'detached' })
  }
  const blocks = () =>
    page.locator('.text-diff pre').evaluateAll((all) => all.map((pre) => [pre.className.replace('text-diff-', ''), pre.textContent]))
  const numbered = Array.from({ length: 40 }, (_, i) => `line ${i + 1}`)
  const edited = numbered.with(4, '**bold** <!-- hidden --> [text](https://example.com)').toSpliced(30, 1)
  await showProposal({ before: numbered.join('\n'), after: edited.join('\n') })
  assert.deepEqual(await blocks(), [
    ['same', 'line 3\nline 4\n'],
    ['removed', 'line 5\n'],
    ['added', '**bold** <!-- hidden --> [text](https://example.com)\n'],
    ['same', 'line 6\nline 7\n'],
    ['same', 'line 29\nline 30\n'],
    ['removed', 'line 31\n'],
    ['same', 'line 32\nline 33\n'],
  ])
  assert.deepEqual(await page.locator('.text-diff h3').allInnerTexts(), ['Line 3', 'Line 29'])
  await dialog.getByText('2 changed regions').waitFor()
  const themeColors = async (theme, colorScheme) => {
    await page.emulateMedia({ colorScheme })
    await page.evaluate(async (theme) => (await import('/src/composables/useTheme.ts')).useTheme().setTheme(theme), theme)
    if (process.env.SHOTS) await page.screenshot({ path: `${process.env.SHOTS}/diff-${theme}-${colorScheme}.png` })
    return page.evaluate(() => ['added', 'removed'].map((kind) => getComputedStyle(document.querySelector(`.text-diff-${kind}`)).backgroundColor))
  }
  const expectedColors = { dark: ['rgb(27, 70, 50)', 'rgb(77, 35, 44)'], light: ['rgb(211, 240, 221)', 'rgb(251, 220, 222)'] }
  for (const [theme, scheme, expected] of [['dark', 'light', 'dark'], ['light', 'dark', 'light'], ['system', 'dark', 'dark'], ['system', 'light', 'light']])
    assert.deepEqual(await themeColors(theme, scheme), expectedColors[expected], `${theme} theme on a ${scheme} system`)
  await hideProposal()

  await showProposal({ kind: 'create', before: '', after: 'one\n\nthree\n' })
  assert.equal(await page.locator('.text-diff h3').count(), 0, 'a single region keeps the previous appearance')
  assert.deepEqual(await blocks(), [['added', 'one\n\nthree\n\n']])
  await hideProposal()
  await showProposal({ kind: 'status', before: 'Active', after: 'Completed' })
  assert.equal(await page.locator('.text-diff h3').count(), 0, 'a single status change has no line heading')
  assert.deepEqual(await blocks(), [['removed', 'Active\n'], ['added', 'Completed\n']])
  await hideProposal()

  const large = {
    'every other line of 2000': [Array.from({ length: 1990 }, (_, i) => `line ${i}`), (line, i) => (i % 2 ? line : `${line} changed`)],
    'every line of 50000': [Array.from({ length: 50000 }, (_, i) => `${i % 10}`), (line) => `x${line}`.slice(0, 1)],
    'one line of 100000 characters': [['x'.repeat(99990)], (line) => `${line}y`],
  }
  for (const [name, [lines, edit]] of Object.entries(large)) {
    const busy = page.evaluate(() => new Promise((resolve) => {
      let longest = 0
      let last = performance.now()
      window.stopMeasuring = () => resolve(Math.round(longest))
      const tick = () => {
        longest = Math.max(longest, performance.now() - last)
        last = performance.now()
        setTimeout(tick, 0)
      }
      tick()
    }))
    await showProposal({ before: lines.join('\n'), after: lines.map(edit).join('\n') })
    await page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => setTimeout(resolve, 0))))
    await page.evaluate(() => window.stopMeasuring())
    const pause = await busy
    console.log(`     ${name}: longest pause ${pause} ms`)
    assert.ok(pause < 1000, `${name} blocked the window for ${pause} ms`)
    await hideProposal()
  }
  console.log('PASS the review shows an exact diff by lines')

  const lines = Array.from({ length: 90 }, (_, i) => `line ${i}`)
  await page.evaluate((body) => {
    const [note] = window.answers['LibraryAPI.LoadLibrary'].notes
    const other = { ...note, id: 'long', title: 'long note', body, updatedAt: 4 }
    window.answers['LibraryAPI.LoadLibrary'] = { notebooks: [{ id: 'b', name: 'Book' }], notes: [note, other] }
    window.answers['LibraryAPI.SearchNotes'] = [note, other]
    for (const listener of window.listeners['library:changed']) listener()
  }, lines.join('\n'))
  await page.locator('.note-item', { hasText: 'long note' }).waitFor()
  await page.evaluate((body) => {
    const answer = window.answers['LibraryAPI.LoadLibrary']
    answer.notes = [answer.notes[0], { ...answer.notes[1], body, updatedAt: 5, agentUnread: true }]
    window.answers['LibraryAPI.SearchNotes'] = answer.notes
    for (const listener of window.listeners['library:changed']) listener()
  }, lines.map((line, i) => (i === 60 ? 'changed while closed' : line)).join('\n'))
  await page.locator('.note-item', { hasText: 'long note' }).click()
  await page.locator('.cm-line.cm-agent-added', { hasText: 'changed while closed' }).waitFor()
  await page.waitForFunction(() => document.querySelector('.cm-scroller').scrollTop > 200, undefined, { timeout: 3000 })
  console.log('PASS opening a changed note jumps to the change')

  await page.evaluate(async () => (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences' }))
  await dialog.waitFor()
  await dialog.getByRole('button', { name: 'Integrations' }).first().click()
  const shareTemplates = page.locator('#agentShareCustomTemplates')
  assert.equal(await shareTemplates.isChecked(), false, 'custom templates are private by default')
  await page.evaluate(() => {
    window.answers['AgentAPI.Configure'] = (input) => ({
      ...window.answers['AgentAPI.Get'],
      enabled: input.enabled,
      books: input.books,
      writes: input.allowProposals,
      directWrite: input.directWrite,
      shareCustomTemplates: input.shareCustomTemplates,
      restoreOnLaunch: input.restoreOnLaunch,
    })
  })
  await shareTemplates.check()
  await page.locator('#enableAgent').click()
  await page.waitForFunction(() => window.calls.some((call) => call.name === 'AgentAPI.Configure' && call.args[0].shareCustomTemplates === true))
  assert.equal(await shareTemplates.isChecked(), true, 'the saved opt-in remains selected')
  await shareTemplates.uncheck()
  await page.locator('#enableAgent').click()
  await page.waitForFunction(() => window.calls.some((call) => call.name === 'AgentAPI.Configure' && call.args[0].shareCustomTemplates === false))
  console.log('PASS custom template sharing is opt-in and can be revoked')
  const toggle = page.locator('#agentHighlights')
  assert.equal(await toggle.isChecked(), true, 'highlighting is on by default')
  await page.evaluate(() => (window.answers['SettingsAPI.UpdateWorkspaceSettings'] = { hideAgentChanges: true }))
  await toggle.click()
  await page.waitForFunction(() => window.calls.some((call) => call.name === 'SettingsAPI.UpdateWorkspaceSettings' && call.args[0].patch.hideAgentChanges === true))
  await page.locator('#closeSettings').click()
  await dialog.waitFor({ state: 'detached' })
  await page.evaluate(() => {
    const answer = window.answers['LibraryAPI.LoadLibrary']
    answer.notes = [answer.notes[0], { ...answer.notes[1], body: 'rewritten while hidden', updatedAt: 9, agentUnread: true }]
    window.answers['LibraryAPI.SearchNotes'] = answer.notes
    for (const listener of window.listeners['library:changed']) listener()
  })
  await page.locator('.cm-content', { hasText: 'rewritten while hidden' }).waitFor()
  assert.equal(await page.locator('.cm-agent-added, .cm-agent-removed').count(), 0, 'turned off, nothing is highlighted')
  console.log('PASS agent highlighting can be turned off')
} finally {
  await browser?.close()
  await server.close()
}
