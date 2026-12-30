import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath = process.env.CHROME ?? readdirSync(cache).filter((n) => /^chromium-\d+$/.test(n)).sort().reverse().map((n) => join(cache, n, 'chrome-linux64/chrome')).find(existsSync)
const fixtures = JSON.parse(readFileSync(new URL('../../testdata/note-links.json', import.meta.url), 'utf8'))
const first = '00000000-0000-4000-8000-000000000001'
const second = '00000000-0000-4000-8000-000000000002'
const trashed = '00000000-0000-4000-8000-000000000003'
const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage()
  await page.addInitScript(({ first, second, trashed }) => {
    const notes = [
      { id: first, title: 'First', body: 'first body', status: 'Active', tags: [], updatedAt: 1000 },
      { id: second, title: 'Second', body: 'second body', status: 'Active', tags: [], updatedAt: 900 },
      { id: trashed, title: 'Trash', body: 'deleted', status: 'Active', tags: [], updatedAt: 800, deletedAt: 1 },
    ]
    const db = { notes, notebooks: [], templates: [] }
    const clone = (value) => JSON.parse(JSON.stringify(value))
    const listeners = new Map()
    window.calls = []
    window.linkReady = 0
    window.emitNoteLink = (link, sequence) => (listeners.get('note:open') ?? []).forEach((fn) => fn({ link, sequence }))
    const api = {
      LoadLibrary: () => ({ data: clone(db) }),
      SearchNotes: () => ({ data: clone(notes.filter((n) => !n.deletedAt)) }),
      GetUIState: () => ({ data: { noteId: second } }),
      UpdateUIState: () => ({}),
      NoteLinksReady: () => { window.linkReady++; return { link: `dotnote:${first}`, sequence: 1 } },
      SaveNoteEdit: (request) => {
        const note = notes.find((n) => n.id === request.id)
        Object.assign(note, request.edit)
        window.calls.push({ action: 'save', id: request.id, body: request.edit.body })
        return { data: { note: clone(note) } }
      },
      GetWorkspaceSettings: () => ({ data: { order: 'updated-desc', fontSize: 14, previewFontSize: 14, fontFamily: 'mono', fontWeight: 400, lineHeight: 1.6, wrap: true, statusBars: true, shortcuts: {} } }),
      ListTemplates: () => ({ data: [] }), ListNotebookTemplates: () => ({ data: [] }),
      IndexStatus: () => ({ data: '' }), GetOnboarding: () => ({ data: { hidden: true, completed: [] } }), Status: () => ({ data: [] }),
    }
    window.go = new Proxy({}, { get: () => new Proxy({}, { get: () => new Proxy({}, { get: (_, method) => async (...args) => api[method]?.(...args) ?? {} }) }) })
    window.runtime = new Proxy({ EventsOnMultiple: (name, callback) => { const current = listeners.get(name) ?? []; current.push(callback); listeners.set(name, current); return () => listeners.set(name, current.filter((fn) => fn !== callback)) } }, { get: (target, name) => target[name] ?? (() => () => {}) })
    Object.defineProperty(navigator, 'clipboard', { value: { writeText: async (value) => { window.copied = value } }, configurable: true })
  }, { first, second, trashed })
  await page.goto(server.resolvedUrls.local[0])
  await page.waitForFunction(() => window.linkReady === 1)
  const selected = () => page.evaluate(async () => (await import('/src/composables/useNoteList.ts')).useNoteList().noteId.value)
  const waitSelected = (id) => page.waitForFunction(async (id) => (await import('/src/composables/useNoteList.ts')).useNoteList().noteId.value === id, id)
  await waitSelected(first)
  const parsed = await page.evaluate(async (cases) => {
    const { parseNoteLink } = await import('/src/utils/noteLinks.ts')
    return cases.map(({ input }) => parseNoteLink(input))
  }, fixtures)
  for (let i = 0; i < fixtures.length; i++) {
    const expected = fixtures[i].canonical
    if (!expected) { assert.equal(parsed[i], null, fixtures[i].input); continue }
    assert.equal(parsed[i].id, expected.slice('dotnote:'.length, 'dotnote:'.length + 36))
    const fragment = expected.split('#')[1] ?? ''
    const lines = /^L(\d+)(?:-L(\d+))?$/i.exec(fragment)
    if (lines) assert.deepEqual(parsed[i].lines, { from: Number(lines[1]), to: Number(lines[2] ?? lines[1]) })
    else assert.equal(parsed[i].anchor, fragment)
  }
  assert.equal(await page.evaluate(async () => (await import('/src/utils/noteLinks.ts')).parseNoteLink('dotnote:' + 'x'.repeat(8192))), null)
  await page.evaluate(async ({ first, second }) => {
    const { useNoteSave } = await import('/src/composables/useNoteSave.ts')
    useNoteSave().editBody(first, 'unsaved text\nsecond line\nthird line')
    window.emitNoteLink(`dotnote:${second}`, 2)
  }, { first, second })
  await waitSelected(second)
  assert.ok(await page.evaluate((id) => window.calls.some((call) => call.action === 'save' && call.id === id && call.body === 'unsaved text\nsecond line\nthird line'), first))
  await page.evaluate(() => window.emitNoteLink('invalid-note-link', 3))
  await page.waitForFunction(async () => (await import('/src/stores/uiStore.ts')).useUiStore().error === 'Invalid note link.')
  assert.equal(await selected(), second)
  await page.evaluate((id) => window.emitNoteLink(`dotnote:${id}`, 4), trashed)
  await page.waitForFunction(async () => (await import('/src/stores/uiStore.ts')).useUiStore().error.includes('not found'))
  assert.equal(await selected(), second)
  await page.evaluate(async ({ first, second }) => {
    const modal = (await import('/src/stores/modalStore.ts')).useModalStore()
    modal.open({ kind: 'notebookName', parentId: null })
    window.emitNoteLink(`dotnote:${second}`, 5)
    window.emitNoteLink(`dotnote:${first}`, 6)
  }, { first, second })
  await page.waitForTimeout(150)
  assert.equal(await selected(), second)
  await page.evaluate(async () => (await import('/src/stores/modalStore.ts')).useModalStore().close())
  await waitSelected(first)
  await page.evaluate(async () => (await import('/src/composables/useNoteList.ts')).useNoteList().stepNote(-1))
  await waitSelected(second)
  await page.evaluate(async (id) => (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'noteContext', noteId: id }), second)
  await page.getByRole('button', { name: 'Copy address', exact: true }).click()
  assert.equal(await page.evaluate(() => window.copied), `dotnote:${second}`)
  await page.evaluate((id) => window.emitNoteLink(`dotnote:${id}#L2-L3`, 7), first)
  await waitSelected(first)
  await page.waitForFunction(async () => {
    const { EditorView } = await import('/node_modules/.vite/deps/@codemirror_view.js')
    const root = document.querySelector('.cm-editor')
    const view = root && EditorView.findFromDOM(root)
    return view && view.state.selection.main.from === view.state.doc.line(2).from && view.state.selection.main.to === view.state.doc.line(3).to
  })
  console.log('PASS shared links, startup, save, dialogs, history, missing notes and copy address')
} finally {
  await browser?.close()
  await server.close()
}
