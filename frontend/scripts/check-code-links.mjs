import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath = process.env.CHROME ?? readdirSync(cache).filter((n) => /^chromium-\d+$/.test(n)).sort().reverse().map((n) => join(cache, n, 'chrome-linux64/chrome')).find(existsSync)

const stub = () => {
  const notes = [
    { id: 'n1', notebookId: 'child', title: 'In a notebook', body: 'x', status: 'Active', tags: [], updatedAt: 2 },
    { id: 'n2', title: 'Unfiled', body: 'x', status: 'Active', tags: [], updatedAt: 1 },
  ]
  const backend = (window.backend = {
    editor: { editor: 'custom', terminal: '', command: 'edit {file}' },
    folders: { child: '/wrong' },
    linked: false,
    chosen: '',
    rejectFolder: false,
    rejectEditor: false,
    opened: [],
  })
  const fail = (code, message) => { throw JSON.stringify({ code, message }) }
  const folder = () => {
    const own = backend.folders.child
    return { data: { folder: own ?? backend.folders.parent ?? '', linked: backend.linked, inherited: !own && !!backend.folders.parent } }
  }
  const options = () => ({ data: { settings: { ...backend.editor }, editors: ['code'], terminals: [] } })
  const api = {
    LoadLibrary: () => ({ data: { notes, notebooks: [{ id: 'parent', name: 'Parent' }, { id: 'child', name: 'Child', parentId: 'parent' }] } }),
    SearchNotes: () => ({ data: notes }),
    GetUIState: () => ({ data: { view: 'preview', noteId: 'n1' } }),
    GetWorkspaceSettings: () => ({ data: { order: 'updated-desc', fontSize: 14, previewFontSize: 14, fontFamily: 'mono', wrap: true, shortcuts: {} } }),
    RenderNote: () => ({ data: '<p><a href="src/main.go#L3">main.go</a></p>' }),
    ListTemplates: () => ({ data: [] }), ListNotebookTemplates: () => ({ data: [] }), Status: () => ({ data: [] }),
    IndexStatus: () => ({ data: '' }), GetOnboarding: () => ({ data: { hidden: true, completed: [] } }),
    ChooseDirectory: () => ({ data: backend.chosen }),
    GetEditor: options,
    SetEditor: (request) => {
      if (backend.rejectEditor) fail('code-link:editor:invalid', 'Choose an installed native editor.')
      backend.editor = { editor: request.editor, terminal: request.terminal, command: request.command }
      return options()
    },
    GetFolder: folder,
    SetFolder: (request) => {
      if (backend.rejectFolder) fail('code-link:folder:invalid', 'Choose an existing project folder.')
      if (request.folder) backend.folders[request.notebookId] = request.folder
      else delete backend.folders[request.notebookId]
      return folder()
    },
    OpenCode: (request) => { backend.opened.push(request); return {} },
  }
  window.go = new Proxy({}, { get: () => new Proxy({}, { get: () => new Proxy({}, { get: (_, method) => async (...args) => api[method]?.(...args) ?? {} }) }) })
  window.runtime = new Proxy({}, { get: () => () => () => {} })
}

const server = await createServer({ server: { host: '127.0.0.1', port: 0 }, logLevel: 'error' })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage({ viewport: { width: 1200, height: 900 } })
  const errors = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.addInitScript(stub)
  await page.goto(server.resolvedUrls.local[0])
  const link = page.locator('#preview a', { hasText: 'main.go' })
  await link.waitFor()
  const backend = (patch = {}) => page.evaluate((patch) => JSON.parse(JSON.stringify(Object.assign(window.backend, patch))), patch)
  const uiError = () => page.evaluate(async () => (await import('/src/stores/uiStore.ts')).useUiStore().error)
  const clearError = () => page.evaluate(async () => { (await import('/src/stores/uiStore.ts')).useUiStore().error = '' })
  const waitError = (text) => page.waitForFunction(async (text) => (await import('/src/stores/uiStore.ts')).useUiStore().error.includes(text), text)
  const editor = page.locator('#codeLinkEditor')
  const openPreferences = async () => {
    await page.evaluate(async () => (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences', tab: 'editor' }))
    await editor.waitFor()
  }
  const closePreferences = async () => {
    await page.locator('#closeSettings').click()
    await editor.waitFor({ state: 'detached' })
  }

  await openPreferences()
  await page.waitForFunction(() => document.querySelector('#codeLinkEditor').value === 'custom')
  await editor.selectOption('code')
  await page.waitForFunction(() => window.backend.editor.editor === 'code')
  await editor.selectOption('custom')
  await page.waitForFunction(() => window.backend.editor.editor === 'custom')
  assert.equal((await backend()).editor.command, 'edit {file}')
  assert.equal(await page.locator('#codeLinkCommand').inputValue(), 'edit {file}')
  await closePreferences()
  await openPreferences()
  assert.equal(await editor.inputValue(), 'custom', 'going back to the saved custom command persists')
  await editor.selectOption('')
  await page.waitForFunction(() => window.backend.editor.editor === '')
  assert.equal((await backend()).editor.command, 'edit {file}', 'clearing the editor keeps the command')
  await backend({ rejectEditor: true })
  await editor.selectOption('code')
  await waitError('installed native editor')
  await page.waitForFunction(() => document.querySelector('#codeLinkEditor').value === '')
  await editor.selectOption('custom')
  await page.locator('#codeLinkCommand').waitFor()
  assert.equal((await backend()).editor.editor, '')
  await backend({ rejectEditor: false })
  await page.locator('#codeLinkCommand').fill('other {file}')
  await page.locator('#codeLinkCommand').press('Enter')
  await page.waitForFunction(() => window.backend.editor.editor === 'custom' && window.backend.editor.command === 'other {file}')
  await clearError()
  console.log('PASS code editor choices persist, clear and recover from a failed save')

  const path = page.locator('#codeFolderPath')
  await path.getByText('/wrong', { exact: true }).waitFor()
  await backend({ chosen: '/bad', rejectFolder: true })
  await page.locator('#chooseCodeFolder').click()
  await waitError('existing project folder')
  assert.equal(await path.innerText(), '/wrong')
  await clearError()
  await backend({ chosen: '', rejectFolder: false })
  await page.locator('#chooseCodeFolder').click()
  await page.waitForTimeout(100)
  assert.equal((await backend()).folders.child, '/wrong', 'cancelling keeps the folder')
  await backend({ chosen: '/right' })
  await page.locator('#chooseCodeFolder').click()
  await path.getByText('/right', { exact: true }).waitFor()
  await backend({ folders: { child: '/right', parent: '/parent' } })
  await page.locator('#clearCodeFolder').click()
  await path.getByText('/parent', { exact: true }).waitFor()
  await page.getByText('uses the folder of a parent notebook').waitFor()
  assert.equal(await page.locator('#clearCodeFolder').count(), 0, 'an inherited folder is not cleared here')
  await closePreferences()
  await backend({ linked: true })
  await openPreferences()
  await page.getByText('uses its linked folder').waitFor()
  assert.equal(await page.locator('#chooseCodeFolder').count(), 0)
  await closePreferences()
  console.log('PASS the project folder can be corrected and cleared in Preferences')

  await backend({ linked: false, folders: {}, chosen: '/bad', rejectFolder: true })
  await link.click()
  await waitError('existing project folder')
  assert.deepEqual((await backend()).opened, [])
  await clearError()
  await backend({ chosen: '/right', rejectFolder: false })
  await link.click()
  await page.waitForFunction(() => window.backend.opened.length === 1)
  assert.deepEqual((await backend()).opened, [{ notebookId: 'child', path: 'src/main.go', line: 3 }], 'a rejected folder asks again')
  assert.equal(await uiError(), '')

  await page.locator('.note-item', { hasText: 'Unfiled' }).click()
  await page.waitForFunction(async () => (await import('/src/composables/useNoteList.ts')).useNoteList().noteId.value === 'n2')
  await link.waitFor()
  await link.click()
  await waitError('Move this note to a notebook')
  assert.equal((await backend()).opened.length, 1)
  await openPreferences()
  await page.getByText('Open a note that is in a notebook').waitFor()
  assert.equal(await page.locator('#chooseCodeFolder').count(), 0)
  assert.deepEqual(errors, [])
  console.log('PASS code links ask again after a rejected folder and explain unfiled notes')
} finally {
  await browser?.close()
  await server.close()
}
