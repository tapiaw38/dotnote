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
  const url = `${server.resolvedUrls.local[0]}__export-check`
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: '<!doctype html><div id="root"></div>',
    }),
  )
  await page.goto(url)
  const result = await page.evaluate(async () => {
    const { renderExportPages } = await import('/src/preview/exportRenderer.ts')
    const note = (body) => ({
      id: 'n',
      title: 'Note',
      body,
      tags: [],
      status: 'Active',
      updatedAt: 1,
    })
    const render = async (html) => html
    const sized = await renderExportPages(
      [
        note(
          '<pre data-width="240"><code class="language-mermaid">graph LR\nA-->B</code></pre>',
        ),
      ],
      render,
    )
    const half = await renderExportPages(
      [
        note(
          '<pre data-width="50%"><code class="language-mermaid">graph LR\nA-->B</code></pre>',
        ),
      ],
      render,
    )
    const plain = await renderExportPages(
      [
        note(
          '<pre><code class="language-mermaid">graph LR\nA-->B</code></pre>',
        ),
      ],
      render,
    )
    const broken = await renderExportPages(
      [
        note(
          '<pre data-width="120"><code class="language-mermaid">not a diagram</code></pre>',
        ),
      ],
      render,
    )
    const box = document.createElement('div')
    const read = (html) => {
      box.innerHTML = html
      const diagram = box.querySelector('.mermaid-diagram, pre')
      return {
        width: diagram?.style.width ?? '',
        maxWidth: diagram?.style.maxWidth ?? '',
        token: diagram?.getAttribute('data-width') ?? '',
        marked: html.includes('data-md-'),
        drawing: diagram?.querySelector('svg')?.style.maxWidth ?? '',
      }
    }
    return {
      sized: read(sized[0].html),
      half: read(half[0].html),
      plain: read(plain[0].html),
      broken: read(broken[0].html),
    }
  })
  assert.deepEqual(result.sized, {
    width: '240px',
    maxWidth: '100%',
    token: '240',
    marked: false,
    drawing: '100%',
  })
  assert.deepEqual(result.half, {
    width: '50%',
    maxWidth: '100%',
    token: '50%',
    marked: false,
    drawing: '100%',
  })
  assert.equal(result.plain.width, '')
  assert.equal(result.plain.token, '')
  assert.equal(result.broken.width, '120px')
  assert.equal(result.broken.token, '120')
  console.log('PASS export mermaid width')
} finally {
  await browser?.close()
  await server.close()
}
