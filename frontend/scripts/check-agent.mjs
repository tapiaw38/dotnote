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
    return { data: answers[`${api}.${method}`] ?? {} }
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
  console.log('PASS agent changes are marked in the editor')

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
