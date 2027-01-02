import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { createServer } from 'node:net'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const vite = fileURLToPath(
  new URL('../../node_modules/vite/bin/vite.js', import.meta.url),
)
const chrome = process.env.CHROME || '/usr/bin/google-chrome-stable'
const stub = `
window.calls=[]; window.listeners={}; window.fail='';
window.syncStatus={phase:'off',reason:'',lastSyncedAt:null,pending:0,conflicts:0,skipped:0,compressImages:true};
window.items=[{entityId:'a'.repeat(64),revision:1,sizeBytes:1024,since:1,attachmentId:'b'.repeat(64)+'.png',noteTitle:'A very long note title for a photo'}, {entityId:'c'.repeat(64),revision:2,sizeBytes:2048,since:2,attachmentId:'',noteTitle:''}];
window.emitStatus=(patch)=>{Object.assign(window.syncStatus,patch);for(const f of window.listeners['sync:status']??[])f({...window.syncStatus})};
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
 if(api==='CloudSyncAPI'){
  window.calls.push([m,args]); if(window.fail===m)throw Error('test failure');
  if(m==='GetSyncStatus')return {data:{...window.syncStatus}};
  if(m==='StartSyncSetup')return {data:{mode:'new',recoveryCode:'ABCD-EFGH-JKMP-QRST'}};
  if(m==='SetSyncImageCompression'){window.syncStatus.compressImages=args[0];return {data:{}}}
  if(m==='ListUnusedImages')return {data:{count:window.items.length,bytes:window.items.reduce((s,x)=>s+x.sizeBytes,0),items:window.items}};
  if(m==='DeleteUnusedImages'){window.items=[];return {data:{deleted:2,skipped:0,freedBytes:3072}}}
  return {data:{}};
 }
 if(m==='Session')return {data:{signedIn:true,user:{id:'u',email:'a@b',name:'A'},coreUrl:''}};
 if(m==='LoadLibrary')return {data:{notes:[],notebooks:[],templates:[]}};
 if(['SearchNotes','ListTemplates','ListNotebookTemplates','Status'].includes(m))return {data:[]};
 if(m==='GetWorkspaceSettings')return {data:{shortcuts:{}}};
 if(m==='GetOnboarding')return {data:{hidden:true,completed:[]}};
 if(m==='GetUIState')return {data:{}};
 return {data:null};
}})})});
window.runtime=new Proxy({},{get:(_,m)=>m==='EventsOnMultiple'?(n,f)=>{(window.listeners[n]??=[]).push(f);return ()=>{}}:()=>{}});
`

async function freePort() {
  const server = createServer()
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  const port = server.address().port
  await new Promise((resolve) => server.close(resolve))
  return port
}

async function run(mode, sizes) {
  const port = await freePort()
  const url = `http://127.0.0.1:${port}/`
  const processVite = spawn(
    process.execPath,
    [
      vite,
      '--host',
      '127.0.0.1',
      '--port',
      String(port),
      '--strictPort',
      ...(mode === 'mobile' ? ['--mode', 'mobile'] : []),
    ],
    { stdio: 'ignore' },
  )
  let browser
  try {
    for (let i = 0; i < 80; i++) {
      try {
        if ((await fetch(url)).ok) break
      } catch {}
      await new Promise((resolve) => setTimeout(resolve, 100))
    }
    browser = await chromium.launch({
      executablePath: chrome,
      headless: true,
      args: ['--no-sandbox'],
    })
    for (const width of sizes) {
      for (const theme of ['light', 'dark']) {
        const page = await browser.newPage({
          viewport: { width, height: 800 },
          colorScheme: theme,
          hasTouch: mode === 'mobile',
        })
        const failures = []
        page.on('pageerror', (error) => failures.push(error.message))
        await page.addInitScript(stub)
        await page.route('**/media/**', (route) =>
          route.fulfill({
            status: 200,
            contentType: 'image/png',
            body: Buffer.from(
              'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+/aV8AAAAASUVORK5CYII=',
              'base64',
            ),
          }),
        )
        await page.goto(url)
        await page.evaluate(async () => {
          document.documentElement.dataset.theme = 'dark'
          const { useModalStore } = await import('/src/stores/modalStore.ts')
          useModalStore().open({ kind: 'preferences', tab: 'sync' })
        })
        await page.evaluate((value) => {
          document.documentElement.dataset.theme = value
        }, theme)
        const prefs = page.locator('#settingsDialog')
        if (mode === 'mobile') {
          await prefs.getByRole('button', { name: /Dotnote Cloud/ }).click()
        } else {
          await prefs
            .getByRole('button', { name: 'Turn on', exact: true })
            .click()
        }
        const check = prefs.getByRole('checkbox', {
          name: 'Compress images before uploading',
        })
        await check.waitFor()
        assert.equal(await check.isChecked(), true)
        await check.uncheck()
        assert.equal(
          await page.evaluate(
            () =>
              window.calls
                .filter(([m]) => m === 'SetSyncImageCompression')
                .at(-1)[1][0],
          ),
          false,
        )
        await prefs.getByRole('button', { name: 'Cancel', exact: true }).click()
        await page.evaluate(() => {
          window.fail = 'ListUnusedImages'
          window.emitStatus({ phase: 'idle', compressImages: false })
        })
        await prefs.getByRole('heading', { name: 'Unused images' }).waitFor()
        await page.evaluate((value) => {
          document.documentElement.dataset.theme = value
        }, theme)
        assert.equal(
          await page.evaluate(() => document.documentElement.dataset.theme),
          theme,
        )
        assert.equal(await check.isChecked(), false)
        await prefs
          .getByText('Could not load unused images. Try again.')
          .waitFor()
        await page.evaluate(() => {
          window.fail = ''
        })
        await prefs
          .getByRole('button', { name: 'Refresh', exact: true })
          .click()
        await prefs.getByText('A very long note title for a photo').waitFor()
        await prefs.getByText('Not on this device').waitFor()
        assert.equal(await prefs.locator('.unused-item img').count(), 1)
        await prefs.getByText('3.0 KB', { exact: false }).first().waitFor()
        await page.evaluate(() => {
          window.fail = 'SetSyncImageCompression'
        })
        await check.click()
        await prefs
          .getByText('Could not update image compression. Try again.')
          .waitFor()
        assert.equal(await check.isChecked(), false)
        await page.evaluate(() => {
          window.fail = ''
        })
        await check.check()
        assert.equal(
          await page.evaluate(
            () =>
              window.calls
                .filter(([m]) => m === 'SetSyncImageCompression')
                .at(-1)[1][0],
          ),
          true,
        )
        const over = await prefs.evaluate((el) => ({
          scroll: el.scrollWidth,
          client: el.clientWidth,
        }))
        assert.ok(
          over.scroll <= over.client + 1,
          JSON.stringify({ mode, width, theme, over }),
        )
        await prefs
          .getByRole('button', { name: 'Delete unused images' })
          .click()
        const dialog = page.locator('#workspaceDialog')
        await dialog.getByText(/This permanently deletes 2 images/).waitFor()
        const bounds = await dialog.evaluate((el) => ({
          left: el.getBoundingClientRect().left,
          right: el.getBoundingClientRect().right,
          width: innerWidth,
          scroll: el.scrollWidth,
          client: el.clientWidth,
        }))
        assert.ok(
          bounds.left >= -1 &&
            bounds.right <= bounds.width + 1 &&
            bounds.scroll <= bounds.client + 1,
          JSON.stringify(bounds),
        )
        await page.evaluate(() => {
          window.fail = 'DeleteUnusedImages'
        })
        await dialog.getByRole('button', { name: 'Delete images' }).click()
        await dialog
          .getByText('Could not delete unused images. Try again.')
          .waitFor()
        await page.evaluate(() => {
          window.fail = ''
        })
        await dialog.getByRole('button', { name: 'Delete images' }).click()
        await prefs.getByText('No unused images found.').waitFor()
        const payload = await page.evaluate(
          () =>
            window.calls
              .filter(([m]) => m === 'DeleteUnusedImages')
              .at(-1)[1][0],
        )
        assert.deepEqual(
          payload.map(({ revision }) => revision),
          [1, 2],
        )
        await page.evaluate(() => {
          window.items = [
            {
              entityId: 'd'.repeat(64),
              revision: 3,
              sizeBytes: 10,
              since: 1,
              attachmentId: '',
              noteTitle: 'Only note',
            },
          ]
        })
        await prefs
          .getByRole('button', { name: 'Refresh', exact: true })
          .click()
        await prefs.getByText('1 image · 10 B').waitFor()
        await prefs
          .getByRole('button', { name: 'Delete unused images' })
          .click()
        await dialog
          .getByText(/This permanently deletes 1 image \(10 B\)/)
          .waitFor()
        await dialog
          .getByRole('button', { name: 'Cancel', exact: true })
          .click()
        assert.deepEqual(failures, [])
        await page.close()
        console.log(
          `PASS ${mode} ${width}px ${theme}: components, composable, failure and deletion`,
        )
      }
    }
  } finally {
    await browser?.close()
    processVite.kill()
  }
}

await run('desktop', [320, 768, 1280])
await run('mobile', [320, 390])
