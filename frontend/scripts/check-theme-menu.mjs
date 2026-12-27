import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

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
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async()=>{
  if(m==='LoadLibrary') return {data:{notebooks:[],notes:[{id:'n',title:'Note',body:'text',tags:[],status:'Active',updatedAt:1}],templates:[]}};
  if(m==='SearchNotes') return {data:[{id:'n'}]};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:14,shortcuts:{}}};
  if(m==='GetOnboarding') return {data:{hidden:true,completed:[]}};
  if(m==='GetUIState') return {data:{noteId:'n'}};
  if(['ListTemplates','ListNotebookTemplates','Status'].includes(m)) return {data:[]};
  return {data:''}}})})});
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
`

const server = await createServer({ server: { host: '127.0.0.1', port: Number(process.env.PORT ?? 5205) }, logLevel: 'error' })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath: chromePath() })
  const surface = { light: 'rgb(255, 255, 255)', dark: 'rgb(47, 47, 47)' }
  for (const system of ['light', 'dark']) {
    const page = await browser.newPage({ colorScheme: system })
    await page.addInitScript(stub)
    await page.goto(server.resolvedUrls.local[0])
    await page.getByRole('button', { name: 'Note tools' }).click()
    const menu = page.locator('.dn-action-root .dn-action-menu')
    await menu.waitFor()
    const background = () => menu.evaluate((element) => getComputedStyle(element).backgroundColor)
    const choose = (theme) =>
      page.evaluate(async (theme) => (await import('/src/composables/useTheme.ts')).useTheme().setTheme(theme), theme)
    assert.equal(await background(), surface[system], `no choice on a ${system} system`)
    for (const theme of ['light', 'dark']) {
      await choose(theme)
      assert.equal(await background(), surface[theme], `${theme} chosen on a ${system} system`)
    }
    await choose('system')
    assert.equal(await background(), surface[system], `follow a ${system} system again`)
    await page.close()
  }
  console.log('PASS the note menu follows the chosen theme and the system')
} finally {
  await browser?.close()
  await server.close()
}
