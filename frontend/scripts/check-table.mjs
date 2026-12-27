// Tables from the keyboard, and when their toolbar shows.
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
const table = '| a | b |\n| --- | --- |\n| 1 | 2 |'
const stub = (body) => {
  const note = { id: 'n', notebookId: 'b', title: 'T', body, tags: [], status: 'Active', updatedAt: 1, createdAt: 1 }
  let settings = { order: 'updated-desc', fontSize: 14, previewFontSize: 15, fontFamily: 'mono', wrap: true, shortcuts: {} }
  const api = {
    LoadLibrary: () => ({ data: { notebooks: [{ id: 'b', name: 'B' }], notes: [note] } }),
    SearchNotes: () => ({ data: [note] }),
    ListTemplates: () => ({ data: [] }),
    ListNotebookTemplates: () => ({ data: [] }),
    IndexStatus: () => ({ data: '' }),
    GetOnboarding: () => ({ data: { hidden: false, completed: [] } }),
    SaveNoteEdit: () => ({ data: { note, copy: null } }),
    GetWorkspaceSettings: () => ({ data: settings }),
    UpdateWorkspaceSettings: ({ patch }) => ({ data: (settings = { ...settings, ...patch }) }),
    GetUIState: () => ({ data: {} }), Get: () => ({}), Load: () => ({}), State: () => ({}),
  }
  const methods = new Proxy({}, { get: (_, name) => async (...args) => JSON.parse(JSON.stringify(api[name]?.(...args) ?? null)) })
  window.go = { wailsadapter: new Proxy({}, { get: () => methods }) }
  window.runtime = new Proxy({ ClipboardGetText: async () => '', ClipboardSetText: async () => true }, { get: (o, p) => o[p] ?? (() => () => {}) })
}

const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const origin = server.resolvedUrls.local[0]
  const page = await browser.newPage()
  page.setDefaultTimeout(5000)
  await page.goto(`${origin}__table`)
  await page.evaluate(async () => {
    window.runtime = { ClipboardGetText: async () => '', ClipboardSetText: async () => true }
    document.body.innerHTML = '<div class="editor-host" id="t" style="height:300px"></div>'
    const { createMarkdownEditor } = await import('/src/editor/markdownEditor.ts')
    window.editor = createMarkdownEditor(document.getElementById('t'), { change() {} })
  })
  let serial = 0
  const load = (body, line = 1) =>
    page.evaluate(
      ([id, body, line]) => {
        window.editor.setNote(id, body)
        window.editor.focus()
        window.editor.goToLine(line)
      },
      [`n${++serial}`, body, line],
    )
  const body = () => page.evaluate(() => window.editor.getBody())
  const keys = async (...all) => {
    for (const key of all)
      await (key.startsWith('=') ? page.keyboard.type(key.slice(1)) : page.keyboard.press(key))
  }
  const expect = async (name, start, line, all, wanted) => {
    await load(start, line)
    await keys(...all)
    assert.equal(await body(), wanted, name)
  }
  const bar = page.locator('.dn-table-toolbar')

  for (const vim of [false, true]) {
    await page.evaluate((vim) => window.editor.setVim(vim), vim)
    const home = vim ? ['Escape', '=0i', 'ArrowRight'] : ['Home', 'ArrowRight']
    const at = (name) => `${vim ? 'vim: ' : ''}${name}`
    await load('')
    await keys(...(vim ? ['=i'] : []), '=/table')
    await page.locator('.cm-tooltip-autocomplete').waitFor()
    // The menu ignores Enter just after it opens.
    await page.waitForTimeout(150)
    await keys('Enter', '=Name', 'Tab', '=State', 'Tab', '=T1', 'Tab', '=ok', 'Tab', '=T2')
    assert.equal(
      await body(),
      '| Name | State |\n| --- | --- |\n| T1 | ok |\n| T2 |  |\n',
      at('fill a new table'),
    )
    await expect(at('content is kept'), table, 1, [...home, 'Tab', '=x'], '| a | bx |\n| --- | --- |\n| 1 | 2 |')
    await expect(at('over the separator'), table, 1, [...home, 'Tab', 'Tab', '=x'], '| a | b |\n| --- | --- |\n| 1x | 2 |')
    await expect(at('backwards'), table, 3, [...home, 'Shift+Tab', '=x'], '| a | bx |\n| --- | --- |\n| 1 | 2 |')
    await expect(at('no way before the first'), table, 1, [...home, 'Shift+Tab', '=x'], '|x a | b |\n| --- | --- |\n| 1 | 2 |')
    await expect(at('enter goes down'), table, 1, [...home, 'Tab', 'Enter', '=x'], '| a | b |\n| --- | --- |\n| 1 | 2x |')
    await expect(at('enter adds a row'), table, 3, [...home, 'Tab', 'Enter', '=x'], `${table}\n|  | x |`)
    await expect(at('enter leaves an empty row'), table, 3, [...home, 'Enter', 'Enter', '=out'], `${table}\nout`)
    await expect(at('escaped pipe'), '| a\\|b | c |\n| --- | --- |\n| 1 | 2 |', 1, [...home, 'Tab', '=x'], '| a\\|b | cx |\n| --- | --- |\n| 1 | 2 |')
    await expect(at('code block'), '```\n| a | b |\n| --- | --- |\n```', 3, [...(vim ? ['Escape', '=A'] : ['End']), 'Enter', '=x'], '```\n| a | b |\n| --- | --- |\nx\n```')
    if (vim) {
      await load(table, 3)
      await keys('Escape', '=$', 'Tab')
      assert.equal(await body(), table, 'Tab adds no row in normal mode')
    }
  }
  await page.evaluate(() => window.editor.setVim(false))

  await expect('undo a new row', table, 3, ['End', 'Tab', 'Control+z'], table)
  await expect('a table after a list keeps Tab', `- a\n- b\n\n${table}`, 4, ['Home', 'ArrowRight', 'Tab', '=x'], '- a\n- b\n\n| a | bx |\n| --- | --- |\n| 1 | 2 |')
  await expect('a list before a table keeps Tab', `- a\n- b\n\n${table}`, 2, ['End', 'Tab'], `- a\n  - b\n\n${table}`)
  await expect('above the table', table, 1, ['Home', 'Enter'], `\n${table}`)
  await load(table, 3)
  await bar.waitFor()
  await keys('Shift+End')
  await page.locator('.dn-selection-toolbar').waitFor()
  assert.equal(await bar.count(), 0, 'one toolbar at a time')
  await keys('End')
  await bar.waitFor()
  await page.close()

  // The preference, from its shortcut.
  const app = await browser.newPage({ viewport: { width: 1300, height: 800 } })
  app.setDefaultTimeout(5000)
  await app.addInitScript(stub, table)
  await app.goto(origin)
  const shown = app.locator('.dn-table-toolbar')
  await app.locator('.cm-content').click()
  await shown.waitFor()
  await app.keyboard.press('Control+Shift+T')
  await app.getByText('Table toolbar off').waitFor()
  assert.equal(await shown.count(), 0)
  await app.keyboard.press('Tab')
  assert.equal(await app.evaluate(() => document.activeElement.className.includes('cm-content')), true, 'the keys work without it')
  await app.keyboard.press('Control+Shift+T')
  await shown.waitFor()

  const calls = () => app.evaluate(() => window.duplicated)
  await app.evaluate(() => {
    window.duplicated = 0
    const api = window.go.wailsadapter.LibraryAPI
    window.go = {
      wailsadapter: new Proxy({}, {
        get: () => new Proxy({}, {
          get: (_, name) =>
            name === 'DuplicateNote'
              ? async () => {
                  window.duplicated++
                  return new Promise(() => {})
                }
              : api[name],
        }),
      }),
    }
  })
  await app.locator('.cm-content').click()
  await app.keyboard.press('Control+Home')
  await app.keyboard.press('Control+k')
  await app.keyboard.type('Select next occurrence')
  await app.getByText('Select next occurrence').last().waitFor()
  await app.keyboard.press('Enter')
  await app.keyboard.press('Control+d')
  await app.waitForTimeout(100)
  assert.equal(await calls(), 1, 'Ctrl+D still duplicates the note')
  await app.close()

  const second = await browser.newPage({ viewport: { width: 1300, height: 800 } })
  second.setDefaultTimeout(5000)
  await second.addInitScript(stub, 'foo a foo b foo c foo')
  await second.addInitScript(() => {
    const api = window.go.wailsadapter.LibraryAPI
    const settings = window.go.wailsadapter.SettingsAPI
    const editor = { context: 'editor' }
    window.go = {
      wailsadapter: new Proxy({}, {
        get: () => new Proxy({}, {
          get: (_, name) =>
            name === 'GetWorkspaceSettings'
              ? async () => {
                  const loaded = await settings.GetWorkspaceSettings()
                  loaded.data.shortcuts = {
                    selectNextOccurrence: { ...editor, keys: 'Ctrl+Shift+J' },
                    selectAllOccurrences: { ...editor, keys: 'Ctrl+Shift+L' },
                  }
                  return loaded
                }
              : api[name],
        }),
      }),
    }
  })
  await second.goto(origin)
  const written = () => second.locator('.cm-content').innerText()
  const selectFirst = async () => {
    await second.locator('.cm-content').click()
    await second.keyboard.press('Control+Home')
    for (let i = 0; i < 3; i++) await second.keyboard.press('Shift+ArrowRight')
  }
  await selectFirst()
  await second.keyboard.press('Control+Shift+J')
  await second.keyboard.type('two')
  assert.equal(await written(), 'two a two b foo c foo', 'Ctrl+Shift+J adds the next one')
  await second.keyboard.press('Control+z')
  await second.keyboard.press('Escape')
  await selectFirst()
  await second.keyboard.press('Control+Shift+L')
  await second.keyboard.type('all')
  assert.equal(await written(), 'all a all b all c all', 'Ctrl+Shift+L selects all')
  await second.close()
  console.log('PASS tables')
} finally {
  await browser?.close()
  await server.close()
}
