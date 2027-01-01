import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const port = process.env.PORT ?? '5204'
const url = `http://localhost:${port}/`
const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const root = join(homedir(), '.cache/ms-playwright')
const chrome = process.env.CHROME ?? (existsSync(root) ? readdirSync(root).filter((x) => /^chromium-\d+$/.test(x)).sort().reverse().map((x) => join(root, x, 'chrome-linux64/chrome')).find(existsSync) : undefined)
const stub = `
window.listeners={}; window.calls=[]; window.signedIn=true; window.setupMode='new';
window.syncStatus={phase:'off',reason:'',lastSyncedAt:null,pending:0,conflicts:0,skipped:0};
window.emitStatus=(patch)=>{Object.assign(window.syncStatus,patch); for(const fn of window.listeners['sync:status']??[]) fn({...window.syncStatus})};
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
 if(api==='CloudSyncAPI'){
  window.calls.push([m,args]);
  if(window.failMethod===m) throw JSON.stringify({code:'sync:test',message:'Backend says network unavailable.'});
  if(m==='GetSyncStatus') return {data:{...window.syncStatus}};
  if(m==='StartSyncSetup') return {data:{mode:window.setupMode,recoveryCode:'ABCD-EFGH-JKMP-QRST'}};
  if(m==='ShowSyncRecoveryCode') return {data:{recoveryCode:'ABCD-EFGH-JKMP-QRST'}};
  if(m==='JoinSync'&&args[0].code==='bad') throw Error('invalid');
  if(['ConfirmSyncSetup','JoinSync','ResumeSync'].includes(m)) window.emitStatus({phase:'idle'});
  if(['DisableSync','DeleteCloudCopy'].includes(m)) window.emitStatus({phase:'off'});
  return {};
 }
 if(m==='Session') return {data:{signedIn:window.signedIn,user:{id:'u',email:'a@b',name:'A'},coreUrl:''}};
 if(m==='Account') return {data:{signedIn:true,entitlements:[],user:{id:'u',name:'A',email:'a@b'}}};
 if(['LoadLibrary'].includes(m)) return {data:{notes:[],notebooks:[],templates:[]}};
 if(['SearchNotes','ListTemplates','ListNotebookTemplates','Status'].includes(m)) return {data:[]};
 if(m==='GetWorkspaceSettings') return {data:{shortcuts:{}}};
 if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
 if(m==='GetUIState') return {data:{}};
 return {data:null};
}})})});
window.runtime=new Proxy({},{get:(_,m)=> m==='EventsOnMultiple' ? (name,fn)=>{(window.listeners[name]??=[]).push(fn);return ()=>{window.listeners[name]=window.listeners[name].filter(x=>x!==fn)}} : m==='ClipboardSetText' ? async(value)=>{window.clip=value} : ()=>{}});
`

async function waitServer() {
  for (let i = 0; i < 80; i++) {
    try { if ((await fetch(url)).ok) return } catch {}
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  throw new Error('Vite did not start')
}

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], { stdio: 'ignore' })
try {
  await waitServer()
  const browser = await chromium.launch({ executablePath: chrome })
  const page = await browser.newPage()
  await page.addInitScript(stub)
  await page.goto(url)
  await page.locator('#openSettings').click()
  const dialog = page.locator('#settingsDialog')
  await dialog.getByRole('button', { name: 'Sync', exact: true }).click()
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).waitFor()
  assert.equal(await page.locator('.sync-indicator').count(), 0)
  await page.evaluate(() => { window.failMethod = 'StartSyncSetup' })
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).click()
  await dialog.getByText('Backend says network unavailable.').waitFor()
  await page.evaluate(() => { window.failMethod = '' })
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).click()
  await dialog.getByText('ABCD-EFGH-JKMP-QRST').waitFor()
  await dialog.getByRole('button', { name: 'Copy', exact: true }).click()
  assert.equal(await page.evaluate(() => window.clip), 'ABCD-EFGH-JKMP-QRST')
  await dialog.getByRole('button', { name: 'Hide code' }).click()
  assert.equal(await dialog.getByText('ABCD-EFGH-JKMP-QRST').count(), 0)
  await dialog.getByLabel('Last group of the recovery code').fill('QRST')
  await page.evaluate(() => { window.failMethod = 'ConfirmSyncSetup' })
  await dialog.getByRole('button', { name: 'Confirm and turn on' }).click()
  await dialog.getByText('Backend says network unavailable.').waitFor()
  await page.evaluate(() => { window.failMethod = '' })
  await dialog.getByRole('button', { name: 'Confirm and turn on' }).click()
  await dialog.getByText('Status: Waiting for first sync').waitFor()
  assert.equal(await dialog.getByText(/notes saved as/).count(), 0)
  await page.evaluate(() => window.emitStatus({pending: 2, conflicts: 1, skipped: 3}))
  await dialog.getByText('Status: Changes waiting').waitFor()
  await dialog.getByText('2 changes waiting.').waitFor()
  await dialog.getByText('1 note saved as “(conflicted copy)”.').waitFor()
  await dialog.getByText('3 items skipped.').waitFor()
  await page.evaluate(() => window.emitStatus({pending: 0, conflicts: 0, skipped: 0}))
  assert.equal(await page.locator('.sync-indicator').count(), 1)
  await page.evaluate(() => { window.dispatchEvent(new Event('focus')); window.dispatchEvent(new Event('focus')) })
  await page.waitForTimeout(100)
  assert.equal(await page.evaluate(() => window.calls.filter(([m]) => m === 'SyncNow').length), 1)
  const reasons = {
    session: ['Sign in to continue syncing.', 'Open Profile'],
    plan: ['Your plan does not include Cloud Sync.', 'Open Profile'],
    free_ended: ['Your Cloud Sync trial has ended.', 'Open Profile'],
    quota: ['Cloud storage is full.', 'Open Profile'],
    key: ['The recovery key is unavailable or incorrect.', 'Enter recovery code'],
    format: ['This library needs a newer version of Dotnote.', null],
    library_missing: ['The cloud copy is missing.', 'Turn off'],
    library_changed: ['The cloud library changed.', 'Turn off'],
    account_changed: ['This library belongs to a different account.', 'Open Profile'],
    keyring: ['The system keyring is unavailable.', 'Try again'],
    content: ['Some cloud content could not be read.', null],
    unknown: ['Sync could not continue.', 'Try again'],
  }
  for (const [reason, [message, action]] of Object.entries(reasons)) {
    await page.evaluate((reason) => window.emitStatus({phase:'paused',reason}), reason)
    await dialog.getByText('Status: Paused').waitFor()
    assert.ok(await dialog.getByText(message, { exact: false }).count(), reason)
    if (action) assert.equal(await dialog.getByRole('button', { name: action, exact: true }).count(), 1, reason)
  }
  await page.evaluate(() => window.emitStatus({phase:'retrying',reason:''}))
  await dialog.getByText('Status: Waiting to retry').waitFor()
  await page.evaluate(() => window.emitStatus({phase:'syncing'}))
  await dialog.getByText('Status: Syncing').waitFor()
  await page.evaluate(() => window.emitStatus({phase:'idle'}))
  await dialog.getByRole('button', { name: 'Show recovery code' }).click()
  await dialog.getByText('ABCD-EFGH-JKMP-QRST').waitFor()
  assert.equal(await page.evaluate(() => JSON.stringify(localStorage).includes('ABCD-EFGH-JKMP-QRST') || location.href.includes('ABCD')), false)
  await dialog.locator('#closeSettings').click()
  await page.locator('#openSettings').click()
  await dialog.getByRole('button', { name: 'Sync', exact: true }).click()
  await dialog.getByRole('button', { name: 'Show recovery code' }).waitFor()
  assert.equal(await dialog.getByText('ABCD-EFGH-JKMP-QRST').count(), 0)
  await dialog.getByRole('button', { name: 'Delete cloud copy' }).click()
  assert.equal(await dialog.getByRole('button', { name: 'Delete permanently' }).isDisabled(), true)
  await dialog.getByLabel('Type DELETE').fill('DELETE')
  await page.evaluate(() => { window.failMethod = 'DeleteCloudCopy' })
  await dialog.getByRole('button', { name: 'Delete permanently' }).click()
  await dialog.getByText('Backend says network unavailable.').waitFor()
  await page.evaluate(() => { window.failMethod = '' })
  await dialog.getByRole('button', { name: 'Delete permanently' }).click()
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).waitFor()
  await page.evaluate(() => {window.setupMode='join'})
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).click()
  await dialog.getByLabel('Recovery code', { exact: true }).fill('bad')
  await page.evaluate(() => { window.failMethod = 'JoinSync' })
  await dialog.getByRole('button', { name: 'Join', exact: true }).click()
  await dialog.getByText('Backend says network unavailable.').waitFor()
  await page.evaluate(() => { window.failMethod = '' })
  await dialog.getByRole('button', { name: 'Join', exact: true }).click()
  await dialog.getByText(/recovery code is invalid/).waitFor()
  await dialog.getByRole('button', { name: 'Cancel', exact: true }).click()
  await page.evaluate(() => {window.setupMode='resume'})
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).click()
  await dialog.getByRole('button', { name: 'Resume', exact: true }).click()
  await dialog.getByText('Status: Waiting for first sync').waitFor()
  await dialog.getByRole('button', { name: 'Turn off', exact: true }).click()
  await dialog.getByRole('button', { name: 'Turn on', exact: true }).waitFor()
  await dialog.locator('#closeSettings').click()
  await page.evaluate(() => {window.signedIn=false})
  await page.locator('#openSettings').click()
  await dialog.getByRole('button', { name: 'Sync', exact: true }).click()
  await dialog.getByRole('button', { name: 'Open Profile' }).waitFor()
  await dialog.getByRole('button', { name: 'Open Profile' }).click()
  await dialog.getByRole('button', { name: 'Sign in', exact: true }).waitFor()
  console.log('PASS cloud sync states, actions, code lifecycle and focus throttle')
  await browser.close()
} finally {
  vite.kill()
}
