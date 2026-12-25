import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath = process.env.CHROME ?? readdirSync(cache).filter(n => /^chromium-\d+$/.test(n)).sort().reverse().map(n => join(cache,n,'chrome-linux64/chrome')).find(existsSync)
const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage()
  await page.goto(server.resolvedUrls.local[0] + '__latency-check')
  await page.evaluate(async () => {
    window.delay = 0; window.clip = ''
    window.runtime = {
      ClipboardGetText: () => { const text = window.clip; return new Promise(resolve => setTimeout(() => resolve(text), window.delay)) },
      ClipboardSetText: async value => { window.clip = value; return true },
    }
    document.body.innerHTML = '<div id="host"></div>'
    const { createMarkdownEditor } = await import('/src/editor/markdownEditor.ts')
    window.ed = createMarkdownEditor(document.getElementById('host'), { change() {} })
    window.ed.setNote('initial', 'a\nb')
    await window.ed.setVim(true)
    window.ed.focus()
  })
  const expected = new Map()
  let serial = 0
  for (const latency of [0, 5, 30, 200]) {
    for (const keys of ['yypp', 'yypj', 'yypdd', 'yypiX', 'ddp']) {
      await page.evaluate(({ latency, serial }) => {
        window.delay = latency; window.clip = 'old external'
        window.ed.setNote(String(serial), 'a\nb'); window.ed.focus()
        window.dispatchEvent(new Event('focus'))
      }, { latency, serial: ++serial })
      await page.keyboard.type(keys, { delay: 20 })
      await page.waitForTimeout(350)
      const state = await page.evaluate(async () => {
        const { EditorView } = await import('/node_modules/.vite/deps/@codemirror_view.js')
        const view = EditorView.findFromDOM(document.querySelector('.cm-editor'))
        return { body: window.ed.getBody(), cursor: view.state.selection.main.head }
      })
      if (!expected.has(keys)) expected.set(keys, state)
      assert.deepEqual(state, expected.get(keys), `${keys} at ${latency}ms`)
    }
  }
  assert.equal(expected.get('yypp').body, 'a\na\na\nb')
  assert.equal(expected.get('yypj').body, 'a\na\nb')
  assert.equal(expected.get('yypj').cursor, 4)
  assert.equal(expected.get('yypdd').body, 'a\nb')
  assert.equal(expected.get('yypiX').body, 'a\nXa\nb')
  assert.equal(expected.get('ddp').body, 'b\na')
  await page.evaluate(() => {
    window.delay = 200; window.clip = 'stale'
    window.ed.setNote('late-yank', 'a\nb'); window.ed.focus()
    window.dispatchEvent(new Event('focus'))
  })
  await page.keyboard.type('yy', { delay: 20 })
  await page.waitForTimeout(300)
  await page.keyboard.type('p')
  assert.equal(await page.evaluate(() => window.ed.getBody()), 'a\na\nb', 'late read must not overwrite yank')
  // A paste pressed while a slow focus refresh is in flight must precede all
  // subsequent normal or insert commands, with identical cursor position.
  const externalExpected = new Map()
  for (const latency of [0, 30, 200]) {
    for (const keys of ['pp', 'pj', 'pdd', 'piX']) {
      await page.evaluate(({ latency, serial }) => {
        window.delay = latency; window.clip = 'EXT\n'
        window.ed.setNote('queued-' + serial, 'a\nb'); window.ed.focus()
        window.dispatchEvent(new Event('focus'))
      }, { latency, serial: ++serial })
      if (!latency) await page.waitForTimeout(30)
      await page.keyboard.type(keys, { delay: 20 })
      await page.waitForTimeout(350)
      const state = await page.evaluate(async () => {
        const { EditorView } = await import('/node_modules/.vite/deps/@codemirror_view.js')
        const view = EditorView.findFromDOM(document.querySelector('.cm-editor'))
        return { body: window.ed.getBody(), cursor: view.state.selection.main.head }
      })
      if (!externalExpected.has(keys)) externalExpected.set(keys, state)
      assert.deepEqual(state, externalExpected.get(keys), `pending refresh ${keys} at ${latency}ms`)
    }
  }
  await page.evaluate(() => {
    window.delay = 200; window.clip = 'EXT'
    window.ed.setNote('external', 'a\nb'); window.ed.focus()
    window.dispatchEvent(new Event('focus'))
  })
  await page.keyboard.type('piX', { delay: 20 })
  await page.waitForTimeout(400)
  assert.equal(await page.evaluate(() => window.ed.getBody()), 'aEXXT\nb')
  for (const kind of ['copy', 'cut']) {
    await page.evaluate((kind) => {
      window.delay = 30; window.ed.setNote(kind, 'a\nb'); window.ed.focus()
      window.clip = kind + '\n'
      document.dispatchEvent(new Event(kind, { bubbles: true }))
    }, kind)
    await page.waitForTimeout(100)
    await page.keyboard.type('p')
    assert.equal(await page.evaluate(() => window.ed.getBody()), `a\n${kind}\nb`)
  }
  // A clipboard that never answers holds the keys for a moment, not forever.
  await page.evaluate(() => {
    window.runtime = { ...window.runtime, ClipboardGetText: () => new Promise(() => {}) }
    window.ed.setNote('hang', 'a\nb'); window.ed.focus()
    window.dispatchEvent(new Event('focus'))
  })
  await page.keyboard.type('piHELLO', { delay: 20 })
  await page.waitForTimeout(1300)
  assert.match(await page.evaluate(() => window.ed.getBody()), /HELLO/)
  console.log('PASS vim latency, queued keys and copy/cut refresh')
} finally {
  await browser?.close()
  await server.close()
}
