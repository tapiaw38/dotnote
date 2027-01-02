import assert from 'node:assert/strict'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const chrome =
  process.env.CHROME ??
  (existsSync(cache) &&
    readdirSync(cache)
      .filter((name) => /^chromium-\d+$/.test(name))
      .sort()
      .reverse()
      .map((name) => join(cache, name, 'chrome-linux64/chrome'))
      .find(existsSync))
const shots = process.env.PREVIEW_RESIZE_SHOTS
if (shots) mkdirSync(shots, { recursive: true })

async function swipe(page, locator, dx, dy) {
  const box = await locator.boundingBox()
  assert.ok(box)
  const x = box.x + box.width / 2
  const y = box.y + box.height / 2
  const cdp = await page.context().newCDPSession(page)
  const point = (f) => [{ x: x + dx * f, y: y + dy * f, id: 1 }]
  await cdp.send('Input.dispatchTouchEvent', {
    type: 'touchStart',
    touchPoints: point(0),
  })
  for (const f of [0.1, 0.3, 0.6, 1])
    await cdp.send('Input.dispatchTouchEvent', {
      type: 'touchMove',
      touchPoints: point(f),
    })
  await cdp.send('Input.dispatchTouchEvent', {
    type: 'touchEnd',
    touchPoints: [],
  })
  await cdp.detach()
}

async function tap(page, locator, hold = 0) {
  await locator.scrollIntoViewIfNeeded()
  const box = await locator.boundingBox()
  assert.ok(box)
  const client = await page.context().newCDPSession(page)
  await client.send('Input.dispatchTouchEvent', {
    type: 'touchStart',
    touchPoints: [
      { x: box.x + box.width / 2, y: box.y + box.height / 2, id: 1 },
    ],
  })
  if (hold) await page.waitForTimeout(hold)
  await client.send('Input.dispatchTouchEvent', {
    type: 'touchEnd',
    touchPoints: [],
  })
  await client.detach()
}

async function run(mobile) {
  const server = await createServer({
    mode: mobile ? 'mobile' : 'development',
    server: {
      host: '127.0.0.1',
      port: Number(process.env.PORT ?? 5311),
      strictPort: true,
    },
    logLevel: 'error',
  })
  let browser
  try {
    await server.listen()
    browser = await chromium.launch({
      executablePath: chrome,
      args: ['--no-sandbox'],
    })
    const page = await browser.newPage({
      viewport: mobile
        ? { width: 390, height: 844 }
        : { width: 1200, height: 900 },
      hasTouch: mobile,
      isMobile: mobile,
    })
    await page.addInitScript(() => {
      const image = '![cat w:240 h:50](dotnote-asset:a)'
      const note = {
        id: 'n1',
        notebookId: 'b1',
        title: 'Resize',
        body: `😀 ${image}\n\n${image}\n\n[![link](dotnote-asset:a)](https://example.com)\n\n![remote w:50%](https://example.com/image.png)\n\n\`\`\`mermaid w:240\ngraph TD\n A-->B\n\`\`\`\n\n${'Paragraph\n\n'.repeat(30)}`,
        tags: [],
        status: 'Active',
        updatedAt: 1,
        createdAt: 1,
      }
      window.__saved = []
      window.__renderCount = 0
      window.__opened = []
      const render = (body) => {
        let out = ''
        const escape = (text) =>
          text
            .replaceAll('&', '&amp;')
            .replaceAll('"', '&quot;')
            .replaceAll('<', '&lt;')
        const re = /!\[[^\]]*\]\([^\n]*?\)|(?:`{3,}|~{3,})\s*mermaid[^\n\r]*/g
        let match
        while ((match = re.exec(body))) {
          const raw = match[0],
            start = match.index,
            end = start + raw.length
          if (raw.startsWith('![')) {
            const alt = raw.slice(2, raw.indexOf(']'))
            const width = /\bw:(\d+%?)/.exec(alt)?.[1] ?? ''
            if (raw.includes('https://example.com/image.png'))
              out += `<p><span class="md-remote-image" data-md-start="${start}" data-md-end="${end}" data-src="https://example.com/image.png" data-width="${width}">${escape(alt)}</span></p>`
            else {
              const image = `<img data-md-start="${start}" data-md-end="${end}" ${width ? `width="${width}"` : ''} src="/media/test.png" alt="${escape(alt)}">`
              out += `<p>${body.slice(Math.max(0, start - 1), start) === '[' ? `<a href="https://example.com">${image}</a>` : image}</p>`
            }
          } else {
            const width = /\bw:(\d+%?)/.exec(raw)?.[1] ?? ''
            out += `<pre data-md-start="${start}" data-md-end="${end}" ${width ? `data-width="${width}"` : ''}><code class="language-mermaid">graph TD\n A--&gt;B</code></pre>`
          }
        }
        return out + '<p style="height:1200px">Tail</p>'
      }
      window.go = new Proxy(
        {},
        {
          get: () =>
            new Proxy(
              {},
              {
                get: () =>
                  new Proxy(
                    {},
                    {
                      get:
                        (_, method) =>
                        async (...args) => {
                          if (method === 'RenderNote') {
                            window.__renderCount++
                            return { data: render(args[0].source) }
                          }
                          if (method === 'LoadLibrary')
                            return {
                              data: {
                                notes: [note],
                                notebooks: [{ id: 'b1', name: 'Book' }],
                                templates: [],
                              },
                            }
                          if (method === 'SearchNotes') return { data: [note] }
                          if (method === 'GetUIState')
                            return { data: { view: 'preview', noteId: 'n1' } }
                          if (method === 'GetOnboarding')
                            return { data: { hidden: true, completed: [] } }
                          if (method === 'GetWorkspaceSettings')
                            return { data: { shortcuts: {} } }
                          if (method === 'GetSyncStatus')
                            return { data: { phase: 'off' } }
                          if (method === 'SaveNoteEdit') {
                            window.__saved.push(args[0])
                            Object.assign(note, args[0].edit)
                            return { data: { note: { ...note }, copy: null } }
                          }
                          if (
                            [
                              'ListTemplates',
                              'ListNotebookTemplates',
                              'Status',
                            ].includes(method)
                          )
                            return { data: [] }
                          return { data: null }
                        },
                    },
                  ),
              },
            ),
        },
      )
      window.runtime = new Proxy(
        {},
        {
          get: (_, method) =>
            method === 'BrowserOpenURL'
              ? (url) => window.__opened.push(url)
              : () => () => {},
        },
      )
    })
    await page.route('https://example.com/image.png', (route) =>
      route.fulfill({
        contentType: 'image/svg+xml',
        body: '<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100"><rect width="200" height="100" fill="green"/></svg>',
      }),
    )
    await page.route('**/media/test.png', (route) =>
      route.fulfill({
        contentType: 'image/svg+xml',
        body: '<svg xmlns="http://www.w3.org/2000/svg" width="400" height="200"><rect width="400" height="200" fill="steelblue"/></svg>',
      }),
    )
    await page.goto(server.resolvedUrls.local[0])
    if (mobile) {
      await page
        .locator('.m-note-list')
        .waitFor()
        .catch(() => {})
      await page.getByText('Resize', { exact: true }).first().tap()
      const preview = page.getByRole('button', { name: 'Preview note' })
      if (await preview.count()) await preview.tap()
    }
    const image = page.locator('#preview img[data-md-start]').nth(1)
    await image.waitFor({ timeout: 15000 })
    await page.locator('#preview .mermaid-diagram').waitFor({ timeout: 20000 })
    const attrs = await page
      .locator('#preview .mermaid-diagram')
      .evaluate((el) => [
        el.dataset.mdStart,
        el.dataset.mdEnd,
        el.dataset.width,
        el.style.width,
      ])
    assert.ok(Number(attrs[1]) > Number(attrs[0]))
    assert.deepEqual(attrs.slice(2), ['240', '240px'])
    const remote = page.locator('#preview .dn-remote-image')
    assert.deepEqual(
      await remote.evaluate((el) => [
        el.dataset.mdStart,
        el.dataset.mdEnd,
        el.dataset.width,
      ]),
      await page.evaluate(async () => {
        const body = (
          await import('/src/composables/useNoteList.ts')
        ).useNoteList().selectedNote.value.body
        const start = body.indexOf('![remote')
        return [String(start), String(body.indexOf(')', start) + 1), '50%']
      }),
    )
    const initial = await page.evaluate(
      async () =>
        (await import('/src/composables/useNoteList.ts')).useNoteList()
          .selectedNote.value.body,
    )
    if (mobile) await tap(page, image)
    else await image.click()
    await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    if (shots)
      await page.screenshot({
        path: join(shots, mobile ? 'imagen-mobile.png' : 'imagen-desktop.png'),
      })
    await page.getByRole('button', { name: 'Half', exact: true }).click()
    await page.waitForFunction(
      async (before) =>
        (await import('/src/composables/useNoteList.ts')).useNoteList()
          .selectedNote.value.body !== before,
      initial,
    )
    const changed = await page.evaluate(
      async () =>
        (await import('/src/composables/useNoteList.ts')).useNoteList()
          .selectedNote.value.body,
    )
    assert.ok(
      changed.includes(
        '![cat w:240 h:50](dotnote-asset:a)\n\n![cat w:50%](dotnote-asset:a)',
      ),
    )
    await page.evaluate(async () =>
      (await import('/src/composables/useNoteSave.ts'))
        .useNoteSave()
        .flushSave(),
    )
    assert.ok(
      await page.evaluate(() =>
        window.__saved.some((request) =>
          request.edit.body.includes('![cat w:50%]'),
        ),
      ),
      'resize must use the save pipeline',
    )
    if (!mobile) {
      await page.locator('.cm-content').focus()
      await page.keyboard.press('Control+z')
      await page.waitForFunction(
        async (before) =>
          (await import('/src/composables/useNoteList.ts')).useNoteList()
            .selectedNote.value.body === before,
        initial,
      )
    }
    await page.waitForTimeout(350)
    const linked = page.locator('#preview a img')
    if (mobile) await tap(page, linked)
    else await linked.click()
    assert.equal(
      await page.getByRole('toolbar', { name: 'Image size' }).count(),
      0,
    )
    assert.equal(await page.evaluate(() => window.__opened.length), 1)
    if (!mobile) {
      await linked.click({ button: 'right' })
      await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
      await page.keyboard.press('Escape')
      await image.dblclick()
      await page.locator('.zoom-viewer').waitFor()
      await page.keyboard.press('Escape')
      await page.locator('.zoom-viewer').waitFor({ state: 'detached' })
      await image.click()
      const handle = page.locator('.dn-image-resize')
      const box = await handle.boundingBox()
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
      await page.mouse.down()
      await page.mouse.move(
        box.x + box.width / 2 + 40,
        box.y + box.height / 2,
        { steps: 4 },
      )
      await page.mouse.up()
      await page.waitForFunction(async () =>
        /!\[cat w:280\]/.test(
          (await import('/src/composables/useNoteList.ts')).useNoteList()
            .selectedNote.value.body,
        ),
      )
      await page.locator('.cm-content').focus()
      await page.keyboard.press('Control+z')
      await page.waitForFunction(
        async (body) =>
          (await import('/src/composables/useNoteList.ts')).useNoteList()
            .selectedNote.value.body === body,
        initial,
      )
      await page.waitForTimeout(350)
    } else {
      await page.waitForTimeout(500)
      await tap(page, linked, 650)
      await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
      await page.keyboard.press('Escape')
    }
    const diagram = page.locator('#preview .mermaid-diagram')
    await diagram.waitFor()
    if (!mobile) {
      await diagram.scrollIntoViewIfNeeded()
      const box = await diagram.boundingBox()
      await page.mouse.move(box.x + 40, box.y + 40)
      await page.mouse.down()
      await page.mouse.move(box.x + 75, box.y + 55, { steps: 4 })
      await page.mouse.up()
      assert.equal(
        await page.getByRole('toolbar', { name: 'Image size' }).count(),
        0,
      )
      assert.match(
        await diagram.locator('iframe').evaluate((el) => el.style.transform),
        /translate\((?!0px, 0px)/,
      )
      await diagram.hover()
      await page.keyboard.down('Control')
      await page.mouse.wheel(0, -100)
      await page.keyboard.up('Control')
      assert.match(
        await diagram.locator('iframe').evaluate((el) => el.style.transform),
        /scale\(1\.1\)/,
      )
    }
    if (mobile) {
      await diagram.scrollIntoViewIfNeeded()
      await swipe(page, diagram, 70, 0)
      assert.match(
        await diagram.locator('iframe').evaluate((el) => el.style.transform),
        /translate\((?!0px, 0px)/,
      )
      assert.equal(
        await page.getByRole('toolbar', { name: 'Image size' }).count(),
        0,
      )
      await page.waitForTimeout(500)
      await tap(page, diagram)
    } else await diagram.click()
    await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    if (mobile) {
      const bounds = await page
        .getByRole('toolbar', { name: 'Image size' })
        .boundingBox()
      const footer = await page.locator('.m-reading').boundingBox()
      const target = await diagram.boundingBox()
      assert.ok(
        bounds.y + bounds.height <= footer.y + 1,
        'toolbar must clear the navigation bar',
      )
      assert.ok(
        bounds.y + bounds.height <= target.y + 1 ||
          bounds.y >= target.y + target.height - 1,
        'toolbar must not cover the diagram',
      )
    }
    if (shots)
      await page.screenshot({
        path: join(
          shots,
          mobile ? 'diagrama-mobile.png' : 'diagrama-desktop.png',
        ),
      })
    if (!mobile) {
      const transform = await diagram
        .locator('iframe')
        .evaluate((el) => el.style.transform)
      const corner = await page.locator('.dn-image-resize').boundingBox()
      await page.mouse.move(
        corner.x + corner.width / 2,
        corner.y + corner.height / 2,
      )
      await page.mouse.down()
      await page.mouse.move(
        corner.x + corner.width / 2 + 40,
        corner.y + corner.height / 2,
        { steps: 4 },
      )
      await page.mouse.up()
      await page.waitForFunction(async () =>
        (await import('/src/composables/useNoteList.ts'))
          .useNoteList()
          .selectedNote.value.body.includes('```mermaid w:280'),
      )
      assert.equal(
        await diagram.locator('iframe').evaluate((el) => el.style.transform),
        transform,
      )
      await page.locator('.cm-content').focus()
      await page.keyboard.press('Control+z')
      await page.waitForFunction(
        async (body) =>
          (await import('/src/composables/useNoteList.ts')).useNoteList()
            .selectedNote.value.body === body,
        initial,
      )
      await page.waitForTimeout(350)
      await diagram.click()
      await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    }
    const shown = await page
      .getByRole('toolbar', { name: 'Image size' })
      .evaluate((bar) => {
        const inner = bar.getBoundingClientRect()
        const outer = document.querySelector('#preview').getBoundingClientRect()
        return inner.top >= outer.top - 1 && inner.bottom <= outer.bottom + 1
      })
    assert.ok(shown, 'toolbar must stay in view')
    await page.getByRole('button', { name: 'Full', exact: true }).click()
    await page.waitForFunction(async () =>
      (await import('/src/composables/useNoteList.ts'))
        .useNoteList()
        .selectedNote.value.body.includes('```mermaid w:100%'),
    )
    await page.waitForTimeout(400)
    const drawing = await diagram.evaluate((box) => ({
      box: box.clientWidth,
      frame: box.querySelector('iframe').offsetWidth,
    }))
    assert.ok(
      drawing.frame >= drawing.box - 2,
      `the drawing must fill its box: ${JSON.stringify(drawing)}`,
    )
    if (shots)
      await page.screenshot({
        path: join(shots, `diagrama-full-${mobile ? 'mobile' : 'desktop'}.png`),
      })
    if (mobile) {
      await diagram.waitFor()
      const scroller = page.locator('#preview')
      const before = await scroller.evaluate((el) => el.scrollTop)
      await swipe(page, diagram, 0, -140)
      await page.waitForTimeout(200)
      assert.ok(
        (await scroller.evaluate((el) => el.scrollTop)) > before,
        'scroll over diagram',
      )
    }
    await remote.getByRole('button', { name: 'Load image' }).click()
    await remote.locator('img').waitFor()
    if (mobile) await tap(page, remote.locator('img'))
    else await remote.locator('img').click()
    await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    await page.getByRole('button', { name: 'Auto', exact: true }).click()
    await page.waitForFunction(async () =>
      (await import('/src/composables/useNoteList.ts'))
        .useNoteList()
        .selectedNote.value.body.includes(
          '![remote](https://example.com/image.png)',
        ),
    )
    await page.waitForTimeout(400)
    await page
      .locator('#preview img[data-md-start]')
      .first()
      .scrollIntoViewIfNeeded()
    await page.locator('#preview img[data-md-start]').first().click()
    await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    const renders = await page.evaluate(() => window.__renderCount)
    const stale = await page.evaluate(async () => {
      const list = (
        await import('/src/composables/useNoteList.ts')
      ).useNoteList()
      const { editBody } = (
        await import('/src/composables/useNoteSave.ts')
      ).useNoteSave()
      const note = list.selectedNote.value
      const next = note.body.replace('![cat w:240 h:50]', '![changed]')
      editBody(note.id, next)
      document.querySelector('.dn-image-toolbar button').click()
      return next
    })
    assert.equal(
      await page.evaluate(
        async () =>
          (await import('/src/composables/useNoteList.ts')).useNoteList()
            .selectedNote.value.body,
      ),
      stale,
    )
    await page.waitForTimeout(350)
    assert.ok(
      (await page.evaluate(() => window.__renderCount)) > renders,
      'stale preview must rerender',
    )
    assert.equal(
      await page.getByRole('toolbar', { name: 'Image size' }).count(),
      0,
    )
    await page.evaluate(async () =>
      (await import('/src/composables/useNoteSave.ts'))
        .useNoteSave()
        .flushSave(),
    )
    await page.evaluate(async () => {
      ;(
        await import('/src/composables/useNoteList.ts')
      ).useNoteList().selectedNote.value.deletedAt = 1
    })
    await page.locator('#preview img[data-md-start]').first().click()
    assert.equal(
      await page.getByRole('toolbar', { name: 'Image size' }).count(),
      0,
      'trash must be read-only',
    )
    if (!mobile) {
      await page.evaluate(async () => {
        delete (await import('/src/composables/useNoteList.ts')).useNoteList()
          .selectedNote.value.deletedAt
        const source = await (
          await fetch('/src/composables/usePreviewResize.ts')
        ).text()
        const url = source.match(/from "([^"]*@codemirror_view[^"]*)"/)[1]
        const { EditorView } = await import(url)
        const bundled = await (await fetch(url)).text()
        const paths = [
          ...bundled.matchAll(
            /(?:from|import)\s*["']([^"']*chunk-[^"']+)["']/g,
          ),
        ].map((m) => new URL(m[1], new URL(url, location.href)).href)
        const modules = await Promise.all(paths.map((path) => import(path)))
        const stateModule = modules.find(
          (module) => module.EditorState && module.StateEffect,
        )
        if (!stateModule) throw new Error('CodeMirror state module not found')
        const { EditorState, StateEffect } = stateModule
        const view = EditorView.findFromDOM(
          document.querySelector('#body .cm-editor'),
        )
        view.dispatch({
          effects: StateEffect.appendConfig.of(EditorState.readOnly.of(true)),
        })
        if (!view.state.readOnly) throw new Error('editor must be read-only')
      })
      await page.locator('#preview img[data-md-start]').first().click()
      assert.equal(
        await page.getByRole('toolbar', { name: 'Image size' }).count(),
        0,
        'read-only editor must not show controls',
      )
    }
    await page.close()
    console.log(`PASS preview resize ${mobile ? 'mobile' : 'desktop'}`)
  } finally {
    await browser?.close()
    await server.close()
  }
}
await run(false)
await run(true)
