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

const lists = {
  'nests under a numbered item': [
    '1. uno\n2. dos\n3. tres', 2, 'Tab', '1. uno\n   1. dos\n2. tres',
  ],
  'moves children and continuations': [
    '- a\n- b\n  more\n  - child\n- c', 2, 'Tab',
    '- a\n  - b\n    more\n    - child\n- c',
  ],
  'moves a subitem up with its children': [
    '- a\n  - b\n    more\n    - child\n- c', 2, 'Shift+Tab',
    '- a\n- b\n  more\n  - child\n- c',
  ],
  'leaves the first item': ['- a\n- b', 1, 'Tab', '- a\n- b'],
  'leaves a top level item': ['- a\n- b', 2, 'Shift+Tab', '- a\n- b'],
  'nests a task': ['- [ ] a\n- [x] b', 2, 'Tab', '- [ ] a\n  - [x] b'],
  'uses the width of the parent marker': [
    '10. a\n11. b', 2, 'Tab', '10. a\n    1. b',
  ],
  'continues an existing sublist': [
    '1. a\n   1. b\n2. c\n3. d', 3, 'Tab', '1. a\n   1. b\n   2. c\n2. d',
  ],
  'keeps followers as children when moving up': [
    '1. a\n   1. b\n   2. c\n2. d', 2, 'Shift+Tab',
    '1. a\n2. b\n   1. c\n3. d',
  ],
  'keeps the start of a list': [
    '4. a\n5. b\n6. c', 2, 'Tab', '4. a\n   1. b\n5. c',
  ],
  'shifts children when a marker grows': [
    '8. a\n9. b\n   - x\n     1. y', 2, 'Tab',
    '8. a\n   1. b\n      - x\n        1. y',
  ],
  'leaves other lists and code alone': [
    '1. uno\n2. dos\n3. tres\n\ntext\n\n5. other\n7. list\n\n```\n1. code\n3. code\n```',
    2, 'Tab',
    '1. uno\n   1. dos\n2. tres\n\ntext\n\n5. other\n7. list\n\n```\n1. code\n3. code\n```',
  ],
  'leaves unaffected sublists alone': [
    '1. a\n   5. keep\n   9. keep\n2. b\n3. c', 5, 'Tab',
    '1. a\n   5. keep\n   9. keep\n2. b\n   1. c',
  ],
  'nests an empty bullet': ['- a\n- ', 2, 'Tab', '- a\n  - '],
  'moves an empty bullet up': ['- a\n  - ', 2, 'Shift+Tab', '- a\n- '],
  'nests an empty numbered item': ['1. a\n2. ', 2, 'Tab', '1. a\n   1. '],
  'moves an empty numbered item up': [
    '1. a\n   1. ', 2, 'Shift+Tab', '1. a\n2. ',
  ],
  'nests inside a quote': ['> - a\n> - b', 2, 'Tab', '> - a\n>   - b'],
  'accepts a parenthesis delimiter': [
    '1) a\n2) b\n3) c', 2, 'Tab', '1) a\n   1) b\n2) c',
  ],
}
const selections = {
  'nests every selected item': [
    '1. a\n2. b\n3. c\n4. d', 2, 3, 'Tab', '1. a\n   1. b\n   2. c\n2. d',
  ],
  'moves every selected item up': [
    '- a\n  - b\n  - c\n- d', 2, 3, 'Shift+Tab', '- a\n- b\n- c\n- d',
  ],
  'ignores text around the list': [
    'intro\n\n- a\n- b', 1, 4, 'Tab', 'intro\n\n- a\n  - b',
  ],
}

const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage()
  page.setDefaultTimeout(5000)
  const errors = []
  page.on('pageerror', (error) => errors.push(error.message))
  const url = `${server.resolvedUrls.local[0]}__editing-check`
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `
    <!doctype html><button id="before">Before</button>
    <div class="editor-host" style="height: 560px; width: 760px"></div>
    <button id="after">After</button>
    <script type="module">
      import '/src/styles/app.css'
      import '/src/styles/themes.css'
      import { createMarkdownEditor } from '/src/editor/markdownEditor.ts'
      window.calls = []
      window.requests = []
      const pending = (kind) => (url) =>
        new Promise((resolve) => window.requests.push({ kind, url, resolve }))
      window.editor = createMarkdownEditor(document.querySelector('.editor-host'), {
        change() {},
        pasteLinks: { title: pending('title'), snippet: pending('snippet') },
        suggestions: {
          suggest: async () => { window.calls.push(1); return ' ghost' },
          cancel() {},
          delay: 50,
        },
      })
    </script>`,
    }),
  )
  await page.goto(url)
  await page.waitForFunction(() => window.editor)
  const content = page.locator('.cm-content')
  const body = () => page.evaluate(() => window.editor.getBody())
  const load = (value, line = 1) =>
    page.evaluate(
      ([text, line]) => {
        window.editor.setNote('n' + Math.random(), text, true)
        window.editor.focus()
        window.editor.goToLine(line)
      },
      [value, line],
    )
  const undo = () => page.evaluate(() => window.editor.undo())
  const inEditor = () =>
    page.evaluate(() => Boolean(document.activeElement?.closest('.cm-editor')))

  const failures = []
  const expect = async (name, expected) => {
    const actual = await body()
    if (actual !== expected)
      failures.push(`${name}: ${JSON.stringify(actual)} != ${JSON.stringify(expected)}`)
  }
  for (const [name, [source, line, key, expected]] of Object.entries(lists)) {
    await load(source, line)
    await page.keyboard.press('End')
    await page.keyboard.press(key)
    await expect(name, expected)
    assert.equal(await inEditor(), true, `${name} moved the focus`)
    if (source !== expected) {
      await undo()
      await expect(`${name} undo`, source)
    }
  }
  for (const [name, [source, from, to, key, expected]] of Object.entries(selections)) {
    await load(source)
    await page.evaluate(([a, b]) => window.editor.selectLines(a, b), [from, to])
    await page.keyboard.press(key)
    await expect(name, expected)
    await undo()
    await expect(`${name} undo`, source)
  }
  assert.deepEqual(failures, [])

  await load('- a\n- b', 2)
  await page.keyboard.press('End')
  await page.keyboard.press('Tab')
  await page.keyboard.type('!')
  assert.equal(await body(), '- a\n  - b!')

  for (const [name, source, line] of [
    ['a paragraph', 'text', 1],
    ['code inside a list', '- a\n\n  ```\n  code\n  ```', 4],
  ]) {
    await load(source, line)
    await page.keyboard.press('Tab')
    assert.equal(await body(), source, name)
    assert.equal(await inEditor(), false, `${name} must release Tab`)
  }
  await load('- a\n- b', 2)
  await page.keyboard.press('Control+m')
  await page.keyboard.press('Tab')
  assert.equal(await body(), '- a\n- b')
  assert.equal(await inEditor(), false, 'Ctrl+M releases Tab')
  await page.evaluate(() => window.editor.focus())
  await page.keyboard.press('Control+m')

  await load('- a\n- b', 2)
  await page.evaluate(() => window.editor.setSuggestions(true))
  await page.keyboard.press('End')
  await page.keyboard.type('c')
  await page.locator('.ai-ghost').waitFor()
  await page.keyboard.press('Tab')
  assert.equal(await body(), '- a\n- bc ghost', 'a suggestion wins over a list')

  await load('one\ntwo\nthree')
  await page.evaluate(() => (window.calls.length = 0))
  const lines = content.locator('.cm-line')
  const atStart = async (index, options = {}) => {
    const box = await lines.nth(index).boundingBox()
    await page.mouse.click(box.x + 1, box.y + box.height / 2, options)
  }
  const withCtrl = async (index) => {
    await page.keyboard.down('Control')
    await atStart(index)
    await page.keyboard.up('Control')
  }
  await atStart(0)
  await withCtrl(1)
  await withCtrl(2)
  await page.keyboard.type('- ')
  assert.equal(await body(), '- one\n- two\n- three')
  await page.waitForTimeout(250)
  assert.equal(await page.evaluate(() => window.calls.length), 0)
  assert.equal(await page.evaluate(() => window.editor.captureRange()), null)
  await undo()
  assert.equal(await body(), 'one\ntwo\nthree', 'one undo for every cursor')

  await load('one\ntwo\nthree')
  await page.keyboard.press('Control+Alt+ArrowDown')
  await page.keyboard.press('Control+Alt+ArrowDown')
  await page.keyboard.type('> ')
  assert.equal(await body(), '> one\n> two\n> three')
  await page.keyboard.press('Backspace')
  assert.equal(await body(), 'one\ntwo\nthree', 'Backspace applies to every cursor')
  await page.keyboard.press('Escape')
  await page.keyboard.type('!')
  assert.equal((await body()).split('!').length, 2, 'Escape keeps one cursor')

  await load('abcdef\nabcdef\nabcdef')
  const columnBox = async (index) => {
    const box = await lines.nth(index).boundingBox()
    const at = await lines.nth(index).evaluate((line) => {
      const range = document.createRange()
      range.setStart(line.firstChild, 2)
      range.setEnd(line.firstChild, 2)
      return range.getBoundingClientRect().x
    })
    return { x: at, y: box.y + box.height / 2 }
  }
  const rectangle = async () => {
    const first = await columnBox(0)
    const last = await columnBox(2)
    await page.keyboard.down('Alt')
    await page.mouse.move(first.x, first.y)
    await page.mouse.down()
    await page.mouse.move(last.x, last.y, { steps: 5 })
    await page.mouse.up()
    await page.keyboard.up('Alt')
  }
  await rectangle()
  await page.keyboard.type('X')
  assert.equal(await body(), 'abXcdef\nabXcdef\nabXcdef')
  await undo()
  assert.equal(await body(), 'abcdef\nabcdef\nabcdef')
  await page.evaluate(() => window.editor.selectLines(1, 3))
  await rectangle()
  await page.keyboard.type('Y')
  assert.equal(
    await body(),
    'abYcdef\nabYcdef\nabYcdef',
    'Alt+drag starts a rectangle even over a selection',
  )

  const dragged = () =>
    page.evaluate(() => {
      const data = new DataTransfer()
      const line = document.querySelector('.cm-line')
      line.dispatchEvent(
        new DragEvent('dragstart', { bubbles: true, cancelable: true, dataTransfer: data }),
      )
      document.querySelector('.cm-content').dispatchEvent(new DragEvent('dragend', { bubbles: true }))
      return data.getData('Text')
    })
  await load('drag this text\nsecond')
  await page.evaluate(() => window.editor.selectLines(1, 1))
  assert.equal(await dragged(), 'drag this text')

  const run = (name) => page.evaluate((name) => window.editor.command(name), name)
  const renamed = 'foo a foo b foo c foo'
  await load(renamed)
  await page.keyboard.press('Home')
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight')
  await run('selectNextOccurrence')
  await page.keyboard.type('bar')
  assert.equal(await body(), 'bar a bar b foo c foo')
  await undo()
  assert.equal(await body(), renamed)
  await load(renamed)
  await page.keyboard.press('Home')
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight')
  await run('selectAllOccurrences')
  await page.keyboard.type('bar')
  assert.equal(await body(), 'bar a bar b bar c bar')
  await undo()
  assert.equal(await body(), renamed)

  await load('- a\n- b', 2)
  await page.evaluate(() => window.editor.setSuggestions(false))
  await page.evaluate(() => window.editor.setVim(true))
  await page.locator('.vim-mode-indicator').waitFor({ state: 'attached' })
  await load('- a\n- b', 2)
  await page.keyboard.press('Tab')
  assert.equal(await body(), '- a\n- b', 'Vim normal mode keeps Tab')
  await load('- a\n- b', 2)
  await page.keyboard.press('A')
  await page.keyboard.press('Tab')
  assert.equal(await body(), '- a\n  - b', 'Vim insert mode indents')

  const megabyte = (make) => {
    let text = ''
    for (let i = 0; text.length < 1 << 20; i++) text += make(i)
    return text
  }
  const lastLine = (text) => text.trimEnd().split('\n').length
  const large = async (name, doc, from, to) => {
    await page.evaluate(
      ([doc, from, to]) => {
        window.editor.setNote('large' + Math.random(), doc, true)
        window.editor.focus()
        if (from === to) window.editor.goToLine(from)
        else window.editor.selectLines(from, to)
      },
      [doc, from, to],
    )
    const started = Date.now()
    await page.keyboard.press('Tab')
    assert.notEqual(await body(), doc, `${name} was not indented`)
    assert.equal(await inEditor(), true, `${name} moved the focus`)
    assert.ok(Date.now() - started < 8000, `${name} took too long`)
  }
  await page.evaluate(() => window.editor.setVim(false))
  const shortLists = megabyte((i) => `Heading ${i}\n\n- a\n- b\n\n`)
  await large('the last of many lists', shortLists, lastLine(shortLists), lastLine(shortLists))
  const oneList = megabyte((i) => `${i + 1}. item with some ordinary words\n`)
  await large('the second item of a 1 MB list', oneList, 2, 2)
  await large('a whole 1 MB list', oneList, 1, lastLine(oneList))
  const prose = megabyte((i) => `Paragraph ${i} with some ordinary words.\n\n`)
  await load(prose, 1)
  await page.keyboard.press('Tab')
  assert.equal(await inEditor(), false, 'a large note without a list releases Tab')
  assert.deepEqual(errors, [])
  console.log('PASS multiple cursors, occurrences and list indentation')

  await page.evaluate(() => window.editor.setVim(false))
  const offer = page.locator('.dn-paste-options')
  const button = (name) => offer.getByRole('button', { name })
  const requests = () => page.evaluate(() => window.requests.length)
  const paste = (text) =>
    page.evaluate((text) => {
      const data = new DataTransfer()
      data.setData('text/plain', text)
      document.querySelector('.cm-content').dispatchEvent(
        new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true }),
      )
    }, text)
  const at = async (value, line = 1) => {
    await load(value, line)
    await page.keyboard.press('End')
  }
  const answer = async (value) => {
    await page.evaluate((value) => window.requests.at(-1).resolve(value), value)
    await page.waitForTimeout(30)
  }
  const pasted = 'https://example.com/page'
  const code = 'https://github.com/o/r/blob/main/src/app.ts#L10-L11'

  await at('see ')
  await paste(pasted)
  assert.equal(await body(), `see ${pasted}`)
  await offer.waitFor()
  assert.equal(await inEditor(), true)
  assert.equal(await button('Insert code').count(), 0)
  await page.keyboard.type(' next')
  assert.equal(await offer.count(), 0)
  assert.equal(await body(), `see ${pasted} next`)
  await at('')
  await paste(pasted)
  await offer.waitFor()
  await page.keyboard.press('Escape')
  assert.equal(await offer.count(), 0)
  await at('')
  await paste(pasted)
  await button('Keep URL').click()
  assert.equal(await offer.count(), 0)
  assert.equal(await body(), pasted)
  await at('')
  await paste(pasted)
  await page.keyboard.press('ArrowLeft')
  assert.equal(await offer.count(), 0)

  await load('word')
  await page.evaluate(() => window.editor.selectLines(1, 1))
  await paste(pasted)
  assert.equal(await body(), `[word](${pasted})`)
  assert.equal(await offer.count(), 0)
  for (const [name, value, line] of [
    ['a fenced block', '```\n\n```', 2],
    ['inline code', '`x `', 1],
    ['a link destination', '[a](', 1],
    ['an autolink', '<', 1],
    ['an indented block', '    ', 1],
  ]) {
    await load(value, line)
    await page.keyboard.press('End')
    if (name === 'inline code') await page.keyboard.press('ArrowLeft')
    await paste(pasted)
    assert.ok((await body()).includes(pasted), name)
    assert.equal(await offer.count(), 0, `no offer inside ${name}`)
  }
  await at('')
  await paste(`${pasted} and more`)
  assert.equal(await offer.count(), 0)
  assert.equal(await requests(), 0, 'nothing is requested without choosing')

  const choose = async (name, value = '', line = 1, address = pasted) => {
    await at(value, line)
    await paste(address)
    await button(name).click()
    assert.equal(await inEditor(), true, 'choosing keeps the focus')
    assert.equal(await offer.count(), 0)
  }
  await choose('Use page title', 'see ')
  assert.equal(await requests(), 1)
  await answer('Guía [v2] <mark>*x*</mark> a|b $y$')
  assert.equal(
    await body(),
    `see [Guía \\[v2\\] \\<mark\\>\\*x\\*\\</mark\\> a\\|b \\$y\\$](${pasted})`,
  )
  await undo()
  assert.equal(await body(), `see ${pasted}`, 'one undo restores the URL')

  await choose('Use page title', '', 1, 'https://example.com/a_(b)')
  await answer('T')
  assert.equal(await body(), '[T](<https://example.com/a_(b)>)')

  await choose('Use page title')
  await answer(null)
  assert.equal(await body(), pasted)

  await choose('Use page title')
  await page.evaluate(() => window.editor.setNote('other', 'other note'))
  await answer('Late')
  assert.equal(await body(), 'other note')

  await choose('Use page title', 'first\n\n', 3)
  await page.keyboard.type(' typed after')
  await page.evaluate(() => window.editor.goToLine(1))
  await page.keyboard.type('before ')
  await answer('Moved')
  assert.equal(await body(), `before first\n\n[Moved](${pasted}) typed after`)

  await choose('Use page title')
  await page.keyboard.type('/more')
  await answer('Extended')
  assert.equal(await body(), `${pasted}/more`)
  await choose('Use page title')
  await page.keyboard.press('Backspace')
  await answer('Shortened')
  assert.equal(await body(), pasted.slice(0, -1))

  const snippet = { code: 'const a = 1\n  return `x`', fence: '```', filename: 'app.ts', firstLine: 10 }
  const block = (indent = '') =>
    ['```ts filename="app.ts" line=10', 'const a = 1', '  return `x`', '```', code].join(`\n${indent}`)
  await choose('Insert code', '', 1, code)
  assert.equal(await page.evaluate(() => window.requests.at(-1).kind), 'snippet')
  await answer(snippet)
  assert.equal(await body(), block())
  await undo()
  assert.equal(await body(), code)
  for (const [value, expected] of [
    ['text ', `text \n${block()}`],
    ['- ', `- ${block('  ')}`],
    ['> ', `> ${block('> ')}`],
    ['1. item ', `1. item \n   ${block('   ')}`],
    ['- [ ] ', `- [ ] ${block('  ')}`],
  ]) {
    await choose('Insert code', value, 1, code)
    await answer(snippet)
    assert.equal(await body(), expected, `snippet after ${value}`)
  }
  await choose('Insert code', '', 1, code)
  await answer({ ...snippet, code: '```js\nx\n```', fence: '````', filename: 'a "b".zzz' })
  assert.equal(
    await body(),
    ['````text filename="a \\"b\\".zzz" line=10', '```js', 'x', '```', '````', code].join('\n'),
  )

  const focused = () =>
    page.evaluate(() => document.activeElement?.closest('.dn-paste-options') && document.activeElement.textContent)
  const asked = await requests()
  await at('')
  await paste(code)
  await page.keyboard.press('Alt+Enter')
  for (const [key, label] of [
    [null, 'Keep URL'],
    ['ArrowRight', 'Use page title'],
    ['Tab', 'Insert code'],
    ['Tab', 'Keep URL'],
    ['Shift+Tab', 'Insert code'],
    ['ArrowLeft', 'Use page title'],
  ]) {
    if (key) await page.keyboard.press(key)
    assert.equal(await focused(), label)
  }
  await page.waitForTimeout(100)
  assert.equal(await focused(), 'Use page title', 'the focus stays on the options')
  await page.keyboard.press('Escape')
  assert.equal(await inEditor(), true)
  assert.equal(await offer.count(), 0)
  assert.equal(await body(), code)
  assert.equal(await requests(), asked, 'walking the options requests nothing')

  await at('')
  await paste(pasted)
  await page.keyboard.press('Alt+Enter')
  await page.keyboard.press('Enter')
  assert.equal(await inEditor(), true, 'Keep URL returns to the editor')
  assert.equal(await offer.count(), 0)
  await at('')
  await paste(pasted)
  await page.keyboard.press('Alt+Enter')
  await page.keyboard.press('Tab')
  await page.keyboard.press('Enter')
  assert.equal(await inEditor(), true, 'choosing returns to the editor')
  assert.equal(await requests(), asked + 1)
  await answer('Chosen')
  assert.equal(await body(), `[Chosen](${pasted})`)
  await page.evaluate(() => window.editor.setVim(true))
  await page.locator('.vim-mode-indicator').waitFor({ state: 'attached' })
  await load('', 1)
  await page.keyboard.press('i')
  await paste(pasted)
  await page.keyboard.press('Alt+Enter')
  assert.equal(await focused(), 'Keep URL', 'Alt+Enter works in Vim insert mode')
  await page.keyboard.press('Escape')
  assert.equal(await inEditor(), true)
  await page.evaluate(() => window.editor.setVim(false))
  assert.deepEqual(errors, [])
  console.log('PASS pasted link options')
} finally {
  await browser?.close()
  await server.close()
}
