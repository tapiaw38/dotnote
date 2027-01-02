import assert from 'node:assert/strict'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { crc32, deflateSync } from 'node:zlib'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

function chunk(type, data) {
  const tag = Buffer.from(type)
  const len = Buffer.alloc(4)
  len.writeUInt32BE(data.length)
  const sum = Buffer.alloc(4)
  sum.writeUInt32BE(crc32(Buffer.concat([tag, data])))
  return Buffer.concat([len, tag, data, sum])
}

function solidPng(width, height, r, g, b) {
  const stride = width * 4 + 1
  const raw = Buffer.alloc(stride * height)
  for (let y = 0; y < height; y++) {
    const row = y * stride
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 4
      raw[i] = r
      raw[i + 1] = g
      raw[i + 2] = b
      raw[i + 3] = 255
    }
  }
  const ihdr = Buffer.alloc(13)
  ihdr.writeUInt32BE(width, 0)
  ihdr.writeUInt32BE(height, 4)
  ihdr[8] = 8
  ihdr[9] = 6
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk('IHDR', ihdr),
    chunk('IDAT', deflateSync(raw)),
    chunk('IEND', Buffer.alloc(0)),
  ])
}

const png = solidPng(400, 300, 200, 40, 40)
const id = `${'a'.repeat(64)}.png`
const missing = `${'b'.repeat(64)}.png`
const delay = { ms: 0 }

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
const mobile = process.env.IMAGE_MOBILE === '1'
const server = await createServer({
  mode: mobile ? 'mobile' : 'development',
  server: {
    host: '127.0.0.1',
    port: Number(process.env.PORT ?? 0),
    strictPort: true,
  },
})
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage(
    mobile
      ? {
          viewport: { width: 390, height: 844 },
          isMobile: true,
          hasTouch: true,
        }
      : { viewport: { width: 1000, height: 800 } },
  )
  const origin = server.resolvedUrls.local[0]
  const url = `${origin}__image-check`
  await page.route('**/media/**', async (route) => {
    const file = route.request().url().split('/media/')[1] ?? ''
    if (file.startsWith('b'.repeat(64))) {
      return route.fulfill({ status: 404, body: 'missing' })
    }
    if (delay.ms) await new Promise((resolve) => setTimeout(resolve, delay.ms))
    return route.fulfill({
      contentType: 'image/png',
      headers: { 'Cache-Control': 'private, max-age=31536000, immutable' },
      body: png,
    })
  })
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `
    <!doctype html>
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <div class="${mobile ? 'mobile-app' : 'desktop-app'}"><div class="editor-host" style="height: 280px; width: ${mobile ? 350 : 480}px; margin: 16px"></div></div>
    <script type="module">
      import '/src/styles/app.css'
      import '/src/styles/mobile.css'
      import { createMarkdownEditor } from '/src/editor/markdownEditor.ts'
      import { parseImageAlt, withSize } from '/src/editor/imageSize.ts'
      window.withSize = withSize
      window.opened = null
            window.parseImageAlt = parseImageAlt
      window.editor = createMarkdownEditor(document.querySelector('.editor-host'), {
        change() {},
        openImage(src, alt) { window.opened = { src, alt } },
      })
    </script>`,
    }),
  )
  await page.goto(url)
  await page.waitForFunction(() => window.editor)
  const on = {
    wrap: true,
    wrapMode: 'all',
    spellcheck: true,
    highlightActiveLine: false,
    cursorScrollMargin: 0,
    inlineImageWidgets: true,
  }
  const load = (text) =>
    page.evaluate(
      ([value, prefs]) => {
        window.opened = null
        window.editor.setNote('test', value, true)
        window.editor.setPreferences(prefs)
      },
      [text, on],
    )
  const box = (nth = 0) =>
    page
      .locator('.cm-image-widget-img')
      .nth(nth)
      .evaluate((el) => ({
        w: Math.round(el.getBoundingClientRect().width),
        h: Math.round(el.getBoundingClientRect().height),
        src: el.getAttribute('src'),
      }))

  const parsed = await page.evaluate(() =>
    window.parseImageAlt('cat w:240 h:60 extra'),
  )
  assert.deepEqual(parsed, { alt: 'cat extra', width: '240', height: '60' })

  assert.equal(
    await page.evaluate(() => window.withSize('cat w:50% h:100', 'w:240')),
    'cat w:240',
  )
  await load(
    `![same w:100 h:75](dotnote-asset:${id}) ![same w:100 h:75](dotnote-asset:${id})`,
  )
  const selectedImage = page.locator('.cm-image-widget-img').nth(1)
  await selectedImage.waitFor()
  if (mobile) {
    await page.evaluate(
      () =>
        document.activeElement instanceof HTMLElement &&
        document.activeElement.blur(),
    )
    const bounds = await selectedImage.boundingBox()
    const session = await page.context().newCDPSession(page)
    await session.send('Input.dispatchTouchEvent', {
      type: 'touchStart',
      touchPoints: [
        { x: bounds.x + bounds.width / 2, y: bounds.y + bounds.height / 2 },
      ],
    })
    await session.send('Input.dispatchTouchEvent', {
      type: 'touchEnd',
      touchPoints: [],
    })
    await session.detach()
  } else await selectedImage.click()
  await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
  assert.equal(await page.locator('.dn-image-resize').count(), mobile ? 0 : 1)
  const placement = async (image) => {
    const picture = await image.boundingBox()
    const bar = await page.locator('.dn-image-controls').boundingBox()
    assert.ok(
      bar.y + bar.height <= picture.y + 1 ||
        bar.y >= picture.y + picture.height - 1,
      'toolbar does not cover the image',
    )
    return { picture, bar }
  }
  const upper = await placement(selectedImage)
  assert.ok(
    upper.bar.y + upper.bar.height <= upper.picture.y + 1,
    'toolbar moves above when below is clipped',
  )
  await page.keyboard.press('Escape')
  const firstImage = page.locator('.cm-image-widget-img').first()
  if (mobile) await firstImage.tap()
  else await firstImage.click()
  const lower = await placement(firstImage)
  assert.ok(
    lower.bar.y >= lower.picture.y + lower.picture.height - 1,
    'toolbar goes below when space allows',
  )
  await page.keyboard.press('Escape')
  if (mobile) await selectedImage.tap()
  else await selectedImage.click()
  if (mobile)
    assert.notEqual(
      await page.evaluate(() =>
        document.activeElement?.classList.contains('cm-content'),
      ),
      true,
    )
  await page.keyboard.press('Escape')
  assert.equal(await page.locator('.dn-image-controls').count(), 0)
  assert.equal(
    await page.getByRole('toolbar', { name: 'Image size' }).count(),
    0,
  )
  if (mobile) await selectedImage.tap()
  else await selectedImage.click()
  await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
  if (process.env.DOTNOTE_IMAGE_SHOTS) {
    mkdirSync(process.env.DOTNOTE_IMAGE_SHOTS, { recursive: true })
    await page.screenshot({
      path: join(
        process.env.DOTNOTE_IMAGE_SHOTS,
        mobile ? 'editor-mobile.png' : 'editor-desktop.png',
      ),
    })
  }
  await page.getByRole('button', { name: 'Half', exact: true }).click()
  assert.equal(
    await page.evaluate(() => window.editor.getBody()),
    `![same w:100 h:75](dotnote-asset:${id}) ![same w:50%](dotnote-asset:${id})`,
  )
  await page.locator('.cm-content').focus()
  await page.keyboard.press('Control+z')
  assert.equal(
    await page.evaluate(() => window.editor.getBody()),
    `![same w:100 h:75](dotnote-asset:${id}) ![same w:100 h:75](dotnote-asset:${id})`,
  )
  if (mobile) await selectedImage.tap()
  else await selectedImage.click()
  await page.getByRole('button', { name: 'Open image' }).click()
  assert.equal(await page.evaluate(() => window.opened?.src), `/media/${id}`)
  if (mobile) await selectedImage.tap()
  else await selectedImage.click()
  await page.locator('.cm-scroller').dispatchEvent('scroll')
  assert.equal(
    await page.locator('.dn-image-controls').count(),
    1,
    'a scroll event that moves nothing keeps the toolbar',
  )
  await page.locator('.cm-scroller').evaluate((scroller) => {
    scroller.style.transform = 'translateY(40px)'
    scroller.dispatchEvent(new Event('scroll'))
    scroller.style.transform = ''
  })
  assert.equal(await page.locator('.dn-image-controls').count(), 0)
  if (!mobile) {
    await selectedImage.click()
    const handle = page.getByRole('button', { name: 'Resize image' })
    const bounds = await handle.boundingBox()
    await page.mouse.move(bounds.x + 8, bounds.y + 8)
    await page.mouse.down()
    await page.mouse.move(bounds.x - 90, bounds.y + 8)
    await page.mouse.up()
    assert.match(
      await page.evaluate(() => window.editor.getBody()),
      /!\[same w:\d+\]/,
    )
    await page.locator('.cm-content').focus()
    await page.keyboard.press('Control+z')
    assert.equal(
      await page.evaluate(() => window.editor.getBody()),
      `![same w:100 h:75](dotnote-asset:${id}) ![same w:100 h:75](dotnote-asset:${id})`,
    )
    await selectedImage.click({ button: 'right' })
    await page.getByRole('toolbar', { name: 'Image size' }).waitFor()
    await page.mouse.click(900, 600)
    assert.equal(await page.locator('.dn-image-controls').count(), 0)
    assert.equal(
      await page.getByRole('toolbar', { name: 'Image size' }).count(),
      0,
    )
    await selectedImage.click()
    const resize = page.getByRole('button', { name: 'Resize image' })
    const corner = await resize.boundingBox()
    await page.mouse.move(corner.x + 8, corner.y + 8)
    await page.mouse.down()
    await page.keyboard.down('Shift')
    await page.mouse.move(corner.x + 100, corner.y + 8)
    await page.mouse.up()
    await page.keyboard.up('Shift')
    assert.match(
      await page.evaluate(() => window.editor.getBody()),
      /!\[same w:(25|50|75|100)%\]/,
    )
    await page.locator('.cm-content').focus()
    await page.keyboard.press('Control+z')
    await selectedImage.click()
    const cancel = await page
      .getByRole('button', { name: 'Resize image' })
      .boundingBox()
    await page.mouse.move(cancel.x + 8, cancel.y + 8)
    await page.mouse.down()
    await page.mouse.move(cancel.x + 60, cancel.y + 8)
    await page.keyboard.press('Escape')
    await page.mouse.up()
    assert.equal(
      await page.evaluate(() => window.editor.getBody()),
      `![same w:100 h:75](dotnote-asset:${id}) ![same w:100 h:75](dotnote-asset:${id})`,
    )
  }
  if (!mobile) {
    await page.evaluate(
      (prefs) =>
        window.editor.setPreferences({
          ...prefs,
          wrap: false,
          wrapMode: 'off',
        }),
      on,
    )
    const longLine = `![same w:100](dotnote-asset:${id}) ${'longtext '.repeat(2500)}![same w:100](dotnote-asset:${id})`
    await page.evaluate(
      (text) => window.editor.setNote('long-line', text, true),
      longLine,
    )
    await page.evaluate(() => {
      const scroller = document.querySelector('.cm-scroller')
      scroller.scrollLeft = scroller.scrollWidth
    })
    await page.waitForTimeout(500)
    assert.equal(
      await page.locator('.cm-image-widget-img').count(),
      1,
      'only the image in the visible part of the long line is rendered',
    )
    await page.locator('.cm-image-widget-img').evaluate((image) => {
      image.click()
      const bar = image
        .closest('.cm-image-widget')
        .querySelector('.dn-image-controls')
      const half = [...bar.querySelectorAll('button')].find(
        (button) => button.textContent === 'Half',
      )
      half.click()
    })
    const result = await page.evaluate(() => window.editor.getBody())
    assert.equal(
      result,
      longLine.slice(0, -`![same w:100](dotnote-asset:${id})`.length) +
        `![same w:50%](dotnote-asset:${id})`,
    )
    await page.evaluate((prefs) => window.editor.setPreferences(prefs), on)
  }
  await load(`before\n![cat h:120](dotnote-asset:${id})\nafter`)
  await page.locator('.cm-image-widget-img').waitFor()
  let size = await box()
  assert.equal(size.w, 160)
  assert.equal(size.h, 120)

  await load(`![cat w:240 h:60](dotnote-asset:${id})`)
  await page.locator('.cm-image-widget-img').waitFor()
  size = await box()
  assert.equal(size.w, 240)
  assert.equal(size.h, 60)

  await load(`![a](dotnote-asset:${id}) ![b](dotnote-asset:${id})`)
  await page.locator('.cm-image-widget-img').nth(1).waitFor()
  assert.equal(await page.locator('.cm-image-widget-img').count(), 2)

  await load('```\n![cat](dotnote-asset:' + id + ')\n```')
  assert.equal(await page.locator('.cm-image-widget-img').count(), 0)

  await load(`![gone](dotnote-asset:${missing})`)
  await page.waitForFunction(
    () =>
      document.querySelector('.cm-image-widget.is-missing') &&
      !document.querySelector('.cm-image-widget-img'),
  )

  delay.ms = 500
  await load(`keep\n![cat](dotnote-asset:${id})\nbelow`)
  await page.getByText('below', { exact: true }).click()
  const clicked = await page.evaluate(() => window.editor.captureRange()?.from)
  await page.locator('.cm-image-widget-img').waitFor()
  const stayed = await page.evaluate(() => window.editor.captureRange()?.from)
  assert.equal(stayed, clicked)
  delay.ms = 0

  const bulky = `${'paragraph text for a long note.\n'.repeat(6000)}![cat](dotnote-asset:${id})\n`
  assert.ok(bulky.length > 180000)
  await load(bulky)
  await page.evaluate(() =>
    window.editor.goToLine(window.editor.getBody().split('\n').length - 1),
  )
  await page.locator('.cm-image-widget-img').waitFor({ timeout: 15000 })

  await page.evaluate(() => window.editor.goToLine(1))
  await page.evaluate(() => window.editor.typeText('x'))
  assert.equal(
    await page.evaluate(() => window.editor.getBody().startsWith('xparagraph')),
    true,
  )

  await page.evaluate(() =>
    window.editor.setPreferences({
      wrap: true,
      wrapMode: 'all',
      spellcheck: true,
      highlightActiveLine: false,
      cursorScrollMargin: 0,
      inlineImageWidgets: false,
    }),
  )
  assert.equal(await page.locator('.cm-image-widget').count(), 0)

  await load(`![cat](dotnote-asset:${id})`)
  await page.locator('.cm-image-widget-img').waitFor()
  await page.locator('.cm-image-widget-img').dblclick()
  const opened = await page.evaluate(() => window.opened)
  assert.equal(opened.src, `/media/${id}`)

  await load(`grab me
![cat](dotnote-asset:${id})
end`)
  await page.locator('.cm-image-widget-img').waitFor()
  await page.evaluate(() => window.editor.selectLines(1, 1))
  const start = page.locator('.cm-line').first()
  await start.dragTo(page.getByText('end', { exact: true }))
  assert.match(await page.evaluate(() => window.editor.getBody()), /!\[cat\]/)

  await page.evaluate(async () => {
    await window.editor.setVim(true)
  })
  await load(`one\n![cat](dotnote-asset:${id})\nthree`)
  await page.locator('.cm-image-widget-img').waitFor()
  await page.evaluate(() => window.editor.goToLine(1))
  const host = page.locator('.cm-content')
  await host.press('j')
  await host.press('j')
  const vimLine = await page.evaluate(
    () =>
      window.editor
        .getBody()
        .slice(window.editor.captureRange().from)
        .split('\n')[0],
  )
  assert.equal(vimLine.startsWith('three'), true)

  await page.evaluate(() => window.editor.setVim(false))
  const widths = (w) =>
    page.locator('.editor-host').evaluate((el, value) => {
      el.style.width = `${value}px`
    }, w)
  const sizes = async () => {
    await page.waitForTimeout(150)
    return page.locator('.cm-image-widget-img').evaluateAll((all) =>
      all.map((el) => {
        const r = el.getBoundingClientRect()
        return [Math.round(r.width), Math.round(r.height)]
      }),
    )
  }
  const line = await (async () => {
    await widths(600)
    await load(`![probe w:100%](dotnote-asset:${id})`)
    await page.locator('.cm-image-widget-img').waitFor()
    return (await sizes())[0][0]
  })()
  const all = ['', ' w:500', ' w:500 h:100', ' h:120', ' w:50%']
    .map((size) => `![a${size}](dotnote-asset:${id})`)
    .join('\n\n')
  const check = async (width) => {
    await widths(width)
    const box = line - (600 - width)
    const got = await sizes()
    const expected = [
      [400, 300],
      [500, 375],
      [500, 100],
      [160, 120],
      [box / 2, (box / 2) * 0.75],
    ].map(([w, h]) => (w > box ? [box, (box * h) / w] : [w, h]))
    got.forEach(([w, h], i) => {
      assert.ok(
        Math.abs(w - expected[i][0]) <= 1.5 &&
          Math.abs(h - expected[i][1]) <= 1.5,
        `${width}px image ${i}: ${w}x${h}, want ${expected[i]}`,
      )
    })
  }
  await page.locator('.editor-host').evaluate((el) => {
    el.style.height = '2400px'
  })
  await widths(600)
  await load(all)
  await page.locator('.cm-image-widget-img').nth(4).waitFor()
  await check(600)
  await check(300)
  await check(600)

  // A second load comes from the cache, complete before it is attached.
  await load('other note')
  await load(all)
  await page.locator('.cm-image-widget-img').nth(4).waitFor()
  await check(600)

  // Without line wrapping a long line must not let the image outgrow the editor.
  await widths(300)
  await page.evaluate(
    (prefs) =>
      window.editor.setPreferences({ ...prefs, wrapMode: 'off', wrap: false }),
    on,
  )
  await page.evaluate(
    (value) => window.editor.setNote('unwrapped', value, true),
    `${'long '.repeat(80)}\n![a](dotnote-asset:${id})`,
  )
  await page.locator('.cm-image-widget-img').waitFor()
  const unwrapped = (await sizes())[0]
  assert.ok(unwrapped[0] <= 300, `unwrapped image ${unwrapped}`)
  await page.evaluate((prefs) => window.editor.setPreferences(prefs), on)

  // The preference survives switching notes.
  await page.evaluate(
    (prefs) =>
      window.editor.setPreferences({ ...prefs, inlineImageWidgets: false }),
    on,
  )
  await page.evaluate(
    (value) => window.editor.setNote('next', value, true),
    all,
  )
  await page.waitForTimeout(200)
  assert.equal(await page.locator('.cm-image-widget').count(), 0)

  // Relative paths go through the backend with the note id; nothing else is
  // ever requested.
  const asked = []
  page.on('request', (request) => asked.push(request.url()))
  await page.evaluate((prefs) => window.editor.setPreferences(prefs), on)
  let served = true
  await page.route('**/linked-media**', (route) =>
    served
      ? route.fulfill({ contentType: 'image/png', body: png })
      : route.fulfill({ status: 404, body: 'no' }),
  )
  await widths(600)
  await load('![rel w:100](./img/a%20b.png)')
  await page.locator('.cm-image-widget-img').waitFor()
  const requested = new URL(asked.find((u) => u.includes('linked-media')))
  assert.equal(requested.searchParams.get('note'), 'test')
  assert.equal(requested.searchParams.get('src'), './img/a%20b.png')
  assert.equal((await sizes())[0][0], 100)

  asked.length = 0
  await load(
    [
      '![a](/etc/x.png)',
      '![b](file:///x.png)',
      '![c](https://example.invalid/x.png)',
      '![d](x.svg)',
      '![e](//example.invalid/x.png)',
      '![f](data:image/png;base64,AAAA)',
    ].join('\n'),
  )
  await page.waitForTimeout(300)
  // Only the https one gets a widget, a box that has requested nothing.
  assert.equal(await page.locator('.cm-image-widget').count(), 1)
  assert.equal(
    await page.locator('.cm-image-widget .dn-remote-image').count(),
    1,
  )
  assert.equal(await page.locator('.cm-image-widget img').count(), 0)
  assert.deepEqual(asked, [])

  served = false
  await load('![gone](gone.png)')
  await page.waitForSelector('.cm-image-widget.is-missing', {
    state: 'attached',
  })
  served = true
  await page.evaluate(() => window.editor.refreshImages())
  await page.locator('.cm-image-widget-img').waitFor()

  // The preview keeps the alternative text of an image it cannot read.
  const app = await browser.newPage()
  await app.route('**/linked-media**', (route) =>
    route.request().url().includes('gone')
      ? route.fulfill({ status: 404, body: 'no' })
      : route.fulfill({ contentType: 'image/png', body: png }),
  )
  await app.addInitScript(`
    const db={notebooks:[{id:'b',name:'B'}],notes:[{id:'n1',notebookId:'b',title:'T',body:'x',tags:[],status:'Active',updatedAt:1}]};
    window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
      if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if(m==='LoadLibrary') return {data:JSON.parse(JSON.stringify(db))};
      if(m==='SearchNotes') return {data:db.notes};
      if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',wrap:true,shortcuts:{}}};
      if(m==='RenderNote') return {data:'<p><img src="/linked-media?note='+a[0].noteId+'&amp;src=ok.png" alt="OK"></p><p><img src="/linked-media?note='+a[0].noteId+'&amp;src=gone.png" alt="Gone picture"></p>'};
      if(m==='GetUIState') return {data:{view:'preview'}};
      if(m==='Get'||m==='Load'||m==='State') return {};
      if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null}})})});
    window.runtime=new Proxy({},{get:()=>()=>()=>{}});
  `)
  await app.goto(origin)
  await app.getByText('Gone picture').waitFor()
  assert.equal(await app.locator('#preview img').count(), 1)
  await app.close()

  console.log('PASS inline attachment widgets')
} finally {
  await browser?.close()
  await server.close()
}
