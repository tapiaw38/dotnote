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
  const url = `${server.resolvedUrls.local[0]}__editor-check`
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `
    <!doctype html><button id="outside">Outside</button>
    <div class="editor-host" style="height: 350px; margin: 72px 12px 0"></div>
    <script type="module">
      import '/src/styles/app.css'
      import '/src/styles/themes.css'
      import { createMarkdownEditor } from '/src/editor/markdownEditor.ts'
      window.editor = createMarkdownEditor(document.querySelector('.editor-host'), {
        change() {}, editWithAI() { window.aiTarget = editor.captureRange().text },
        autocomplete: {
          noteSuggestions(query) {
            return [{ id: 'id', title: 'Other note', body: 'body text', notebook: 'Work' }]
              .filter((note) => note.title.toLowerCase().includes(query.toLowerCase()))
          },
          async createNoteFromQuery(query) {
            return { id: 'new-id', title: query }
          },
          openNote() {},
          noteLinkText: (note) => '[' + (note.title || 'Untitled note') + '](dotnote:' + note.id + ')'
        }
      })
    </script>`,
    }),
  )
  await page.goto(url)
  await page.waitForFunction(() => window.editor)
  const bar = page.getByRole('group', { name: 'Selection formatting' })
  const content = page.getByRole('textbox', { name: 'Markdown editor' })
  const body = () => page.evaluate(() => window.editor.getBody())
  const selection = () => page.evaluate(() => window.editor.captureRange().text)
  const load = (value) =>
    page.evaluate((text) => {
      window.editor.setNote('test', text, true)
      window.editor.focus()
    }, value)
  const pick = (name) => bar.getByRole('button', { name, exact: true }).click()

  await load('Selected text')
  assert.equal(await bar.isVisible(), false)
  const cursor = page.locator('.cm-cursor')
  await cursor.waitFor()
  assert.equal(
    await cursor.evaluate((el) => getComputedStyle(el).borderLeftWidth),
    '2px',
  )
  const host = page.locator('.editor-host')
  await host.evaluate((el) => {
    el.dataset.cursorStyle = 'block'
  })
  const block = await cursor.evaluate((el) => ({
    width: el.getBoundingClientRect().width,
    radius: getComputedStyle(el).borderRadius,
    background: getComputedStyle(el).backgroundColor,
  }))
  assert.ok(block.width >= 4)
  assert.equal(block.radius, '0px')
  assert.notEqual(block.background, 'rgba(0, 0, 0, 0)')
  await page.keyboard.type('x')
  assert.equal(await body(), 'xSelected text')
  await load('Selected text')
  await host.evaluate((el) => {
    el.dataset.cursorStyle = 'bar'
  })
  assert.equal(
    await cursor.evaluate((el) => getComputedStyle(el).borderLeftWidth),
    '2px',
  )
  const blinkOffsets = () =>
    page.locator('.cm-cursorLayer').evaluate((layer) =>
      layer
        .getAnimations()[0]
        ?.effect.getKeyframes()
        .map((frame) => frame.offset),
    )
  assert.deepEqual(await blinkOffsets(), [0, 0.4, 0.6, 0.7, 0.9, 1])
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.waitForFunction(
    () =>
      document.querySelector('.cm-cursorLayer').getAnimations().length === 0,
    null,
    { timeout: 2500 },
  )
  await page.emulateMedia({ reducedMotion: 'no-preference' })
  const textBox = await content.locator('.cm-line').evaluate((line) => {
    const range = document.createRange()
    range.selectNodeContents(line)
    return range.getBoundingClientRect().toJSON()
  })
  await page.mouse.move(textBox.left + 1, textBox.top + textBox.height / 2)
  await page.mouse.down()
  await page.mouse.move(textBox.right + 2, textBox.top + textBox.height / 2, {
    steps: 8,
  })
  await page.mouse.up()
  await bar.waitFor()
  const highlight = page.locator('.cm-selectionBackground').first()
  for (const [theme, color] of [
    ['dark', 'rgba(166, 137, 250, 0.3)'],
    ['light', 'rgba(124, 59, 237, 0.3)'],
  ]) {
    await page.evaluate((theme) => {
      document.documentElement.dataset.theme = theme
    }, theme)
    assert.equal(
      await highlight.evaluate((el) => getComputedStyle(el).backgroundColor),
      color,
    )
  }
  await page.waitForFunction(() =>
    document.querySelector('.dn-selection-toolbar.cm-tooltip-above'),
  )
  const rect = await bar.boundingBox()
  assert.ok(rect.y + rect.height < (await content.boundingBox()).y + 4)
  await pick('Bold')
  assert.equal(await body(), '**Selected text**')
  assert.equal(await selection(), 'Selected text')
  await pick('Bold')
  assert.equal(await body(), 'Selected text')
  await page.evaluate(() => {
    window.__copied = null
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText: (text) => { window.__copied = text; return Promise.resolve() } },
    })
  })
  await pick('Copy as Markdown')
  assert.equal(await page.evaluate(() => window.__copied), 'Selected text')
  assert.equal(await body(), 'Selected text')
  await page.evaluate(() => {
    const input = document.createElement('input')
    input.id = 'externalInput'
    input.style = 'position:fixed;right:8px;top:8px;width:180px'
    document.body.append(input)
  })
  await load('Selected text')
  await page.evaluate(() => window.editor.command('selectAll'))
  await page.waitForTimeout(50)
  const selectedBox = await page.locator('.cm-selectionBackground').first().boundingBox()
  const inputBox = await page.locator('#externalInput').boundingBox()
  await page.mouse.move(selectedBox.x + selectedBox.width / 2, selectedBox.y + selectedBox.height / 2)
  await page.mouse.down()
  await page.mouse.move(inputBox.x + 20, inputBox.y + inputBox.height / 2, { steps: 12 })
  await page.mouse.up()
  await page.waitForTimeout(100)
  const dropped = await page.locator('#externalInput').inputValue()
  assert.equal(dropped, 'Selected text')
  assert.equal(await body(), 'Selected text')
  assert.equal(await selection(), 'Selected text')
  assert.equal(await content.getAttribute('contenteditable'), 'true')
  // Multi-line Markdown reaches the clipboard and another field exactly, and
  // neither sends nor edits anything.
  const markdown = '- item [a](dotnote:x)\n  - nested\n\n```js\nconst a = 1\n\tif (a) {}\n```'
  await load(`before\n${markdown}\nafter`)
  await page.evaluate(() => {
    document.querySelector('#externalInput').remove()
    const form = document.createElement('form')
    form.style = 'position:fixed;right:8px;top:8px'
    form.innerHTML = '<textarea id="externalInput"></textarea>'
    window.submitted = 0
    form.addEventListener('submit', (e) => { e.preventDefault(); window.submitted++ })
    document.body.append(form)
    window.editor.selectLines(2, 8)
  })
  assert.equal(await selection(), markdown)
  await pick('Copy as Markdown')
  assert.equal(await page.evaluate(() => window.__copied), markdown)
  await pick('Copy link to selected lines')
  assert.equal(await page.evaluate(() => window.__copied), '[Note](dotnote:test#L2-L8)')
  assert.equal(await body(), `before\n${markdown}\nafter`)
  const dragFrom = await page.locator('.cm-line').nth(2).evaluate((line) => {
    const range = document.createRange()
    range.selectNodeContents(line)
    return range.getBoundingClientRect().toJSON()
  })
  const area = await page.locator('#externalInput').boundingBox()
  await page.mouse.move(dragFrom.left + 10, dragFrom.top + dragFrom.height / 2)
  await page.mouse.down()
  await page.mouse.move(area.x + 20, area.y + area.height / 2, { steps: 12 })
  await page.mouse.up()
  await page.waitForTimeout(100)
  assert.equal(await page.locator('#externalInput').inputValue(), markdown)
  assert.equal(await body(), `before\n${markdown}\nafter`)
  assert.equal(await selection(), markdown)
  assert.equal(await page.evaluate(() => window.submitted), 0)
  // Dropped where nothing accepts text, everything stays.
  await page.mouse.move(dragFrom.left + 10, dragFrom.top + dragFrom.height / 2)
  await page.mouse.down()
  await page.mouse.move(5, 5, { steps: 12 })
  await page.mouse.up()
  await page.waitForTimeout(100)
  assert.equal(await body(), `before\n${markdown}\nafter`)
  assert.equal(await selection(), markdown)
  assert.equal(await content.getAttribute('contenteditable'), 'true')
  await page.evaluate(() => document.querySelector('#externalInput').closest('form').remove())

  // Line links from the gutter, with and without a selection.
  await load('one\ntwo\nthree\nfour')
  await page.evaluate(() => window.editor.setLineNumbers(true))
  const gutterLine = (n) =>
    page.locator('.cm-lineNumbers .cm-gutterElement').filter({ hasText: new RegExp(`^${n}$`) })
  const menuItem = page.locator('.cm-gutter-menu button')
  await gutterLine(3).click({ button: 'right' })
  await menuItem.click()
  assert.equal(await page.evaluate(() => window.__copied), '[Note](dotnote:test#L3)')
  await page.evaluate(() => window.editor.selectLines(1, 2))
  await gutterLine(4).click({ button: 'right' })
  assert.equal(await menuItem.textContent(), 'Copy link to lines 1–4')
  await menuItem.click()
  assert.equal(await page.evaluate(() => window.__copied), '[Note](dotnote:test#L1-L4)')
  assert.equal(await page.locator('.cm-gutter-menu').count(), 0)
  assert.equal(await body(), 'one\ntwo\nthree\nfour')
  await page.evaluate(() => window.editor.setLineNumbers(false))
  await load('Selected text')
  await page.evaluate(() => window.editor.command('selectAll'))
  await page.waitForTimeout(50)
  await pick('Edit with AI')
  assert.equal(await page.evaluate(() => window.aiTarget), 'Selected text')
  await page.keyboard.press('Escape')
  await bar.waitFor({ state: 'hidden' })
  assert.equal(await selection(), 'Selected text')
  await page.keyboard.press('ArrowLeft')
  await page.keyboard.press('Shift+End')
  await bar.waitFor()
  await page.locator('#outside').focus()
  await bar.waitFor({ state: 'hidden' })
  await content.focus()
  await bar.waitFor()
  await page.evaluate(() => window.editor.setNote('other', 'Another note'))
  await bar.waitFor({ state: 'hidden' })

  for (const [name, input, expected] of [
    ['Italic', 'words', '*words*'],
    ['Strikethrough', 'words', '~~words~~'],
    ['Inline code', 'a `b`', '`` a `b` ``'],
    ['Create link', 'link', '[link]()'],
    ['Code block', 'line 1\nline 2\n', '```\nline 1\nline 2\n```\n'],
    ['Cycle heading level', '## Title', '### Title'],
    ['Bulleted list', 'first\nsecond', '- first\n- second'],
    ['Numbered list', 'first\nsecond', '1. first\n2. second'],
    ['Task list', 'first\nsecond', '- [ ] first\n- [ ] second'],
    ['Quote', 'first\nsecond', '> first\n> second'],
  ]) {
    await load(input)
    await page.evaluate(() => window.editor.command('selectAll'))
    await pick(name)
    assert.equal(await body(), expected, name)
    if (name === 'Create link') {
      await page.keyboard.type('https://example.com')
      assert.equal(await body(), '[link](https://example.com)')
    } else {
      await page.evaluate(() => window.editor.undo())
      assert.equal(await body(), input, `Undo ${name}`)
    }
  }
  const scroller = page.locator('.cm-scroller')
  const scrollToCaret = async (cursorScrollMargin) => {
    await page.evaluate(
      (margin) =>
        window.editor.setPreferences({
          wrap: true,
          spellcheck: false,
          highlightActiveLine: false,
          cursorScrollMargin: margin,
        }),
      cursorScrollMargin,
    )
    await load(Array.from({ length: 65 }, (_, i) => `Line ${i}`).join('\n'))
    for (let i = 0; i < 30; i++) await page.keyboard.press('ArrowDown')
    await page.waitForFunction(
      () => document.querySelector('.cm-scroller').scrollTop > 0,
    )
    return scroller.evaluate(
      (el) =>
        el.getBoundingClientRect().bottom -
        el.querySelector('.cm-cursor').getBoundingClientRect().bottom,
    )
  }
  const normalGap = await scrollToCaret(0)
  const paddedGap = await scrollToCaret(72)
  assert.ok(
    paddedGap >= 70 && paddedGap > normalGap + 50,
    `Caret gap: ${normalGap} → ${paddedGap}`,
  )
  // Selecting with the mouse gives the same range both ways, and the highlight
  // is painted above opaque line backgrounds (active line, code).
  await page.evaluate(() => window.editor.setPreferences({ wrap: true, spellcheck: false, highlightActiveLine: true, cursorScrollMargin: 0 }))
  const sample = 'first line\n\n```js\nconst a = 1\n```\nlast line here'
  for (const [index, text] of [[0, 'first line'], [3, 'const a = 1'], [5, 'last line here']]) {
    const box = async () =>
      page.locator('.cm-line').nth(index).evaluate((line) => {
        const range = document.createRange()
        range.selectNodeContents(line)
        return range.getBoundingClientRect().toJSON()
      })
    for (const reverse of [false, true]) {
      await load(sample)
      const { left, right, top, height } = await box()
      const y = top + height / 2
      const [from, to] = reverse ? [right + 1, left] : [left, right + 1]
      await page.mouse.move(from, y)
      await page.mouse.down()
      await page.mouse.move(to, y, { steps: 6 })
      await page.mouse.up()
      assert.equal(await selection(), text, reverse ? 'backwards' : 'forwards')
      // Screenshots tell whether the highlight is really visible.
      const clip = { x: right - 14, y: top, width: 12, height }
      const on = await page.screenshot({ clip })
      await page.addStyleTag({ content: '.cm-selectionLayer { visibility: hidden }' }).then((tag) => tag.evaluate((el) => { el.id = 'hide' }))
      const off = await page.screenshot({ clip })
      await page.evaluate(() => document.querySelector('#hide').remove())
      assert.ok(!on.equals(off), `selection hidden on line ${index}`)
    }
    await load(sample)
    const { left, top, height } = await box()
    await page.mouse.dblclick(left + 20, top + height / 2)
    assert.equal(await selection(), text, 'double click selects the line')
    await page.waitForTimeout(550)
  }
  await load(sample)
  const blank = await page.locator('.cm-line').nth(1).boundingBox()
  await page.mouse.dblclick(blank.x + 30, blank.y + blank.height / 2)
  assert.equal((await selection()) ?? '', '')
  assert.equal(await body(), sample)
  await page.waitForTimeout(550)

  // Dragging a selection inside the note moves it, in a single undo step.
  await load('uno alfa\ndos beta\ncuatro')
  const lineBox = (index) =>
    page.locator('.cm-line').nth(index).evaluate((line) => {
      const range = document.createRange()
      range.selectNodeContents(line)
      return range.getBoundingClientRect().toJSON()
    })
  const source = await lineBox(0)
  const target = await lineBox(2)
  await page.mouse.dblclick(source.left + 20, source.top + 8)
  await page.waitForTimeout(550)
  await page.mouse.move(source.left + 20, source.top + 8)
  await page.mouse.down()
  await page.mouse.move(target.right + 3, target.top + 8, { steps: 10 })
  await page.mouse.up()
  assert.equal(await body(), '\ndos beta\ncuatrouno alfa')
  assert.equal(await selection(), 'uno alfa')
  await page.evaluate(() => window.editor.undo())
  assert.equal(await body(), 'uno alfa\ndos beta\ncuatro')

  // Remote edits preserve cursor location and undo history.
  await load('first paragraph\n\nlast paragraph')
  await page.evaluate(() => {
    const view = window.editor
    view.goToLine(3)
    view.typeText('!')
    const ok = view.applyRemote('test', 'FIRST paragraph\n\n!last paragraph')
    if (!ok) throw new Error('applyRemote failed')
  })
  assert.equal(await body(), 'FIRST paragraph\n\n!last paragraph')
  await page.evaluate(() => window.editor.undo())
  assert.equal(await body(), 'first paragraph\n\n!last paragraph', 'undo returns to pre-remote text')
  await page.evaluate(() => window.editor.undo())
  assert.equal(await body(), 'first paragraph\n\nlast paragraph', 'undo keeps user history')

  const diffs = await page.evaluate(async () => {
    const { diffLines } = await import('/src/editor/lineDiff.ts')
    return [
      diffLines('a\nb\nc', 'a\nB\nc\nd'),
      diffLines('a\nb\nc\nd\ne', 'b\nc\nnew\nd'),
      diffLines('same\ntext', 'same\ntext'),
    ]
  })
  assert.deepEqual(diffs[0], { added: [1, 3], removed: [{ at: 1, lines: ['b'] }] })
  assert.deepEqual(diffs[1], {
    added: [2],
    removed: [{ at: 0, lines: ['a'] }, { at: 4, lines: ['e'] }],
  })
  assert.deepEqual(diffs[2], { added: [], removed: [] })

  await load('keep\nnew line\nend')
  await page.evaluate(() => window.editor.showChanges('keep\nold line\nend\ngone'))
  assert.deepEqual(await page.locator('.cm-agent-added').allInnerTexts(), ['new line'])
  assert.deepEqual(await page.locator('.cm-agent-removed-line').allInnerTexts(), ['old line', 'gone'])
  assert.equal(await body(), 'keep\nnew line\nend', 'marks never enter the document')
  await page.locator('.cm-agent-removed').first().waitFor({ state: 'detached', timeout: 6000 })
  assert.equal(await page.locator('.cm-agent-removed').count(), 0)
  await page.locator('.cm-agent-added').waitFor({ state: 'detached', timeout: 8000 })
  assert.equal(await body(), 'keep\nnew line\nend')

  await load('one')
  await page.evaluate(() => window.editor.showChanges(Array.from({ length: 30 }, (_, i) => `l${i}`).join('\n')))
  assert.deepEqual(await page.locator('.cm-agent-removed-line').allInnerTexts(), ['30 lines removed'])
  await load('other note')
  assert.equal(await page.locator('.cm-agent-removed, .cm-agent-added').count(), 0, 'switching notes clears the marks')

  const long = Array.from({ length: 80 }, (_, i) => `line ${i}`)
  const edited = long.map((line, i) => (i === 40 || i === 70 ? `${line} edited` : line))
  await load(edited.join('\n'))
  await page.evaluate((previous) => window.editor.showChanges(previous), long.join('\n'))
  const jump = page.locator('.cm-agent-jump')
  await jump.waitFor()
  assert.equal(await jump.innerText(), '↓ 2 agent changes')
  await page.waitForTimeout(5000)
  assert.ok((await page.evaluate(() => window.editor.pendingChanges())) !== null, 'unseen changes wait')
  await jump.click()
  await page.locator('.cm-line.cm-agent-added', { hasText: 'line 40 edited' }).waitFor()
  await page.waitForFunction(() => document.querySelector('.cm-agent-jump').textContent === '↓ 1 agent change')
  await jump.click()
  await page.locator('.cm-line.cm-agent-added', { hasText: 'line 70 edited' }).waitFor()
  await jump.waitFor({ state: 'hidden' })
  assert.equal(await page.evaluate(() => window.editor.pendingChanges()), null)
  await page.locator('.cm-agent-added').first().waitFor({ state: 'detached', timeout: 12000 })

  await load(edited.join('\n'))
  await page.evaluate((previous) => window.editor.showChanges(previous, true), long.join('\n'))
  await page.locator('.cm-line.cm-agent-added', { hasText: 'line 40 edited' }).waitFor()
  await page.waitForFunction(() => document.querySelector('.cm-scroller').scrollTop > 0, undefined, { timeout: 2000 })

  // Note link fragments: lines and ranges.
  const parsed = await page.evaluate(async () => {
    const { parseNoteLink } = await import('/src/utils/noteLinks.ts')
    const id = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa'
    return [
      parseNoteLink(`dotnote:${id}#L12`),
      parseNoteLink(`dotnote:${id}#L12-L20`),
      parseNoteLink(`dotnote:${id}#heading-slug`),
    ]
  })
  assert.equal(parsed[0].lines.from, 12)
  assert.equal(parsed[0].lines.to, 12)
  assert.equal(parsed[1].lines.from, 12)
  assert.equal(parsed[1].lines.to, 20)
  assert.equal(parsed[2].anchor, 'heading-slug')
  assert.equal(parsed[2].lines, undefined)

  // Waits past CodeMirror's guard against accepting a menu that just opened.
  const acceptCompletion = async (label) => {
    await page.locator('.cm-tooltip-autocomplete li[aria-selected]', { hasText: label }).waitFor()
    await page.waitForTimeout(100)
    await page.keyboard.press('Enter')
  }

  // Slash commands open only at the start of a line and insert blocks.
  await load('')
  await page.keyboard.type('/task')
  await acceptCompletion('Task list')
  assert.equal(await body(), '- [ ] ')
  await load('hello /task')
  await page.waitForTimeout(150)
  assert.equal(await body(), 'hello /task')
  assert.equal(await page.locator('.cm-tooltip-autocomplete').count(), 0)

  // GitHub alert completion and line decoration.
  await load('')
  await page.keyboard.type('> [!wa')
  await acceptCompletion('WARNING')
  assert.equal(await body(), '> [!WARNING]')
  await page.waitForFunction(() => Boolean(document.querySelector('.cm-line.dn-alert-warning')))

  // Emoji shortcode completion loads lazily.
  await load('')
  await page.keyboard.type(':roc')
  await acceptCompletion(':rocket:')
  assert.equal(await body(), '🚀')

  // [[ completion replaces the range with a dotnote link.
  await load('')
  await page.keyboard.type('See [[other')
  await acceptCompletion('Other note')
  assert.equal(await body(), 'See [Other note](dotnote:id)')

  await load('')
  await page.keyboard.type('[[Brand new')
  await acceptCompletion('Create note')
  await page.waitForFunction(() => window.editor.getBody() === '[Brand new](dotnote:new-id)')

  // Line selection clamps out-of-range lines to the last line.
  await load('one\ntwo\nthree')
  await page.evaluate(() => window.editor.selectLines(2, 99))
  assert.equal(await selection(), 'two\nthree')
  assert.equal(await page.evaluate(() => window.editor.getBody()), 'one\ntwo\nthree')

  // Table formatting handles CJK, emoji and empty cells.
  const tableText = await page.evaluate(async () => {
    const mod = await import('/src/editor/table.ts')
    const formatted = mod.formatTable([
      '|名称|emoji||',
      '|---|---|---|',
      '|猫|🚀|x|',
      '| |ok|',
    ])
    return { formatted, widths: formatted.map((line) => mod.visualWidth(line)) }
  })
  assert.ok(tableText.formatted.every((line) => line.startsWith('|') && line.endsWith('|')))
  assert.equal(tableText.widths[0], tableText.widths[1])
  assert.ok(tableText.formatted[0].includes('名称') && tableText.formatted[2].includes('🚀'))

  // Table toolbar appears in a table; format/insert commands work.
  await load('| a | b |\n| --- | --- |\n| 1 | 2 |')
  await page.evaluate(() => window.editor.goToLine(3))
  await page.locator('.dn-table-toolbar').waitFor()
  await page.getByRole('button', { name: 'Add row' }).click()
  assert.equal((await body()).split('\n').length, 4)
  await page.getByRole('button', { name: 'Format table' }).click()
  assert.ok((await body()).split('\n').every((line) => line.startsWith('|') && line.endsWith('|')))

  // Image toolbar applies size presets.
  await load('![photo](dotnote-asset:a.png)')
  await page.evaluate(() => window.editor.goToLine(1))
  await page.locator('.dn-image-toolbar').waitFor()
  await page.getByRole('button', { name: 'Half', exact: true }).click()
  assert.equal(await body(), '![photo w:50%](dotnote-asset:a.png)')
  await page.getByRole('button', { name: 'Auto', exact: true }).click()
  assert.equal(await body(), '![photo](dotnote-asset:a.png)')

  // Wrapping modes: unwrap at cursor marks table lines, prose marks code blocks.
  await load('| a | b |\n| --- | --- |\n| 1 | 2 |\n\nLong paragraph here')
  await page.evaluate(() => {
    window.editor.setPreferences({
      wrap: true,
      wrapMode: 'unwrap-at-cursor',
      spellcheck: false,
      highlightActiveLine: false,
      cursorScrollMargin: 0,
    })
    window.editor.goToLine(2)
  })
  await page.waitForFunction(() => document.querySelectorAll('.cm-line.dn-nowrap').length >= 3)
  await page.evaluate(() => window.editor.goToLine(5))
  await page.waitForFunction(() => document.querySelectorAll('.cm-line.dn-nowrap').length === 0)
  await load('```\ncode line\n```\n\nparagraph')
  await page.evaluate(() => {
    window.editor.setPreferences({
      wrap: true,
      wrapMode: 'prose',
      spellcheck: false,
      highlightActiveLine: false,
      cursorScrollMargin: 0,
    })
  })
  await page.waitForFunction(() => document.querySelectorAll('.cm-line.dn-nowrap').length >= 3)

  // Vim mode is lazy loaded and supports dd in normal mode.
  await load('first line\nsecond line')
  await page.evaluate(() => window.editor.setVim(true))
  await page.waitForFunction(() => Boolean(document.querySelector('.vim-mode-indicator:not([hidden])')))
  await page.waitForTimeout(100)
  await page.keyboard.press('d')
  await page.keyboard.press('d')
  await page.waitForFunction(() => window.editor.getBody() === 'second line')
  await page.evaluate(() => window.editor.setVim(false))

  // Shortcut key sequence parsing.
  const shortcut = await page.evaluate(async () => {
    const { splitKeys } = await import('/src/utils/shortcutKeys.ts')
    return {
      sequence: splitKeys('Ctrl+K Ctrl+T'),
      plainTail: splitKeys('Ctrl+K P'),
      legacySpaces: splitKeys('Ctrl + G'),
    }
  })
  assert.deepEqual(shortcut.sequence, ['Ctrl+K', 'Ctrl+T'])
  assert.deepEqual(shortcut.plainTail, ['Ctrl+K', 'P'])
  assert.deepEqual(shortcut.legacySpaces, ['Ctrl+G'])
  const context = await page.evaluate(async () => {
    const { Text } = await import('/node_modules/@codemirror/state/dist/index.js')
    const { suggestionContext, suggestionContextLimit } = await import('/src/editor/suggestionContext.ts')
    const doc = Text.of(['# Plan', '', 'Previous paragraph', 'Current suffix', 'Next paragraph'])
    const pos = doc.line(4).from + 'Current'.length
    const result = suggestionContext(doc, pos, 'Implementation spec')
    const hugeDoc = Text.of(['Previous', '🚀'.repeat(3000), 'Current'])
    const huge = suggestionContext(hugeDoc, hugeDoc.length, 'Title')
    const long = Text.of([
      ...Array.from({ length: 200 }, (_, i) => `far ${i} ${'ñ'.repeat(30)}`),
      'NEAREST BEFORE', 'Current', 'NEAREST AFTER',
      ...Array.from({ length: 200 }, () => '🚀'.repeat(30)),
    ])
    const near = suggestionContext(long, long.line(202).to, 'é'.repeat(600))
    const encode = (value) => new TextEncoder().encode(value).length
    return {
      nearest: near.before.includes('NEAREST BEFORE') && near.after.includes('NEAREST AFTER'),
      longBytes: encode(near.title + near.heading + near.before + near.after),
      titleBytes: encode(near.title),
      title: result.title,
      heading: result.heading,
      previous: result.before.includes('Previous paragraph'),
      current: result.before.endsWith('Current'),
      suffix: result.after.startsWith(' suffix') && result.after.includes('Next paragraph'),
      bytes: new TextEncoder().encode(huge.title + huge.heading + huge.before + huge.after).length,
      limit: suggestionContextLimit,
    }
  })
  assert.equal(context.title, 'Implementation spec')
  assert.equal(context.heading, '# Plan')
  assert.ok(context.previous && context.current && context.suffix)
  assert.ok(context.bytes <= context.limit)
  assert.ok(context.nearest, 'the text next to the cursor line is kept')
  assert.ok(context.longBytes <= context.limit && context.longBytes > 3000)
  assert.ok(context.titleBytes <= 512)

  // Suggestions use the active buffer, cancel obsolete IDs, and ignore stale replies.
  await page.evaluate(async () => {
    const { createMarkdownEditor } = await import('/src/editor/markdownEditor.ts')
    window.editor.destroy()
    document.querySelector('.editor-host').replaceChildren()
    window.suggestionCalls = []
    window.suggestionResolvers = []
    window.suggestionCancels = []
    window.editor = createMarkdownEditor(document.querySelector('.editor-host'), {
      change() {},
      suggestions: {
        delay: 10,
        title: () => 'Active title',
        suggest(context) {
          window.suggestionCalls.push(context)
          return new Promise((resolve) => window.suggestionResolvers.push(resolve))
        },
        cancel(id) { window.suggestionCancels.push(id) },
      },
    })
    window.editor.setSuggestions(true)
    window.editor.setNote('old', '# Plan\n\nPrevious paragraph\nCurrent')
    window.editor.focus()
    window.editor.goToLine(4)
  })
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText(' more')
  await page.waitForFunction(() => window.suggestionCalls.length === 1)
  // The unsaved buffer and the title travel with the request.
  const sent = await page.evaluate(() => window.suggestionCalls[0])
  assert.equal(sent.title, 'Active title')
  assert.equal(sent.heading, '# Plan')
  assert.equal(sent.before, '# Plan\n\nPrevious paragraph\nCurrent more')
  await page.evaluate(() => {
    window.editor.setNote('new', 'Latest paragraph')
    window.editor.focus()
    window.editor.goToLine(1)
  })
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText(' now')
  await page.waitForFunction(() => window.suggestionCalls.length === 2)
  const suggestionIds = await page.evaluate(() => {
    const [oldCall, newCall] = window.suggestionCalls
    window.suggestionResolvers[0](' stale')
    window.suggestionResolvers[1](' next')
    return [oldCall.id, newCall.id]
  })
  await page.waitForFunction(() => document.querySelector('.ai-ghost')?.textContent.includes('next'))
  assert.ok(await page.evaluate(([oldId]) => window.suggestionCancels.includes(oldId), suggestionIds))
  assert.ok(!(await page.locator('.ai-ghost').textContent()).includes('stale'))
  await page.keyboard.press('Tab')
  assert.equal(await body(), 'Latest paragraph now next')
  await page.evaluate(() => window.editor.undo())
  assert.equal(await body(), 'Latest paragraph now')
  await page.keyboard.press('Control+End')
  await page.keyboard.insertText(' again')
  await page.waitForFunction(() => window.suggestionCalls.length === 3)
  await page.keyboard.press('Escape')
  assert.ok(await page.evaluate(() => window.suggestionCancels.includes(window.suggestionCalls[2].id)))
  await page.evaluate(() => window.suggestionResolvers[2](' late'))
  await page.waitForTimeout(30)
  assert.equal(await page.locator('.ai-ghost').count(), 0)
  assert.equal(await body(), 'Latest paragraph now again')
  await page.evaluate(() => {
    window.suggestionCalls.length = 0
    window.editor.setNote('enter', 'First line')
    window.editor.focus()
  })
  await page.keyboard.press('Control+End')
  await page.keyboard.press('Enter')
  await page.waitForFunction(() => window.suggestionCalls.length === 1)
  const afterEnter = await page.evaluate(() => window.suggestionCalls[0])
  assert.equal(afterEnter.before, 'First line\n')
  assert.equal(afterEnter.after, '')
  const reset = (body) =>
    page.evaluate((body) => {
      window.editor.setNote(body, body)
      window.editor.focus()
      window.editor.goToLine(1)
      window.suggestionCalls.length = 0
      window.suggestionResolvers.length = 0
    }, body)
  await reset('Erasing this word')
  await page.keyboard.press('Control+End')
  await page.keyboard.press('Backspace')
  await page.waitForFunction(() => window.suggestionCalls.length === 1)
  assert.equal(await page.evaluate(() => window.suggestionCalls[0].before), 'Erasing this wor')
  await page.evaluate(() => window.suggestionResolvers[0]('d again'))
  await page.waitForFunction(() => document.querySelector('.ai-ghost')?.textContent.includes('d again'))
  await reset('Erasing several')
  await page.keyboard.press('Control+End')
  for (let i = 0; i < 4; i++) await page.keyboard.press('Backspace')
  await page.waitForTimeout(100)
  const lastErased = await page.evaluate(() => {
    const call = window.suggestionCalls.at(-1)
    return [call.before, window.suggestionCalls.slice(0, -1).every((old) => window.suggestionCancels.includes(old.id))]
  })
  assert.deepEqual(lastErased, ['Erasing sev', true])
  await page.evaluate(() => window.editor.setSuggestions(false))
  await reset('Disabled suggestions')
  await page.keyboard.press('Control+End')
  await page.keyboard.press('Backspace')
  await page.waitForTimeout(100)
  assert.equal(await page.evaluate(() => window.suggestionCalls.length), 0)
  console.log('Selection toolbar and caret browser checks passed')
} finally {
  await browser?.close()
  await server.close()
}
