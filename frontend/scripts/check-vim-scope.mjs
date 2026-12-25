import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath = process.env.CHROME ?? readdirSync(cache).filter(n => /^chromium-\d+$/.test(n)).sort().reverse().map(n => join(cache,n,'chrome-linux64/chrome')).find(existsSync)
const server = await createServer({ server: { host:'127.0.0.1', port:0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args:['--no-sandbox'] })
  const page = await browser.newPage({ viewport:{width:1300,height:800} })
  await page.addInitScript(() => {
    const notes = [
      {id:'n1',notebookId:'b1',title:'First',body:'first',tags:['scope'],status:'Active',updatedAt:4},
      {id:'n2',notebookId:'b1',title:'Second',body:'second',tags:['scope'],status:'Active',updatedAt:3},
      {id:'n3',notebookId:'b1',title:'Third',body:'third',tags:['scope'],status:'Active',updatedAt:2},
      {id:'n4',notebookId:'b2',title:'Outside',body:'outside',tags:[],status:'Active',updatedAt:1},
    ]
    const db = {notebooks:[{id:'b1',name:'Books'},{id:'b2',name:'Other'}],notes}
    const settings = {order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',fontWeight:'normal',lineHeight:1.5,wrap:true,vimMode:true,shortcuts:{preview:'Ctrl+E',split:'Ctrl+P',search:'Ctrl+F'}}
    window.go = new Proxy({}, {get:()=>new Proxy({}, {get:()=>new Proxy({}, {get:(_,m)=>async(...a)=>{
      if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if (m==='LoadLibrary') return {data:JSON.parse(JSON.stringify(db))}
      if (m==='SearchNotes') {
        const q=a[0] ?? {}
        return {data:notes.filter(n => (!q.notebookId || n.notebookId===q.notebookId) && (!q.tag || n.tags.includes(q.tag)) && (!q.status || n.status===q.status) && (!q.search || `${n.title} ${n.body}`.toLowerCase().includes(q.search.toLowerCase())))}
      }
      if (m==='GetWorkspaceSettings') return {data:settings}
      if (m==='GetUIState') return {data:{view:'split',noteId:'n1',sidebarHidden:false}}
      if (m==='RenderNote') return {data:'<p>preview</p>'}
      if (m==='Get'||m==='Load'||m==='State') return {}
      if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null
    }})})})
    window.runtime = new Proxy({ClipboardGetText:async()=>'',ClipboardSetText:async()=>true},{get:(o,p)=>p in o?o[p]:()=>()=>{}})
  })
  await page.goto(server.resolvedUrls.local[0])
  await page.locator('.vim-mode-indicator').waitFor({ state: 'attached' })
  await page.getByRole('button',{name:'Books',exact:true}).click()
  await page.waitForFunction(() => document.querySelectorAll('#noteList .note-item').length === 3)
  const editor = page.locator('.cm-content')
  const assertScope = async (id, focus) => {
    await page.waitForFunction(id => document.querySelector('.note-item.selected')?.getAttribute('data-note') === id, id)
    assert.equal(await page.locator('#noteList .note-item').count(), 3)
    assert.equal(await page.getByRole('button',{name:'Books',exact:true}).getAttribute('aria-pressed'), 'true')
    if (focus === 'list') assert.equal(await page.evaluate(() => !!document.activeElement?.closest('#noteList')), true)
    if (focus === 'editor') assert.equal(await page.evaluate(() => !!document.activeElement?.closest('.cm-editor')), true)
  }
  await page.locator('[data-note="n1"]').click()
  await page.keyboard.type('jj')
  await assertScope('n3','list')
  await page.keyboard.type('kk')
  await assertScope('n1','list')
  await page.locator('#noteList').focus()
  await page.keyboard.type('jj')
  await assertScope('n3','list')
  await page.keyboard.type('k')
  await assertScope('n2','list')
  await editor.focus()
  const ex = async command => { await page.keyboard.type(':'+command); await page.keyboard.press('Enter') }
  await ex('prev')
  await assertScope('n1','editor')
  await ex('n')
  await assertScope('n2','editor')
  await ex('p')
  await page.waitForFunction(() => document.activeElement?.id === 'preview')
  await page.keyboard.press('Control+e')
  await page.waitForFunction(() => !!document.activeElement?.closest('.cm-editor'))
  await assertScope('n2','editor')
  console.log('PASS vim scoped navigation and focus')
} finally {
  await browser?.close()
  await server.close()
}
