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
  if (location.search.startsWith('?visibility=')) {
    answers['LibraryAPI.ListBacklinks'] = []
    answers['LibraryAPI.SaveNoteEdit'] = ({ edit }) => ({ note: { ...note, ...edit } })
    answers['SettingsAPI.GetWorkspaceSettings'] = { shortcuts: { sidebar: 'Ctrl+/', quick: 'Ctrl+K', reviewProposals: 'Ctrl+Shift+A' } }
  }
  if (location.search === '?visibility=arrival') {
    const initial = answers['AgentAPI.Get']
    answers['AgentAPI.Get'] = () => new Promise((resolve) => {
      window.finishInitialAgentLoad = () => {
        answers['AgentAPI.Get'] = initial
        resolve(initial)
      }
    })
  }
  if (location.search === '?visibility=shots') {
    const release = { ...note, title: 'Release checklist', body: '# Release\n\n- [ ] Changelog', updatedAt: Date.now() }
    const unread = { ...note, id: 'unread', title: 'Unread note', agentUnread: true, updatedAt: Date.now() - 3600000 }
    answers['LibraryAPI.LoadLibrary'].notes = [release, unread]
    answers['LibraryAPI.SearchNotes'] = [release, unread]
    answers['UIStateAPI.GetUIState'] = { noteId: 'n' }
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
  assert.equal(await page.locator('.note-origin-line').count(), 0, 'notes without origin keep their current appearance')
  await page.evaluate(() => {
    const note = window.answers['LibraryAPI.LoadLibrary'].notes[0]
    note.origin = { client: 'claude-code', project: '<img src=x onerror=alert(1)> ' + 'long-project-'.repeat(12), branch: 'feat/login', commit: '3f2a91c123456789', at: Date.now() - 7200000 }
    window.answers['LibraryAPI.SearchNotes'] = [note]
    for (const listener of window.listeners['library:changed']) listener()
  })
  await page.evaluate(async () => (await import('/src/composables/useLibrary.ts')).useLibrary().reload())
  const originLine = page.locator('.note-origin-line')
  await originLine.waitFor()
  assert.match(await originLine.innerText(), /Claude Code/)
  assert.match(await originLine.innerText(), /2h ago/)
  assert.match(await originLine.innerText(), /feat\/login/)
  assert.match(await originLine.innerText(), /3f2a91c/)
  assert.equal(await page.locator('.note-origin-line img').count(), 0, 'origin values render as text')
  assert.equal(await originLine.evaluate((element) => element.title), `Claude Code · <img src=x onerror=alert(1)> ${'long-project-'.repeat(12)} · feat/login @ 3f2a91c123456789 · 2h ago`)
  assert.equal(await originLine.locator('.note-origin-project').evaluate((element) => getComputedStyle(element).textOverflow), 'ellipsis')
  for (const colorScheme of ['light', 'dark']) {
    await page.emulateMedia({ colorScheme })
    assert.ok(await originLine.evaluate((element) => element.getBoundingClientRect().width > 0), `origin displays in ${colorScheme} mode`)
  }
  await page.evaluate(() => {
    const note = window.answers['LibraryAPI.LoadLibrary'].notes[0]
    note.origin = { client: 'Codex', project: 'folder-name', branch: '', commit: '', at: Date.now() }
    window.answers['LibraryAPI.SearchNotes'] = [note]
    for (const listener of window.listeners['library:changed']) listener()
  })
  await page.evaluate(async () => (await import('/src/composables/useLibrary.ts')).useLibrary().reload())
  await originLine.getByText('Codex').waitFor()
  assert.match(await originLine.innerText(), /folder-name/)
  assert.doesNotMatch(await originLine.innerText(), /feat\/login|3f2a91c/)
  await page.evaluate(() => {
    const note = window.answers['LibraryAPI.LoadLibrary'].notes[0]
    note.origin = { client: 'Codex', project: 'detached-project', branch: '', commit: '3f2a91c123456789', at: Date.now() }
    window.answers['LibraryAPI.SearchNotes'] = [note]
  })
  await page.evaluate(async () => (await import('/src/composables/useLibrary.ts')).useLibrary().reload())
  await originLine.getByText('Codex').waitFor()
  assert.match(await originLine.innerText(), /3f2a91c/)
  assert.doesNotMatch(await originLine.innerText(), /@|feat\/login/)
  assert.equal(await originLine.evaluate((element) => element.title), 'Codex · detached-project · 3f2a91c123456789 · now')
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

  const access = (patch) =>
    page.evaluate((patch) => {
      for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], ...patch })
    }, patch)
  const hint = dialog.locator('#agentAccessHint')
  for (const [kind, label] of [['create', 'Accept change'], ['notebook', 'Create notebook']]) {
    await access({ enabled: false, writes: false, books: [] })
    await page.evaluate(async (kind) => {
      window.calls = []
      window.answers['AgentAPI.Review'] = { id: 'waiting', notebookId: 'b', title: 'Saved', kind, name: 'Claude', sessionId: 's', createdAt: 1, before: '', after: 'text' }
      ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'agentReview', proposalId: 'waiting' })
    }, kind)
    const accept = dialog.getByRole('button', { name: label, exact: true })
    await hint.getByText('Agent access is off').waitFor()
    assert.match(await hint.innerText(), /Preferences → Integrations → Agent bridge, select “Book”, allow proposals and choose Enable bridge/)
    assert.equal(await accept.isDisabled(), true)
    assert.equal(await accept.getAttribute('aria-describedby'), 'agentAccessHint')
    assert.equal(await dialog.getByRole('button', { name: 'Reject', exact: true }).isEnabled(), true)
    await access({ writes: false })
    await hint.getByText('Agent proposals are not allowed').waitFor()
    await access({ books: ['other'] })
    await hint.getByText('This notebook is not shared with agents').waitFor()
    assert.equal(await accept.isDisabled(), true)
    await access({})
    await hint.waitFor({ state: 'detached' })
    assert.equal(await accept.isEnabled(), true)
    assert.deepEqual([...(await called('AgentAPI.Accept')), ...(await called('AgentAPI.Approve'))], [])
    await page.locator('#closeWorkspace').click()
    await dialog.waitFor({ state: 'detached' })
  }
  console.log('PASS restored proposals explain how to enable access before accepting')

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
  const flash = page.locator('.note-item.agent-write', { hasText: 'beta' }).locator('.note-agent-flash')
  assert.deepEqual(await flash.evaluate((element) => {
    const style = getComputedStyle(element)
    return [style.width, style.animationDuration, style.animationName]
  }), ['5px', '9s', 'note-agent-flash'])
  await page.emulateMedia({ reducedMotion: 'reduce' })
  assert.equal(await flash.evaluate((element) => getComputedStyle(element).animationName), 'note-agent-flash-fade')
  await page.emulateMedia({ reducedMotion: null })
  await page.locator('.agent-event.agent-write', { hasText: 'trashed note' }).click()
  await page.locator('#openTrash.active').waitFor()
  await page.locator('.agent-event.agent-write', { hasText: 'beta' }).click()
  await page.locator('#openTrash:not(.active)').waitFor()
  await page.locator('#agentToggle').click()
  console.log('PASS direct writes are listed in the agent activity')

  const marks = await browser.newPage({ viewport: { width: 1200, height: 800 } })
  await marks.addInitScript(stub)
  await marks.goto(server.resolvedUrls.local[0])
  await marks.locator('.note-item', { hasText: 'beta' }).waitFor()
  await marks.evaluate(() => {
    const answer = window.answers['LibraryAPI.LoadLibrary']
    answer.notes = [...answer.notes, { ...answer.notes[0], id: 'late', title: 'late note' }]
    window.answers['LibraryAPI.SearchNotes'] = answer.notes
    for (const listener of window.listeners['library:changed']) listener()
  })
  await marks.locator('.note-item', { hasText: 'late note' }).waitFor()
  const bar = (title) => marks.locator('.note-item', { hasText: title }).locator('.note-agent-flash')
  const barState = (title) =>
    bar(title).evaluate((element) => ({
      opacity: Number(getComputedStyle(element).opacity),
      progress: element.getAnimations()[0]?.effect?.getComputedTiming().progress ?? null,
    }))
  await marks.evaluate(() => {
    const entry = (type, noteId, at) => ({ name: 'claude-code', type, noteId, sessionId: 's', at })
    const now = Date.now()
    for (const listener of window.listeners['agent:state'])
      listener({ ...window.answers['AgentAPI.Get'], activity: [entry('read', 'n', now), entry('write', 'late', now - 1000)] })
  })
  await bar('beta').waitFor()
  await bar('late note').waitFor()
  const shownAt = Date.now()
  assert.ok((await barState('late note')).progress < 0.05, 'a state that arrives late starts the bar from the beginning')
  const at = (milliseconds) => marks.waitForTimeout(Math.max(0, shownAt + milliseconds - Date.now()))
  await at(400)
  for (const title of ['beta', 'late note'])
    assert.equal((await barState(title)).opacity, 1, `${title}: the bar is whole once it appears`)
  await at(5000)
  for (const title of ['beta', 'late note'])
    assert.equal((await barState(title)).opacity, 1, `${title}: the bar is still whole after five seconds`)
  await at(8000)
  assert.equal((await barState('late note')).opacity, 1, 'a state one second late still shows the whole bar for eight seconds')
  await at(9500)
  assert.equal(await marks.locator('.note-agent-flash').count(), 0, 'the bar is gone after about nine seconds')
  await marks.emulateMedia({ reducedMotion: 'reduce' })
  await marks.evaluate(() => {
    for (const listener of window.listeners['agent:state'])
      listener({ ...window.answers['AgentAPI.Get'], activity: [{ name: 'claude-code', type: 'read', noteId: 'n', sessionId: 's', at: Date.now() }] })
  })
  await bar('beta').waitFor()
  assert.deepEqual(
    await bar('beta').evaluate((element) => {
      const style = getComputedStyle(element)
      return [style.animationName, style.opacity, style.transform]
    }),
    ['note-agent-flash-fade', '1', 'none'],
    'with reduced motion the bar appears whole without an entrance',
  )
  await marks.close()
  console.log('PASS the note list bar stays whole for about nine seconds from when it appears')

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

  const view = await browser.newPage({ viewport: { width: 1200, height: 800 } })
  const pageErrors = []
  view.on('pageerror', (error) => pageErrors.push(error.message))
  await view.clock.install()
  await view.addInitScript(stub)
  const visibilityURL = (scenario) => new URL(`?visibility=${scenario}`, server.resolvedUrls.local[0]).href
  await view.goto(visibilityURL('arrival'))
  const entry = (id, extra) => ({ id, notebookId: 'b', noteId: 'n', title: `title ${id}`, kind: 'patch', name: 'Claude', sessionId: 's', createdAt: 1, busy: false, ...extra })
  const push = (ids) =>
    view.evaluate(
      (pending) => {
        for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], pending })
      },
      ids.map((id) => entry(id)),
    )
  const ui = (change) =>
    view.evaluate(async (change) => {
      const store = (await import('/src/stores/uiStore.ts')).useUiStore()
      Object.assign(store, change)
    }, change)
  const open = (modal) =>
    view.evaluate(async (modal) => (await import('/src/stores/modalStore.ts')).useModalStore().open(modal), modal)
  const panel = view.locator('#agentActivity')
  const pendingButton = view.locator('#openPendingProposals')
  const notice = view.locator('#proposalNotice')
  const openDialog = view.locator('dialog[open]')
  const closeDialog = async () => {
    await view.locator('#closeWorkspace').click()
    await openDialog.waitFor({ state: 'detached' })
  }
  const place = () =>
    view.evaluate(() => {
      const panels = document.querySelectorAll('#agentActivity')
      return {
        panels: panels.length,
        pane: panels[0]?.closest('.sidebar, .list-pane')?.classList[0],
        expanded: document.querySelector('#agentToggle')?.getAttribute('aria-expanded'),
        height: document.querySelector('#agentSessions')?.getBoundingClientRect().height,
        focused: document.activeElement?.id,
      }
    })
  const settled = () => view.waitForTimeout(150)

  await view.waitForFunction(() => Boolean(window.finishInitialAgentLoad))
  await ui({ focus: true })
  await view.evaluate(() => window.finishInitialAgentLoad())
  await pendingButton.getByText('1', { exact: true }).waitFor()
  assert.equal(await notice.count(), 0, 'the initial snapshot is silent even with the panel hidden')
  await ui({ focus: false })
  await view.locator('#agentReview').waitFor()
  await push(['a', 'b'])
  await view.locator('#agentToggle').click()
  await view.waitForFunction(() => document.querySelector('#agentSessions').getBoundingClientRect().height === 199)
  await view.locator('#agentResize').focus()
  await view.keyboard.press('ArrowUp')
  const before = await place()
  assert.deepEqual([before.panels, before.pane, before.expanded, before.height], [1, 'sidebar', 'true', 215])
  for (const control of ['agentResize', 'agentToggle', 'agentReview']) {
    await view.locator(`#${control}`).focus()
    await view.keyboard.press('Control+/')
    await settled()
    assert.deepEqual(await place(), { panels: 1, pane: 'list-pane', expanded: 'true', height: 215, focused: control })
    assert.equal(await view.locator('#agentReviewLabel').innerText(), 'Review 2 proposals')
    await view.keyboard.press('Control+/')
    await settled()
    assert.deepEqual(await place(), { panels: 1, pane: 'sidebar', expanded: 'true', height: 215, focused: control })
  }
  await view.keyboard.press('Control+/')
  await settled()
  await push([])
  await view.locator('#agentReview').waitFor({ state: 'detached' })
  await view.evaluate(() => {
    const entry = { name: 'Claude', type: 'read', noteId: 'n', sessionId: 's', at: Date.now() }
    for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], pending: [], activity: [entry] })
  })
  await view.locator('.agent-event').focus()
  await view.keyboard.press('Control+/')
  await settled()
  assert.equal(await view.evaluate(() => document.activeElement.matches('.sidebar .agent-event')), true, 'focus follows an activity row')
  await push([])
  await view.evaluate(() => {
    for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], enabled: false, clients: [], pending: [] })
  })
  await view.keyboard.press('Control+/')
  await settled()
  assert.equal(await panel.count(), 0, 'no bridge and no proposals: the list has no panel')
  await view.keyboard.press('Control+/')
  console.log('PASS the panel follows the visible pane with its state, height and focus')

  await push(['a', 'b', 'c'])
  await settled()
  assert.equal(await notice.count(), 0, 'arrivals with the panel in view are not announced')
  assert.equal(await pendingButton.count(), 0)
  for (const noNote of [true, false]) {
    if (noNote) {
      await view.evaluate(async () => ((await import('/src/composables/useNoteList.ts')).useNoteList().noteId.value = null))
      await view.locator('#empty').waitFor()
    } else await view.locator('.note-item').first().click()
    for (const mode of [{ focus: true }, { distractionFree: true }]) {
      await ui(mode)
      await pendingButton.waitFor()
      assert.equal(await pendingButton.isVisible(), true)
      assert.equal(await pendingButton.innerText(), '3')
      assert.equal(await pendingButton.getAttribute('aria-label'), 'Review 3 proposals')
      assert.equal(await view.locator('#openNoteTools').isVisible(), !noNote)
      const box = await pendingButton.boundingBox()
      if (mode.focus) assert.ok(box.x > 900, `the button stays at the end of the toolbar, x=${box.x}`)
      assert.equal(await notice.count(), 0, 'proposals that were already waiting are not announced')
      await pendingButton.click()
      await openDialog.getByRole('heading', { name: 'Agent proposals' }).waitFor()
      await closeDialog()
      await ui({ focus: false, distractionFree: false })
      await pendingButton.waitFor({ state: 'detached' })
    }
  }
  await view.keyboard.press('Control+/')
  await settled()
  assert.equal(await notice.count(), 0, 'hiding the sidebar announces nothing')
  assert.equal(await pendingButton.count(), 0, 'the panel is in the list')
  await view.keyboard.press('Control+/')
  await push([])
  console.log('PASS a toolbar button shows the pending count when the panel is hidden')

  await ui({ focus: true, view: 'edit' })
  await view.locator('.cm-content').click()
  await view.keyboard.press('Control+End')
  const editorFocused = () => view.evaluate(() => Boolean(document.activeElement.closest('.cm-editor')))
  await view.evaluate(async () => (await import('/src/stores/uiStore.ts')).useUiStore().warn('Keep this warning'))
  await push(['d'])
  await notice.waitFor()
  assert.match(await notice.innerText(), /Claude is waiting for your review: “title d”/)
  assert.deepEqual(await notice.evaluate((element) => {
    const style = getComputedStyle(element)
    return [style.width, style.animationDuration, style.backdropFilter]
  }), ['420px', '0.4s', 'blur(10px)'])
  assert.equal(await notice.getAttribute('role'), 'status')
  assert.equal(await editorFocused(), true, 'the notice takes no focus')
  assert.equal(await openDialog.count(), 0, 'nothing opens by itself')
  await view.keyboard.type(' still typing')
  await view.locator('.cm-content', { hasText: 'still typing' }).waitFor()
  await view.evaluate(async () => (await import('/src/stores/uiStore.ts')).useUiStore().notify('A normal notice'))
  await view.getByText('A normal notice').waitFor()
  assert.equal(await notice.count(), 1)
  assert.equal(await view.getByRole('alert').getByText('Keep this warning').count(), 1)
  await view.getByRole('button', { name: 'Dismiss proposal notice' }).click()
  await notice.waitFor({ state: 'detached' })
  assert.equal(await editorFocused(), true, 'dismissing keeps the cursor in the editor')
  assert.equal(await view.getByText('Keep this warning').count(), 1)
  await view.getByRole('button', { name: 'Dismiss warning' }).click()

  await push(['d', 'e'])
  await notice.waitFor()
  await push(['d', 'e', 'f', 'g', 'h'])
  await notice.getByText('5 proposals are waiting for your review.').waitFor()
  assert.equal(await notice.count(), 1)
  await notice.getByRole('button', { name: 'Review' }).click()
  await openDialog.getByRole('heading', { name: 'Agent proposals' }).waitFor()
  await closeDialog()
  assert.equal(await notice.count(), 0, 'a followed notice does not return')

  await push([])
  await push(['i'])
  await view.evaluate((proposal) => (window.answers['AgentAPI.Review'] = { ...proposal, before: 'a', after: 'b' }), entry('i'))
  await notice.getByRole('button', { name: 'Review' }).click()
  await openDialog.getByRole('button', { name: 'Accept change' }).waitFor()
  assert.deepEqual(await view.evaluate(() => window.calls.filter((call) => call.name === 'AgentAPI.Review').at(-1).args), [{ id: 'i' }])
  await closeDialog()

  await push(['j'])
  await notice.waitFor()
  await push([])
  await notice.waitFor({ state: 'detached' })
  await push(['k'])
  await notice.waitFor()
  await view.evaluate(() => {
    for (const listener of window.listeners['agent:state']) listener({ ...window.answers['AgentAPI.Get'], pending: [] })
    document.querySelector('#proposalNotice .proposal-review').click()
  })
  await settled()
  assert.equal(await openDialog.count(), 0, 'Review on a resolved proposal opens nothing')
  assert.equal(await notice.count(), 0)
  console.log('PASS a new proposal is announced without taking focus or replacing notices')

  await open({ kind: 'notebookName', parentId: null })
  const draft = openDialog.locator('input').first()
  await draft.fill('unsaved draft')
  await push(['l'])
  await settled()
  assert.equal(await notice.count(), 0, 'held while a dialog is open')
  assert.equal(await draft.inputValue(), 'unsaved draft')
  await view.clock.runFor(60000)
  await closeDialog()
  await notice.getByText('title l').waitFor()
  await open({ kind: 'notebookName', parentId: null })
  await notice.waitFor({ state: 'detached' })
  assert.equal(await openDialog.locator('#proposalNotice').count(), 0, 'a visible notice stays out of dialogs')
  await push(['l', 'm'])
  await push(['l'])
  await closeDialog()
  await notice.getByText('title l').waitFor()
  await push([])
  await open({ kind: 'notebookName', parentId: null })
  await push(['n'])
  await push([])
  await closeDialog()
  await settled()
  assert.equal(await notice.count(), 0, 'resolved while held: never announced')
  await view.keyboard.press('Control+k')
  await view.locator('#quickDialog[open]').waitFor()
  await push(['o'])
  await settled()
  assert.equal(await notice.count(), 0)
  await view.keyboard.press('Escape')
  await notice.waitFor()
  await ui({ focus: false })
  await notice.waitFor({ state: 'detached' })
  await ui({ focus: true })
  await settled()
  assert.equal(await notice.count(), 0, 'showing the panel retires the notice')
  console.log('PASS dialogs keep their drafts and hold the notice until they close')

  const pointAway = () => view.mouse.move(5, 5)
  const wait = async (milliseconds) => {
    await view.clock.runFor(milliseconds)
    await view.waitForTimeout(30)
    return notice.count()
  }
  await pointAway()
  await push(['t1'])
  await notice.waitFor()
  assert.equal(await wait(9000), 1)
  assert.equal(await wait(1500), 0, 'ten seconds')
  await push(['t2'])
  await notice.waitFor()
  assert.equal(await wait(8000), 1)
  await push(['t2', 't3'])
  assert.equal(await wait(8000), 1, 'ten seconds from the last arrival')
  await push(['t2', 't3', 't4'])
  assert.equal(await wait(8000), 1)
  await push(['t2', 't3', 't4', 't5'])
  assert.equal(await wait(4500), 1)
  assert.equal(await wait(2500), 0, 'thirty seconds at most')
  await push(['u1'])
  await notice.hover()
  assert.equal(await wait(40000), 1, 'pointing at it stops the countdown')
  await pointAway()
  assert.equal(await wait(11000), 0)
  await push(['u2'])
  await notice.getByRole('button', { name: 'Review' }).focus()
  await view.keyboard.press('Tab')
  assert.equal(await wait(40000), 1, 'focusing it stops the countdown')
  await view.locator('.cm-content').focus()
  assert.equal(await wait(11000), 0)
  console.log('PASS the notice lasts ten seconds, thirty at most, and waits while used')

  await view.emulateMedia({ reducedMotion: 'reduce' })
  await push(['r'])
  await notice.waitFor()
  const motion = await view.evaluate(() =>
    ['#proposalNotice', '#openPendingProposals', '#agentActivity', '.notice-stack'].map((selector) => {
      const element = document.querySelector(selector)
      const style = element && getComputedStyle(element)
      return style ? [style.animationName, style.transitionDuration] : null
    }),
  )
  for (const value of motion) if (value) assert.deepEqual(value, ['none', '0s'])
  await ui({ focus: false, sidebarHidden: true })
  await view.locator('.list-pane #agentActivity').waitFor()
  assert.equal(await view.locator('.app').evaluate((element) => getComputedStyle(element).transitionDuration), '0s')
  await view.emulateMedia({ reducedMotion: null })
  console.log('PASS with reduced motion nothing slides in or moves between panes')

  await push([])
  await ui({ sidebarHidden: false })
  const palette = async () => {
    await view.keyboard.press('Control+k')
    await view.locator('#quickQuery').fill('>review agent')
    await view.keyboard.press('Enter')
  }
  for (const run of [palette, () => view.keyboard.press('Control+Shift+A')]) {
    await run()
    await view.getByText('No agent proposals are waiting.').waitFor()
    assert.equal(await openDialog.count(), 0)
    await push(['s'])
    await run()
    await openDialog.getByRole('heading', { name: 'Agent proposals' }).waitFor()
    await closeDialog()
    await push([])
  }
  console.log('PASS Review agent proposals opens the list or says there are none')

  const contrast = () =>
    view.evaluate(() => {
      const light = (value) => {
        const [r, g, b] = value.match(/[\d.]+/g).slice(0, 3).map((part) => part / 255).map((c) => (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4))
        return 0.2126 * r + 0.7152 * g + 0.0722 * b
      }
      const probe = document.body.appendChild(document.createElement('div'))
      const color = (name) => {
        probe.style.color = `var(${name})`
        return getComputedStyle(probe).color
      }
      const ratios = []
      for (const ink of ['--agent-read-ink', '--agent-write-ink'])
        for (const background of ['--paper', '--list', '--sidebar', '--hover', '--nav-hover', '--selected']) {
          const [a, b] = [light(color(ink)), light(color(background))]
          ratios.push([ink, background, (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)])
        }
      probe.remove()
      return ratios
    })
  await view.goto(visibilityURL('shots'))
  await view.locator('#agentReview').waitFor()
  const dot = view.getByRole('img', { name: 'Unread agent change' })
  await dot.waitFor()
  for (const colorScheme of ['light', 'dark']) {
    await view.emulateMedia({ colorScheme })
    for (const theme of ['system', colorScheme]) {
      await view.evaluate(async (theme) => (await import('/src/composables/useTheme.ts')).useTheme().setTheme(theme), theme)
      for (const [ink, background, ratio] of await contrast())
        assert.ok(ratio >= 3, `${colorScheme}/${theme} ${ink} on ${background} is ${ratio.toFixed(2)}`)
    }
    await ui({ focus: false, sidebarHidden: false })
    await push([])
    await push([`${colorScheme}1`, `${colorScheme}2`])
    const color = await dot.evaluate((element) => getComputedStyle(element).backgroundColor)
    const capture = async (name) => {
      await view.waitForTimeout(450)
      if (process.env.SHOTS) await view.screenshot({ path: `${process.env.SHOTS}/${name}-${colorScheme}.png` })
    }
    await capture('sidebar')
    await ui({ sidebarHidden: true })
    await capture('hidden-sidebar')
    await push([])
    await ui({ focus: true })
    await push([`${colorScheme}3`, `${colorScheme}4`])
    await notice.waitFor()
    assert.equal(await pendingButton.evaluate((element) => getComputedStyle(element).color), color, 'dot and button share the color')
    await capture('focus')
    await ui({ focus: false, distractionFree: true })
    await capture('distraction-free')
    await ui({ distractionFree: false, sidebarHidden: false })
  }
  assert.deepEqual(pageErrors, [])
  console.log('PASS agent colors keep 3:1 contrast in both themes')

  const current = view.locator('.note-item[data-note="n"]')
  await current.click()
  await view.locator('.cm-content', { hasText: 'Changelog' }).waitFor()
  await view.evaluate(() => {
    const notes = window.answers['LibraryAPI.LoadLibrary'].notes
    const active = notes.find((note) => note.id === 'n')
    Object.assign(active, { body: active.body + '\n\nAgent addition', agentUnread: true, updatedAt: Date.now() })
    window.answers['LibraryAPI.MarkNoteAgentUnread'] = ({ unread }) => {
      active.agentUnread = unread
      return active
    }
    window.answers['LibraryAPI.SaveNoteEdit'] = ({ edit }) => new Promise((resolve) => {
      window.finishSavingActiveNote = () => {
        Object.assign(active, edit)
        resolve({ note: active })
      }
    })
    for (const listener of window.listeners['library:changed']) listener()
  })
  await view.locator('.cm-content', { hasText: 'Agent addition' }).waitFor()
  const activeDot = current.locator('.note-unread-dot')
  await activeDot.waitFor()
  assert.deepEqual(await activeDot.evaluate((element) => {
    const style = getComputedStyle(element)
    return [style.width, style.height, style.top, style.right]
  }), ['8px', '8px', '14px', '12px'])
  await view.locator('.cm-content').click()
  await view.keyboard.press('Control+End')
  await view.keyboard.type(' with my edit')
  await current.click()
  await view.waitForFunction(() => Boolean(window.finishSavingActiveNote))
  assert.equal(await activeDot.count(), 1, 'the marker waits for the draft save')
  await view.evaluate(() => window.finishSavingActiveNote())
  await activeDot.waitFor({ state: 'detached' })
  assert.equal(await current.getAttribute('aria-pressed'), 'true')
  assert.equal(await view.locator('.cm-content', { hasText: 'Agent addition with my edit' }).count(), 1)
  console.log('PASS clicking the open note acknowledges agent changes without switching notes')

  await view.evaluate(() => {
    const schedule = window.setTimeout
    const cancel = window.clearTimeout
    window.noticeTimers = new Set()
    window.setTimeout = (callback, delay, ...args) => {
      const id = schedule(callback, delay, ...args)
      if (delay === 10000) window.noticeTimers.add(id)
      return id
    }
    window.clearTimeout = (id) => {
      window.noticeTimers.delete(id)
      cancel(id)
    }
  })
  await ui({ focus: true })
  await push(['unmount'])
  await notice.waitFor()
  const timers = await view.evaluate(() => {
    const before = window.noticeTimers.size
    document.querySelector('#app').__vue_app__.unmount()
    return [before, window.noticeTimers.size]
  })
  assert.deepEqual(timers, [1, 0], 'unmount cancels the live proposal timer')
  console.log('PASS the proposal timer is canceled on unmount')
} finally {
  await browser?.close()
  await server.close()
}
