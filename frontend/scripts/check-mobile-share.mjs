import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const port = process.env.PORT ?? '5313'
const url = `http://localhost:${port}/`
const viteBin = fileURLToPath(
  new URL('../node_modules/vite/bin/vite.js', import.meta.url),
)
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

const imageBody = 'See the photo\n\n![diagram](attachments/a.png)\n'
const longBody = 'x'.repeat(100_001)
const limitBody = 'y'.repeat(100_000)
const library = {
  notebooks: [{ id: 'w', name: 'Dotnote app', icon: 'lucide:rocket' }],
  notes: [
    {
      id: 'n1',
      notebookId: 'w',
      title: 'Ship the Android app',
      body: '## Before release\n\nKeep this line.',
      tags: [],
      status: 'Active',
      updatedAt: Date.now(),
    },
    {
      id: 'n2',
      notebookId: 'w',
      title: 'Published note',
      body: 'Public body',
      tags: [],
      status: 'Active',
      updatedAt: Date.now() - 1000,
      published: {
        gistId: 'g1',
        url: 'https://gist.example/public',
        updatedAt: Date.now(),
      },
    },
    {
      id: 'n3',
      notebookId: 'w',
      title: 'Groceries',
      body: imageBody,
      tags: [],
      status: 'Active',
      updatedAt: Date.now() - 2000,
    },
    {
      id: 'long',
      notebookId: 'w',
      title: 'Long note',
      body: longBody,
      tags: [],
      status: 'Active',
      updatedAt: Date.now() - 3000,
    },
    {
      id: 'limit',
      notebookId: 'w',
      title: 'Limit note',
      body: limitBody,
      tags: [],
      status: 'Active',
      updatedAt: Date.now() - 4000,
    },
  ],
}

const stub = `
const db=${JSON.stringify(library)}; const clone=(v)=>JSON.parse(JSON.stringify(v));
window.calls=[]; window.listeners={}; window.shared=[]; window.shareMode='ok';
window.syncStatus={phase:'idle',reason:'',lastSyncedAt:Date.now()-60000,pending:0,conflicts:0,skipped:0};
const find=(r)=>db.notes.find(n=>n.id===(r.noteId??r.id));
const api={
 LoadLibrary:()=>({data:clone({...db,templates:[]})}),
 SearchNotes:(q)=>({data:clone(db.notes.filter(n=>!n.deletedAt&&(!q.notebookId||n.notebookId===q.notebookId)&&(!q.search||(n.title+n.body).toLowerCase().includes(q.search.toLowerCase())))),terms:[]}),
 SaveNoteEdit:(r)=>new Promise((resolve)=>{window.finishSave=()=>{const n=find(r);Object.assign(n,r.edit);resolve({data:{note:clone(n)}})}}),
 ListBacklinks:()=>({data:[]}), GetUIState:()=>({data:{noteId:'n2'}}),
 GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,inlineImageWidgets:true,shortcuts:{}}}),
 ListTemplates:()=>({data:[]}),ListNotebookTemplates:()=>({data:[]}),IndexStatus:()=>({data:''}),GetOnboarding:()=>({data:{hidden:true,completed:[]}}),
 Session:()=>({data:{signedIn:true,user:{id:'u',email:'ana@example.com',name:'Ana Torres'},coreUrl:''}}),
 Get:()=>({data:{active:'',suggestions:true,providers:[]}}),
 GetSyncStatus:()=>({data:clone(window.syncStatus)}),
 RenderNote:()=>({data:'<p>Preview</p>'}),
};
const allowed=new Set(['App','LibraryAPI','SettingsAPI','UIStateAPI','MarkdownAPI','AttachmentAPI','AIAPI','AccountAPI','CloudSyncAPI','WebPageAPI']);
window.go={wailsadapter:new Proxy({},{get:(_,a)=>new Proxy({},{get:(_,m)=>async(...v)=>{window.calls.push([a,m,clone(v)]);if(!allowed.has(a))throw JSON.stringify({code:'mobile:method:not-found',message:'Not available on mobile: '+a+'.'+m});return api[m]?api[m](...v):{data:null}}})})};
window.runtime=new Proxy({},{get:(_,m)=>m==='EventsOnMultiple'?(n,f)=>{(window.listeners[n]??=[]).push(f);return ()=>{}}:()=>{}});
navigator.share=async(data)=>{window.shared.push(data);if(window.shareMode==='cancel')throw new DOMException('Share canceled','AbortError')};
`

async function waitServer() {
  for (let i = 0; i < 80; i++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  throw new Error('Vite did not start')
}

const labels = (page) =>
  page.locator('.m-context button').evaluateAll((buttons) =>
    buttons.map((button) => button.textContent.trim()),
  )

async function openMenu(page, id) {
  await page.locator(`[data-note="${id}"]`).dispatchEvent('contextmenu')
  await page.getByRole('button', { name: 'Share', exact: true }).waitFor()
}

const vite = spawn(
  process.execPath,
  [viteBin, '--mode', 'mobile', '--port', port, '--strictPort'],
  { stdio: 'ignore' },
)
let browser
try {
  await waitServer()
  browser = await chromium.launch({ executablePath })
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
    permissions: ['clipboard-read', 'clipboard-write'],
  })
  const page = await context.newPage()
  const failures = []
  page.on('pageerror', (error) => failures.push(String(error)))
  await page.addInitScript(stub)
  await page.goto(url)
  await page.locator('[data-note="n1"]').waitFor()

  await openMenu(page, 'n3')
  assert.deepEqual(await labels(page), [
    'Pin to top',
    'Move to…',
    'Duplicate',
    'Share',
    'Copy content',
    'Copy Markdown link',
    'Move to Trash',
  ])
  console.log('PASS unpublished menu order')

  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page.waitForFunction(() => window.shared.length === 1)
  assert.equal(await page.evaluate(() => window.shared[0].title), 'Groceries')
  assert.equal(await page.evaluate(() => window.shared[0].text), imageBody)
  assert.equal(await page.evaluate(() => window.shared[0].files), undefined)
  assert.equal(await page.evaluate(() => window.shared[0].url), undefined)
  assert.equal(await page.locator('.m-shell.note-open').count(), 0)
  console.log('PASS share sends title and markdown text')

  await openMenu(page, 'n3')
  await page.getByRole('button', { name: 'Copy content', exact: true }).tap()
  await page.getByText('Note copied.').waitFor()
  assert.equal(await page.evaluate(() => navigator.clipboard.readText()), imageBody)
  assert.equal(await page.locator('.m-shell.note-open').count(), 0)
  console.log('PASS copy content writes the markdown')

  await openMenu(page, 'n3')
  await page.getByRole('button', { name: 'Copy Markdown link', exact: true }).tap()
  await page.getByText('Markdown link copied.').waitFor()
  assert.match(
    await page.evaluate(() => navigator.clipboard.readText()),
    /\[Groceries\]\(dotnote:n3\)/,
  )
  console.log('PASS copy markdown link stays available')

  await openMenu(page, 'n2')
  assert.deepEqual(await labels(page), [
    'Pin to top',
    'Move to…',
    'Duplicate',
    'Share',
    'Copy content',
    'Copy public link',
    'Copy Markdown link',
    'Move to Trash',
  ])
  await page.getByRole('button', { name: 'Copy public link', exact: true }).tap()
  await page.getByText('Public link copied.').waitFor()
  assert.equal(
    await page.evaluate(() => navigator.clipboard.readText()),
    'https://gist.example/public',
  )
  console.log('PASS public link only on published notes')

  await openMenu(page, 'long')
  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page
    .getByText('This note is too long to share. Use Copy content instead.')
    .waitFor()
  assert.equal(await page.evaluate(() => window.shared.length), 1)
  await page.getByRole('button', { name: 'Dismiss warning' }).tap()
  console.log('PASS long notes warn instead of sharing')

  await openMenu(page, 'limit')
  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page.waitForFunction(() => window.shared.length === 2)
  assert.equal(
    await page.evaluate(() => window.shared[1].text.length),
    100_000,
  )
  console.log('PASS 100000 characters still share')

  await page.evaluate(() => {
    window.shareMode = 'cancel'
  })
  await openMenu(page, 'n3')
  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page.waitForFunction(() => window.shared.length === 3)
  await page.waitForTimeout(300)
  assert.equal(await page.getByText('Share canceled').count(), 0)
  assert.equal(await page.getByText('An unexpected error occurred.').count(), 0)
  assert.equal(await page.locator('.notice-warning').count(), 0)
  console.log('PASS canceling share is not an error')

  await page.evaluate(() => {
    window.shareMode = 'ok'
  })
  await page.locator('[data-note="n1"]').tap()
  await page.locator('.cm-content').waitFor()
  await page.locator('.cm-content').click()
  await page.keyboard.press('End')
  await page.keyboard.type(' unsaved')
  await page.getByRole('button', { name: 'Back to notes' }).tap()
  await page.locator('[data-note="n1"]').waitFor()
  assert.equal(
    await page.locator('[data-note="n1"]').getAttribute('aria-pressed'),
    'true',
  )
  await openMenu(page, 'n3')
  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page.waitForFunction(() => window.shared.length === 4)
  assert.equal(
    await page.locator('[data-note="n1"]').getAttribute('aria-pressed'),
    'true',
  )
  assert.equal(
    await page.locator('[data-note="n3"]').getAttribute('aria-pressed'),
    'false',
  )
  assert.equal(await page.locator('.m-shell.note-open').count(), 0)
  console.log('PASS share keeps the selection')

  await openMenu(page, 'n1')
  await page.getByRole('button', { name: 'Copy content', exact: true }).tap()
  await page.getByText('Note copied.').waitFor()
  assert.match(
    await page.evaluate(() => navigator.clipboard.readText()),
    /unsaved$/,
  )
  await openMenu(page, 'n1')
  await page.getByRole('button', { name: 'Share', exact: true }).tap()
  await page.waitForFunction(() => window.shared.length === 5)
  assert.match(await page.evaluate(() => window.shared[4].text), /unsaved$/)
  assert.equal(
    await page.evaluate(() =>
      window.calls.some(([, method]) => method === 'SaveNoteEdit'),
    ),
    true,
  )
  await page.evaluate(() => window.finishSave?.())
  console.log('PASS share and copy use unsaved open-note text')

  assert.deepEqual(failures, [])
  await context.close()
} finally {
  await browser?.close()
  vite.kill()
}
