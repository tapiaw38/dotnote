import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const port = process.env.PORT ?? '5237'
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

const png = Buffer.from(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==',
  'base64',
)
const link = `![ok.png](dotnote-asset:${'a'.repeat(64)}.png)`
const stub = `
const note={id:'n1',notebookId:'w',title:'Attach',body:'Keep this line',tags:[],status:'Active',createdAt:1,updatedAt:1};
window.added=[];
window.go={wailsadapter:new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
  if(m==='LoadLibrary') return {data:{notebooks:[{id:'w',name:'Writing'}],notes:[note],templates:[]}};
  if(m==='SearchNotes') return {data:[note],terms:[]};
  if(m==='ListTemplates'||m==='ListNotebookTemplates'||m==='Status'||m==='ListBacklinks') return {data:[]};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,inlineImageWidgets:true,shortcuts:{}}};
  if(m==='GetOnboarding') return {data:{hidden:true,completed:[]}};
  if(m==='GetUIState') return {data:{}};
  if(m==='IndexStatus') return {data:''};
  if(m==='Session') return {data:{signedIn:false}};
  if(m==='GetSyncStatus') return {data:{phase:'off',reason:'',pending:0,conflicts:0,skipped:0}};
  if(m==='SaveNoteEdit') return {data:{note:{...note,...args[0].edit}}};
  if(m==='AddAttachment'){ window.added.push(args[0].name); return {data:${JSON.stringify(link)}}; }
  return {data:null};
}})})};
window.runtime=new Proxy({},{get:(_,m)=>m==='EventsOnMultiple'?()=>()=>{}:()=>{}});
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

const body = (page) =>
  page.evaluate(
    () =>
      document
        .querySelector('.cm-content')
        .cmTile?.view?.state.doc.toString() ??
      document.querySelector('.cm-content').innerText,
  )

async function choose(page, file) {
  const [chooser] = await Promise.all([
    page.waitForEvent('filechooser'),
    page.getByRole('button', { name: 'Add photos' }).tap(),
  ])
  await chooser.setFiles(file)
}

const vite = spawn(
  process.execPath,
  [viteBin, '--mode', 'mobile', '--port', port, '--strictPort'],
  {
    stdio: 'ignore',
  },
)
let browser
try {
  await waitServer()
  browser = await chromium.launch({ executablePath })
  const page = await browser.newPage({
    viewport: { width: 390, height: 844 },
    hasTouch: true,
    isMobile: true,
  })
  await page.addInitScript(stub)
  await page.goto(url)
  await page.locator('[data-note="n1"]').tap()
  await page.locator('.cm-line', { hasText: 'Keep this line' }).tap()
  await page.getByRole('toolbar', { name: 'Markdown formatting' }).waitFor()
  await page.evaluate(() => {
    const read = Blob.prototype.arrayBuffer
    Blob.prototype.arrayBuffer = function () {
      if (this.name === 'gone.jpg')
        return Promise.reject(
          new DOMException(
            'The requested file could not be read',
            'NotReadableError',
          ),
        )
      return read.call(this)
    }
  })
  const before = await body(page)
  await choose(page, {
    name: 'gone.jpg',
    mimeType: 'image/jpeg',
    buffer: Buffer.from([1, 2, 3, 4]),
  })
  await page.getByRole('alert').waitFor()
  assert.equal(
    await page.getByRole('alert').textContent(),
    '"gone.jpg" could not be read. Choose it again.',
  )
  assert.equal(await body(page), before)
  assert.deepEqual(await page.evaluate(() => window.added), [])
  await choose(page, { name: 'ok.png', mimeType: 'image/png', buffer: png })
  await page.waitForFunction(
    (value) => document.querySelector('.cm-content')?.innerText.includes(value),
    link,
  )
  assert.match(await body(page), /dotnote-asset:/)
  assert.deepEqual(await page.evaluate(() => window.added), ['ok.png'])
  console.log(
    'PASS unreadable attachment keeps the note and allows another photo',
  )
} finally {
  await browser?.close()
  vite.kill()
}
