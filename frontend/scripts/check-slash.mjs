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
const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage()
  const url = `${server.resolvedUrls.local[0]}__slash-check`
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `
    <!doctype html><div class="editor-host" style="height: 560px; width: 760px"></div>
    <script type="module">
      import '/src/styles/app.css'
      import '/src/styles/themes.css'
      import { createMarkdownEditor } from '/src/editor/markdownEditor.ts'
      window.changes = []
      window.picks = 0
      window.editor = createMarkdownEditor(document.querySelector('.editor-host'), {
        change(id, body) { window.changes.push([id, body]) },
        autocomplete: {
          noteSuggestions: () => [{ id: 'id', title: 'Other note', body: 'body text', notebook: 'Work' }],
          createNoteFromQuery: async () => null,
          openNote() {},
          noteLinkText: (note) => '[' + note.title + '](dotnote:' + note.id + ')',
          pickAttachment: () => { window.picks++; return new Promise((done) => { window.finishPick = done }) },
        },
      })
    </script>`,
    }),
  )
  await page.goto(url)
  await page.waitForFunction(() => window.editor)
  const menu = page.locator('.cm-tooltip-autocomplete')
  const body = () => page.evaluate(() => window.editor.getBody())
  const selected = () => page.evaluate(() => window.editor.captureRange().text)
  const range = () =>
    page.evaluate(() => {
      const { from, to } = window.editor.captureRange()
      return [from, to]
    })
  const load = (value, line = 1, id = 'test') =>
    page.evaluate(
      ([text, line, id]) => {
        window.editor.setNote(id, text, true)
        window.editor.focus()
        window.editor.goToLine(line)
      },
      [value, line, id],
    )
  const end = () => page.keyboard.press('End')
  // Waits past CodeMirror's guard against accepting a menu that just opened.
  const accept = async (label) => {
    await menu.locator('li[aria-selected] .cm-completionLabel', { hasText: label }).waitFor()
    await page.waitForTimeout(100)
    await page.keyboard.press('Enter')
    await menu.waitFor({ state: 'hidden' })
  }
  const run = async (typed, label) => {
    await page.keyboard.type(typed)
    await accept(label)
  }
  const undo = () => page.keyboard.press('Control+z')
  const labels = () => menu.locator('.cm-completionLabel').allTextContents()
  const alerts = ['Note', 'Tip', 'Important', 'Warning', 'Caution']

  await load('')
  await page.keyboard.type('/')
  await menu.waitFor()
  assert.deepEqual(await labels(), [
    'Heading 1', 'Heading 2', 'Heading 3', 'Heading 4',
    'Bulleted list', 'Numbered list', 'Task list', 'Code block', 'Blockquote',
    'Horizontal rule', 'Table', 'Image', 'Remote image',
    ...alerts.map((name) => `${name} alert`), 'Link', 'Note link',
  ])
  await page.keyboard.type('alert')
  await menu.getByText('Heading 1').waitFor({ state: 'detached' })
  assert.deepEqual(await labels(), alerts.map((name) => `${name} alert`))
  // Escape leaves what was typed; Tab does not accept.
  await page.keyboard.press('Escape')
  await menu.waitFor({ state: 'hidden' })
  assert.equal(await body(), '/alert')
  await load('some /table')
  await end()
  await page.waitForTimeout(200)
  assert.equal(await menu.count(), 0, 'only at the start of a line')

  for (const [typed, label, expected, selection] of [
    ['/heading', 'Heading 1', '# '],
    ['/heading4', null],
    ['/bulleted', 'Bulleted list', '- '],
    ['/code', 'Code block', '```\n\n```'],
    ['/link', 'Link', '[text](url)', 'text'],
    ['/remote', 'Remote image', '![alt](https://)'],
    ...alerts.map((name) => [`/${name}`, `${name} alert`, `> [!${name.toUpperCase()}]\n> `]),
  ]) {
    if (!label) continue
    await load('')
    await run(typed, label)
    assert.equal(await body(), expected, label)
    assert.equal((await selected()) ?? '', selection ?? '', label)
    await undo()
    assert.equal(await body(), typed, `undo ${label}`)
  }
  await load('')
  await page.keyboard.type('/heading')
  await menu.waitFor()
  await page.waitForTimeout(100)
  for (let i = 0; i < 3; i++) await page.keyboard.press('ArrowDown')
  await accept('Heading 4')
  assert.equal(await body(), '#### ')

  await load('')
  await run('/link', 'Link')
  await page.keyboard.type('Docs')
  assert.equal(await body(), '[Docs](url)')
  await load('')
  await run('/remote', 'Remote image')
  assert.deepEqual(await range(), [15, 15])
  await page.keyboard.type('example.invalid/a.png')
  assert.equal(await body(), '![alt](https://example.invalid/a.png)')
  await load('')
  await run('/code', 'Code block')
  assert.deepEqual(await range(), [3, 3])
  await page.keyboard.type('js')
  assert.equal(await body(), '```js\n\n```')
  await load('tail')
  await run('/code', 'Code block')
  assert.equal(await body(), '```\n\n```\ntail')

  // The table: selected header, one undo, and apart from the text around it.
  const table = '| Column 1 | Column 2 |\n| --- | --- |\n|  |  |'
  for (const [name, initial, line, expected] of [
    ['empty note', '', 1, `${table}\n`],
    ['text above', 'above\n', 2, `above\n\n${table}\n`],
    ['text below', '\nbelow', 1, `${table}\n\nbelow`],
    ['both sides', 'above\n\nbelow', 2, `above\n\n${table}\n\nbelow`],
    ['already apart', 'above\n\n\n\nbelow', 3, `above\n\n${table}\n\nbelow`],
  ]) {
    await load(initial, line)
    await run('/table', 'Table')
    assert.equal(await body(), expected, name)
    assert.equal(await selected(), 'Column 1', name)
    await undo()
    const lines = initial.split('\n')
    lines[line - 1] = '/table'
    assert.equal(await body(), lines.join('\n'), `undo ${name}`)
  }
  await load('tail')
  await run('/table', 'Table')
  assert.equal(await body(), `${table}\n\ntail`, 'text on the same line')
  await page.keyboard.type('Name')
  assert.equal(await body(), `${table.replace('Column 1', 'Name')}\n\ntail`)
  await undo()
  await undo()
  assert.equal(await body(), '/tabletail')

  // The attachment picker: cancelled, chosen, and answered too late.
  const picking = async (initial = '', line = 1, id = 'test') => {
    await load(initial, line, id)
    await run('/image', 'Image')
  }
  const finish = async (link) => {
    await page.evaluate((link) => window.finishPick(link), link)
    await page.waitForTimeout(50)
  }
  await picking('a\n\nb', 2)
  assert.equal(await body(), 'a\n\nb', 'nothing is left while picking')
  await finish('')
  assert.equal(await body(), 'a\n\nb', 'cancelled')
  await picking('a\n\nb', 2)
  await finish('![p](dotnote-asset:x.png)')
  assert.equal(await body(), 'a\n![p](dotnote-asset:x.png)\nb')
  await page.keyboard.type('!')
  assert.equal(await body(), 'a\n![p](dotnote-asset:x.png)!\nb')
  await picking('a\n\nb', 2)
  await page.evaluate(() => window.editor.applyRemote('test', 'new first\na\n\nb'))
  await finish('[f](dotnote-asset:x.pdf)')
  assert.equal(await body(), 'new first\na\n[f](dotnote-asset:x.pdf)\nb', 'follows outside edits')
  await picking('', 1, 'one')
  await page.evaluate(() => {
    window.editor.setNote('two', 'other note')
    window.changes = []
  })
  await finish('![p](dotnote-asset:x.png)')
  assert.equal(await body(), 'other note')
  assert.deepEqual(await page.evaluate(() => window.changes), [])
  await picking('', 1, 'one')
  await page.evaluate(() => {
    window.editor.setNote('two', 'other note')
    window.editor.setNote('one', '')
    window.changes = []
  })
  await finish('![p](dotnote-asset:x.png)')
  assert.equal(await body(), '', 'a reopened note is not written either')
  assert.deepEqual(await page.evaluate(() => window.changes), [])

  // Text of the menu and its panel, against what is painted behind it.
  const contrasts = () =>
    page.evaluate(() => {
      const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
      const rgba = (color) => {
        canvas.clearRect(0, 0, 1, 1)
        canvas.fillStyle = color
        canvas.fillRect(0, 0, 1, 1)
        return [...canvas.getImageData(0, 0, 1, 1).data]
      }
      const background = (el) => {
        for (; el; el = el.parentElement) {
          const color = rgba(getComputedStyle(el).backgroundColor)
          if (color[3] === 255) return color
        }
        return [255, 255, 255]
      }
      const light = ([r, g, b]) => {
        const f = (v) => ((v /= 255) <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)
        return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
      }
      const measure = (el) => {
        const [a, b] = [light(rgba(getComputedStyle(el).color)), light(background(el))]
        return (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05)
      }
      return [...document.querySelectorAll('.cm-completionLabel, .cm-completionDetail, .cm-completionInfo, .dn-table-toolbar button, .dn-image-toolbar button, .dn-selection-toolbar button')].map((el) => ({
        text: el.textContent.slice(0, 30),
        selected: Boolean(el.closest('[aria-selected]')),
        ratio: measure(el),
        surface: light(background(el)),
      }))
    })
  const shots = process.env.SLASH_SHOTS
  for (const [system, theme, dark] of [
    ['light', '', false],
    ['dark', '', true],
    ['light', 'dark', true],
    ['dark', 'light', false],
  ]) {
    await page.emulateMedia({ colorScheme: system })
    await page.evaluate((theme) => {
      if (theme) document.documentElement.dataset.theme = theme
      else delete document.documentElement.dataset.theme
    }, theme)
    for (const [typed, wait] of [['/', '.cm-completionDetail'], ['[[', '.cm-completionInfo'], ['> [!', '.cm-completionDetail'], [':roc', '.cm-completionDetail']]) {
      await load('')
      await page.keyboard.type(typed)
      await page.locator(wait).first().waitFor()
      const found = await contrasts()
      assert.ok(found.some((item) => item.selected) && found.some((item) => !item.selected))
      for (const item of found) {
        const where = `${system}/${theme || 'system'} ${typed} ${item.text} ${item.ratio.toFixed(2)}`
        assert.ok(item.ratio >= 4.5, where)
        assert.ok(dark ? item.surface < 0.1 : item.surface > 0.5, `surface ${where}`)
      }
      if (shots && !theme) await page.screenshot({ path: `${shots}/menu-${system}-${typed === '/' ? 'slash' : typed === '[[' ? 'note' : typed === ':roc' ? 'emoji' : 'alert'}.png` })
      await page.keyboard.press('Escape')
    }
    // The toolbars are CodeMirror tooltips too, and it would paint them light.
    for (const [text, keys, bar] of [
      ['| a | b |\n| - | - |\n| 1 | 2 |', '', '.dn-table-toolbar'],
      ['![a](https://example.invalid/a.png)', '', '.dn-image-toolbar'],
      ['some words', 'Control+a', '.dn-selection-toolbar'],
    ]) {
      await load(text)
      if (keys) await page.keyboard.press(keys)
      await page.locator(bar).waitFor()
      for (const item of await contrasts()) {
        const where = `${system}/${theme || 'system'} ${bar} ${item.text} ${item.ratio.toFixed(2)}`
        assert.ok(item.ratio >= 4.5, where)
        assert.ok(dark ? item.surface < 0.1 : item.surface > 0.5, `surface ${where}`)
      }
    }
  }
  if (shots) {
    await page.emulateMedia({ colorScheme: 'dark' })
    await page.evaluate(() => delete document.documentElement.dataset.theme)
    await load('| a | b |\n| - | - |\n| 1 | 2 |')
    await page.locator('.dn-table-toolbar').waitFor()
    await page.screenshot({ path: `${shots}/table-toolbar-dark.png` })
  }

  const settle = () => page.waitForTimeout(250)
  const erase = async () => {
    await settle()
    await page.keyboard.press('Backspace')
  }
  const offered = async (label) => {
    await menu.locator('.cm-completionLabel', { hasText: label }).first().waitFor()
    await page.waitForTimeout(100)
  }
  const closed = async (why) => {
    await settle()
    assert.equal(await menu.count(), 0, why)
  }
  for (const [typed, extra, label] of [
    ['/tab', 'x', 'Table'],
    [':rock', 'q', ':rocket:'],
    ['> [!NO', 'x', 'NOTE'],
    ['[[Oth', '', 'Other note'],
  ]) {
    await load('')
    await page.keyboard.type(typed)
    await offered(label)
    if (extra) {
      await page.keyboard.type(extra)
      await menu.waitFor({ state: 'hidden' })
    } else {
      await page.keyboard.type(']')
      await closed(`${typed} closes once the trigger is gone`)
    }
    await erase()
    await offered(label)
  }
  await load('plain words')
  await end()
  await erase()
  await closed('erasing plain text opens nothing')

  for (const [typed, label] of [['/ta', 'Table'], ['[[Oth', 'Other note'], [':rock', ':rocket:'], ['> [!NO', 'NOTE']]) {
    await load('')
    await page.keyboard.type(typed)
    await offered(label)
    await page.keyboard.press('Escape')
    await menu.waitFor({ state: 'hidden' })
    await erase()
    await closed(`${typed} stays dismissed after erasing`)
    await erase()
    await closed(`${typed} stays dismissed after erasing again`)
  }
  await load('')
  await page.keyboard.type('/tab')
  await offered('Table')
  await page.keyboard.press('Escape')
  await erase()
  await page.keyboard.type('b')
  await offered('Table')
  await page.keyboard.press('Escape')
  await menu.waitFor({ state: 'hidden' })
  await page.keyboard.press('Control+Space')
  await offered('Table')
  await load('/tab')
  await end()
  await page.keyboard.press('Control+Space')
  await offered('Table')
  await page.keyboard.press('Escape')
  await load('/tab', 1, 'another')
  await end()
  await erase()
  await offered('Table')
  await page.keyboard.press('Escape')

  // Vim: inserting from the menu stays in INSERT and typing replaces.
  await page.evaluate(() => window.editor.setVim(true))
  const mode = page.locator('.vim-mode-indicator')
  for (const [typed, label, expected] of [
    ['/table', 'Table', `${table.replace('Column 1', 'Name')}\n`],
    ['/link', 'Link', '[Name](url)'],
  ]) {
    await load('', 1, `vim ${label}`)
    await page.keyboard.press('i')
    await run(typed, label)
    await page.waitForTimeout(100)
    assert.equal(await mode.textContent(), 'INSERT', label)
    await page.keyboard.type('Name')
    assert.equal(await body(), expected, `vim ${label}`)
    assert.equal(await mode.textContent(), 'INSERT')
    // Any typing leaves CodeMirror's completion pending for a moment.
    await page.waitForTimeout(200)
    await page.keyboard.press('Escape')
    assert.equal(await mode.textContent(), 'NORMAL')
  }
  for (const [text, keys] of [
    ['/tabx', ['x']],
    ['/tabxy', ['X']],
    ['/tabx', ['Backspace']],
    ['> [!NOxy', ['X']],
  ]) {
    await load(text, 1, `vim erase ${keys} ${text}`)
    await page.keyboard.press('$')
    for (const key of keys) await page.keyboard.press(key)
    await closed(`vim normal ${keys} ${text}`)
  }
  await load('', 1, 'vim insert erase')
  await page.keyboard.press('i')
  await page.keyboard.type('/tabx')
  await menu.waitFor({ state: 'hidden' })
  await erase()
  await offered('Table')
  assert.equal(await mode.textContent(), 'INSERT')
  await page.keyboard.press('Escape')
  await menu.waitFor({ state: 'hidden' })
  await load('', 1, 'vim image')
  await page.keyboard.press('i')
  await run('/image', 'Image')
  await finish('![p](dotnote-asset:x.png)')
  assert.equal(await mode.textContent(), 'INSERT')
  assert.equal(await body(), '![p](dotnote-asset:x.png)')

  await page.evaluate(() => window.editor.setVim(false))
  const fenced = async (value, line = 1) => {
    await load(value, line, `fence ${Math.random()}`)
    await end()
  }
  const dismissed = async () => {
    await page.waitForTimeout(250)
    assert.equal(await menu.isVisible(), false)
  }

  await fenced('')
  await run('```ts', 'TypeScript')
  assert.equal(await body(), '```ts\n\n```')
  assert.deepEqual(await range(), [6, 6])

  await fenced('')
  await run('```go', 'Go')
  assert.equal(await body(), '```go\n\n```')

  await fenced('')
  await run('```', 'Plain text')
  assert.equal(await body(), '```\n\n```')
  assert.deepEqual(await range(), [4, 4])

  await fenced('```\ncode\n```')
  await run('js', 'JavaScript')
  assert.equal(await body(), '```js\ncode\n```', 'no second closing fence')
  assert.deepEqual(await range(), [6, 6])

  await fenced('```\n```')
  await run('py', 'Python')
  assert.equal(await body(), '```python\n\n```')

  await fenced('\n\n```python\nx = 1\n```')
  await run('```sql', 'SQL')
  assert.equal(await body(), '```sql\n\n```\n\n```python\nx = 1\n```')

  await fenced('> ')
  await run('```rust', 'Rust')
  assert.equal(await body(), '> ```rust\n> \n> ```')

  await fenced('- ')
  await run('```yaml', 'YAML')
  assert.equal(await body(), '- ```yaml\n  \n  ```')

  await fenced('```js\ncode\n', 3)
  await page.keyboard.type('```')
  await dismissed()
  await fenced('```js\ncode\n```')
  await page.locator('.cm-line').last().click()
  await end()
  await dismissed()
  await fenced('text ')
  await page.keyboard.type('```ts')
  await dismissed()

  await fenced('')
  await page.keyboard.type('```tsx')
  await offered('TSX')
  await page.keyboard.type('qq')
  await menu.waitFor({ state: 'hidden' })
  await page.keyboard.press('Backspace')
  await page.keyboard.press('Backspace')
  await offered('TSX')
  await page.keyboard.press('Escape')
  await menu.waitFor({ state: 'hidden' })
  await page.keyboard.press('Backspace')
  await dismissed()
  assert.equal(await body(), '```ts')

  await fenced('- a\n- ', 2)
  await page.keyboard.type(':smi')
  await menu.waitFor()
  await page.keyboard.press('Tab')
  assert.equal(
    (await body()).startsWith('- a\n- :smi'),
    true,
    'Tab does not indent while the menu is open',
  )

  console.log('PASS slash menu')
} finally {
  await browser?.close()
  await server.close()
}
