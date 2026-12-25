// Images on the internet: nothing is requested until the user asks for one.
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
// 1x1 PNG
const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)

const escapeHtml = (v) =>
  v.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const diagrams = [
  'flowchart LR\nA@{ img: "https://example.invalid/shape.png", label: "x", w: 60, h: 60 }',
  "flowchart LR\nB[\"<img src='https://example.invalid/label.png'/>\"]",
  '%%{init: {"themeCSS": ".node rect { fill: url(https://example.invalid/css.svg#a); } svg { background-image: url(https://example.invalid/bg.png); }"}}%%\nflowchart LR\nC-->D',
]
const mermaidHtml = diagrams
  .map(
    (d) =>
      '<pre><code class="language-mermaid">' + escapeHtml(d) + '</code></pre>',
  )
  .join('')

const first = '![Chart w:80](https://example.invalid/a.png)'
const body = [
  'Title',
  '',
  first,
  '',
  '![](https://github.com@evil.invalid/x.png)',
  '',
  '![<img src=x onerror=window.xss=1>](https://bücher.invalid/y.png?q="><img/src=x>)',
  '',
  '![gone](https://example.invalid/gone.png)',
  '',
  '![a](http://example.invalid/http.png) ![b](//example.invalid/rel.png) ![c](data:image/png;base64,AAAA)',
  '',
  '```',
  '![d](https://example.invalid/fenced.png)',
  '```',
].join('\n')

// The preview as the Go renderer marks it (see markdown_api_test.go).
const stub = `
const escape=(v)=>v.replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
const render=(source)=>source.replace(/\\\`\\\`\\\`[^]*?\\\`\\\`\\\`/g,'').split('\\n').map((line)=>{
  const m=/^!\\[([^\\]]*)\\]\\((https:\\/\\/.*)\\)$/.exec(line);
  if(!m) return '<p>'+escape(line)+'</p>';
  const width=/ w:(\\d+)/.exec(m[1]);
  return '<p><span class="md-remote-image" data-src="'+escape(m[2])+'" data-width="'+(width?width[1]:'')+'" data-height="">'+escape(m[1].replace(/ w:\\d+/,''))+'</span></p>';
}).join('');
const db={notebooks:[{id:'b',name:'B'}],notes:[
 {id:'n1',notebookId:'b',title:'Remote',body:${JSON.stringify(body)},tags:[],status:'Active',updatedAt:2},
 {id:'n2',notebookId:'b',title:'Same address',body:${JSON.stringify(first)},tags:[],status:'Active',updatedAt:1}]};
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if(m==='LoadLibrary') return {data:JSON.parse(JSON.stringify(db))};
  if(m==='SearchNotes') return {data:db.notes};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',wrap:true,shortcuts:{}}};
  if(m==='RenderNote') return {data:render(a[0].source)+${JSON.stringify(mermaidHtml)}};
  if(m==='GetUIState') return {data:{view:'split',noteId:'n1'}};
  if(m==='UpdateNoteBody'||m==='SaveNoteEdit') return {data:{note:{...db.notes[0],...(a[0].edit??{body:a[0].body})}}};
  if(m==='Get'||m==='Load'||m==='State') return {};
  if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null}})})});
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
`

const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const context = await browser.newContext({
    viewport: { width: 1400, height: 1000 },
  })
  const requests = []
  // Every request that leaves the app, whatever makes it.
  context.on('request', (request) => {
    if (new URL(request.url()).hostname.endsWith('.invalid'))
      requests.push(request)
  })
  await context.route(/\.invalid/, (route) =>
    route.request().url().includes('gone')
      ? route.fulfill({ status: 404, body: 'no' })
      : route.fulfill({
          contentType: 'image/png',
          headers: { 'Cache-Control': 'no-store' },
          body: png,
        }),
  )
  const page = await context.newPage()
  page.setDefaultTimeout(5000)
  const errors = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.addInitScript(stub)
  await page.goto(server.resolvedUrls.local[0])

  const preview = page.locator('#preview .dn-remote-image')
  const editor = page.locator('.editor-host .dn-remote-image')
  const settle = () => page.waitForTimeout(500)
  const open = async (title) => {
    await page.locator('.note-item', { hasText: title }).click()
    await settle()
  }
  const view = async (name) => {
    await page.click(`.view-switch button[aria-label="${name}"]`)
    await settle()
  }
  const type = async (value) => {
    await page.locator('.cm-line', { hasText: 'Title' }).click()
    await page.keyboard.press('End')
    await page.keyboard.type(value)
    await settle()
  }

  await preview.first().waitFor()
  await editor.first().waitFor()
  await page
    .locator('#preview .mermaid-diagram iframe')
    .first()
    .waitFor({ timeout: 15000 })
  assert.equal(await page.locator('#preview .mermaid-diagram iframe').count(), 3)
  assert.equal(await preview.count(), 4)
  assert.equal(await editor.count(), 4)
  await type(' typed')
  for (const name of ['Edit', 'Preview', 'Split view']) await view(name)
  await open('Same address')
  await open('Remote')
  assert.deepEqual(
    requests.map((r) => r.url()),
    [],
    'requests before a click',
  )

  // The host shown is the one contacted, international names in punycode.
  for (const boxes of [preview, editor]) {
    assert.deepEqual(await boxes.locator('.dn-remote-host').allTextContents(), [
      'example.invalid',
      'evil.invalid',
      'xn--bcher-kva.invalid',
      'example.invalid',
    ])
    assert.equal(
      await boxes.nth(2).locator('.dn-remote-alt').textContent(),
      '<img src=x onerror=window.xss=1>',
    )
  }
  assert.equal(await page.locator('.dn-remote-image img').count(), 0)

  // The button in the editor does not move the cursor.
  await page.locator('.cm-line', { hasText: 'Title' }).click()
  await page.keyboard.press('Home')
  await settle()
  const cursor = () => page.locator('.cm-cursor').first().boundingBox()
  const before = await cursor()
  await editor.nth(3).getByRole('button').click()
  await editor.nth(3).locator('.dn-remote-failed').waitFor()
  assert.deepEqual(await cursor(), before)
  assert.equal(
    await page.evaluate(() =>
      document.activeElement.className.includes('cm-content'),
    ),
    true,
  )
  assert.equal(requests.length, 1)
  // Both views go back to the box with a notice.
  assert.equal(await preview.nth(3).locator('.dn-remote-failed').count(), 1)
  assert.equal(await preview.nth(3).getByRole('button').isEnabled(), true)

  requests.length = 0
  await preview.first().getByRole('button').click()
  await preview.first().locator('img').waitFor()
  await editor.first().locator('img').waitFor()
  await settle()
  assert.equal(requests.length, 1, 'one request for one click')
  assert.equal(requests[0].url(), 'https://example.invalid/a.png')
  assert.equal((await requests[0].allHeaders()).referer, undefined)
  assert.equal(
    await preview.first().locator('img').getAttribute('referrerpolicy'),
    'no-referrer',
  )
  assert.equal((await preview.first().locator('img').boundingBox()).width, 80)

  // It stays loaded and nothing else is loaded.
  await type(' more')
  for (const name of ['Edit', 'Preview', 'Split view']) await view(name)
  await open('Same address')
  assert.equal(await preview.locator('img').count(), 0, 'remembered per note')
  await open('Remote')
  assert.equal(await preview.locator('img').count(), 1)
  assert.equal(await editor.locator('img').count(), 1)
  assert.equal(requests.length, 1, 'asked again')

  // Zooming does not ask again with a referrer.
  await preview.first().locator('img').dblclick()
  await page.locator('.zoom-viewer img').waitFor()
  assert.equal(
    await page.locator('.zoom-viewer img').getAttribute('referrerpolicy'),
    'no-referrer',
  )
  await page.keyboard.press('Escape')

  // A changed address needs a new click.
  await page.locator('.cm-line', { hasText: 'a.png' }).click()
  await page.keyboard.press('End')
  await page.keyboard.press('ArrowLeft')
  await page.keyboard.type('?v=2')
  await settle()
  assert.equal(await preview.locator('img').count(), 0)
  assert.equal(await editor.locator('img').count(), 0)
  assert.equal(requests.length, 1)
  assert.ok(
    (await Promise.all(requests.map((r) => r.allHeaders()))).every(
      (h) => !h.referer,
    ),
  )

  // The menu writes `https://` for the user to complete: nothing to request.
  const sent = requests.length
  await page.locator('.cm-line', { hasText: 'Title' }).click()
  await page.keyboard.press('End')
  await page.keyboard.press('Enter')
  await page.keyboard.type('/remote')
  await page
    .locator('.cm-tooltip-autocomplete', { hasText: 'Remote image' })
    .waitFor()
  await settle()
  await page.keyboard.press('Enter')
  await settle()
  await page.locator('.cm-line', { hasText: '![alt](https://)' }).waitFor()
  assert.equal(requests.length, sent, 'the template asks for nothing')
  await page.keyboard.type('example.invalid/typed.png')
  await settle()
  assert.equal(requests.length, sent, 'typing the address asks for nothing')

  assert.equal(await page.evaluate(() => window.xss), undefined)
  assert.deepEqual(errors, [])
  assert.deepEqual(
    [...new Set(requests.map((r) => r.url()))].filter((url) =>
      /shape\.png|label\.png|css\.svg|bg\.png/.test(url),
    ),
    [],
    'mermaid diagrams must not request the network',
  )
  console.log('PASS remote images load only on request')
} finally {
  await browser?.close()
  await server.close()
}
