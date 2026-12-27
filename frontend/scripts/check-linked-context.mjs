import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const port = process.env.PORT ?? '5203'
const url = `http://localhost:${port}/`

function chromePath() {
  if (process.env.CHROME) return process.env.CHROME
  const root = join(homedir(), '.cache/ms-playwright')
  if (!existsSync(root)) return undefined
  return readdirSync(root)
    .filter((name) => /^chromium-\d+$/.test(name))
    .sort()
    .reverse()
    .map((name) => join(root, name, 'chrome-linux64/chrome'))
    .find(existsSync)
}

const near = 'bbbbbbbb-1111-4222-8333-444455556666'
const cursor = 'cccccccc-1111-4222-8333-444455556666'
const far = 'dddddddd-1111-4222-8333-444455556666'
const body = [
  `[far](dotnote:${far})`,
  ...Array.from({ length: 6 }, (_, i) => `filler ${i}`),
  `[near](dotnote:${near.toUpperCase()})`,
  `[cursor](dotnote:${cursor}#part) writing`,
].join('\n')

const stub = `
const state={active:'openai',suggestions:false,linkedContext:false,providers:[{id:'openai',name:'OpenAI',model:'m',fastModel:'f',configured:true}]};
window.sent=[];
const api={
  Get:()=>({data:structuredClone(state)}),
  SetSuggestions:(r)=>{state.suggestions=r.enabled;if(!r.enabled)state.linkedContext=false;return {data:structuredClone(state)}},
  SetLinkedContext:(r)=>{state.linkedContext=r.enabled;return {data:structuredClone(state)}},
  Save:()=>{state.suggestions=false;state.linkedContext=false;return {data:structuredClone(state)}},
  Suggest:(r)=>{window.sent.push(JSON.parse(JSON.stringify(r)));return {data:''}},
  CancelSuggestion:()=>{},
  LoadLibrary:()=>({data:{notebooks:[],notes:[{id:'aaaaaaaa-1111-4222-8333-444455556666',title:'Active',body:${JSON.stringify(body)},tags:[],status:'Active',updatedAt:1}]}}),
  SearchNotes:()=>({data:[{id:'aaaaaaaa-1111-4222-8333-444455556666'}],terms:[]}),
  GetUIState:()=>({data:{}}),
  GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,shortcuts:{}}}),
  ListTemplates:()=>({data:[]}),ListNotebookTemplates:()=>({data:[]}),IndexStatus:()=>({data:''}),
  GetOnboarding:()=>({data:{hidden:true,completed:[]}}),Status:()=>({data:[]}),
  SaveNoteEdit:(r)=>({data:{note:{id:r.id,title:r.edit.title,body:r.edit.body,tags:[],status:'Active',updatedAt:2}}}),
  ListBacklinks:()=>({data:[]}),
};
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(api[m]) return api[m](...a);
  if(m==='Load'||m==='State') return {};
  return null}})})});
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
`

async function waitForServer() {
  for (let i = 0; i < 80; i++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {}
    await new Promise((r) => setTimeout(r, 250))
  }
  throw new Error('vite did not start')
}

const preferences = (page, open) =>
  page.evaluate(async (open) => {
    const store = (await import('/src/stores/modalStore.ts')).useModalStore()
    if (open) store.open({ kind: 'preferences', tab: 'integrations' })
    else store.close()
  }, open)

async function suggest(page) {
  await page.evaluate(() => (window.sent.length = 0))
  await page.click('.cm-line:last-child')
  await page.keyboard.press('End')
  await page.keyboard.type(' x')
  await page.waitForFunction(() => window.sent.length > 0)
  await page.keyboard.press('Control+z')
  return page.evaluate(() => window.sent.at(-1))
}

async function run(page) {
  await page.goto(url)
  await page.waitForSelector('.cm-content')
  const linked = page.locator('#aiLinkedContext')
  await preferences(page, true)
  assert.equal(await linked.isDisabled(), true, 'linked context needs suggestions')
  assert.equal(await linked.isChecked(), false, 'linked context is off by default')
  const warning = await page.locator('#aiLinkedContext').evaluate((input) => input.closest('label').nextElementSibling.textContent.replace(/\s+/g, ' '))
  assert.match(warning, /excerpts of other notes to the active AI provider/)
  await page.check('#aiSuggestions')
  await preferences(page, false)

  let request = await suggest(page)
  assert.ok(!('noteId' in request) && !('links' in request), 'nothing about other notes while off')

  await preferences(page, true)
  await linked.check()
  await preferences(page, false)
  request = await suggest(page)
  assert.equal(request.noteId, 'aaaaaaaa-1111-4222-8333-444455556666')
  assert.deepEqual(request.links, [cursor, near, far], 'cursor line first, then the closest')

  await preferences(page, true)
  await page.uncheck('#aiSuggestions')
  assert.equal(await linked.isChecked(), false, 'turning suggestions off turns it off')
  await page.check('#aiSuggestions')
  assert.equal(await linked.isChecked(), false, 'it does not come back by itself')
  await preferences(page, false)
  request = await suggest(page)
  assert.ok(!('noteId' in request) && !('links' in request))
}

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], { stdio: 'ignore' })
process.on('exit', () => vite.kill())
let failed = 1
try {
  await waitForServer()
  const browser = await chromium.launch({ executablePath: chromePath() })
  const page = await browser.newPage({ viewport: { width: 1200, height: 800 } })
  page.setDefaultTimeout(8000)
  const errors = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.addInitScript(stub)
  await run(page)
  assert.deepEqual(errors, [])
  console.log('PASS linked notes reach the request only when enabled, closest first')
  failed = 0
  await browser.close()
} catch (error) {
  console.error('FAIL', error.message)
} finally {
  vite.kill()
}
process.exit(failed)
