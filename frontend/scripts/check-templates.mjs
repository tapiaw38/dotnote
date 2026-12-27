import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const port = process.env.PORT ?? '5204'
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

const stub = `
const template={id:'own',title:'Review',body:'# Review',agentInstructions:'private guidance'};
window.saved=[];
const api={
  LoadLibrary:()=>({data:{notebooks:[],notes:[],templates:[structuredClone(template)]}}),
  ListTemplates:()=>({data:[structuredClone(template)]}),
  SaveTemplate:(r)=>{window.saved.push(JSON.parse(JSON.stringify(r)));Object.assign(template,{title:r.title,body:r.body})},
  SearchNotes:()=>({data:[],terms:[]}),
  GetUIState:()=>({data:{}}),
  GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,shortcuts:{}}}),
  ListNotebookTemplates:()=>({data:[]}),IndexStatus:()=>({data:''}),
  GetOnboarding:()=>({data:{hidden:true,completed:[]}}),Status:()=>({data:[]}),
};
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(api[m]) return api[m](...a);
  if(m==='Get'||m==='Load'||m==='State') return {};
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

async function edit(page, title, body) {
  await page.evaluate(async () => {
    const store = (await import('/src/stores/modalStore.ts')).useModalStore()
    store.open({ kind: 'editTemplate', templateId: 'own' })
  })
  await page.waitForSelector('#editTemplateBody')
  const shown = await page.inputValue('#editTemplateBody')
  await page.fill('#editTemplateName', title)
  if (body) await page.fill('#editTemplateBody', body)
  await page.click('dialog[open] button.primary')
  await page.waitForSelector('dialog[open]', { state: 'detached' })
  return shown
}

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], { stdio: 'ignore' })
process.on('exit', () => vite.kill())
let failed = 1
try {
  await waitForServer()
  const browser = await chromium.launch({ executablePath: chromePath() })
  const page = await browser.newPage()
  page.setDefaultTimeout(8000)
  await page.addInitScript(stub)
  await page.goto(url)
  await page.waitForSelector('#allNotes')
  await page.waitForTimeout(500)
  assert.equal(await edit(page, 'First', '# Changed'), '# Review')
  assert.equal(await edit(page, 'Second'), '# Changed')
  assert.equal(await edit(page, 'Third'), '# Changed')
  const saved = await page.evaluate(() => window.saved)
  assert.deepEqual(saved.map((request) => request.body), ['# Changed', '# Changed', '# Changed'])
  assert.ok(saved.every((request) => !JSON.stringify(request).includes('private guidance')))
  console.log('PASS editing a template never writes agent instructions into its body')
  failed = 0
  await browser.close()
} catch (error) {
  console.error('FAIL', error.message)
} finally {
  vite.kill()
}
process.exit(failed)
