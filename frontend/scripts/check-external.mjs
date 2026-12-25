// External writes (agents, HTTP API, folder sync) against the open editor.
import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))

const port = process.env.PORT ?? '5199'
const url = `http://localhost:${port}/`

function chromePath() {
  if (process.env.CHROME) return process.env.CHROME
  const root = join(homedir(), '.cache/ms-playwright')
  if (!existsSync(root)) return undefined
  const found = readdirSync(root)
    .filter((name) => /^chromium-\d+$/.test(name))
    .sort()
    .reverse()
    .map((name) => join(root, name, 'chrome-linux64/chrome'))
    .find(existsSync)
  return found
}

// The merge itself is covered by the Go tests; this fake repeats its rule.
const stub = `
const note={id:'n1',notebookId:'b1',title:'Shared',body:'base',tags:[],status:'Active',updatedAt:1};
const db=window.db={notebooks:[{id:'b1',name:'Work'}],notes:[note]};
const listeners=window.listeners={};
window.hold=null;
const clone=(v)=>JSON.parse(JSON.stringify(v));
const save=async(id,base,edit)=>{
  if(window.hold) await window.hold;
  const n=db.notes.find(x=>x.id===id), next={title:n.title,body:n.body};
  for(const f of ['title','body']){
    if(edit[f]===base[f]||edit[f]===next[f]) continue;
    if(base[f]!==next[f]){
      const copy={...clone(n),id:'copy'+db.notes.length,title:edit.title+' (conflicted copy)',body:edit.body};
      db.notes.unshift(copy);
      return {note:clone(n),copy:clone(copy)};
    }
    next[f]=edit[f];
  }
  Object.assign(n,next);
  return {note:clone(n)};
};
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if(m==='SaveNoteEdit') return {data:await save(a[0].id,a[0].base,a[0].edit)};
  if(m==='Status') return {data:window.bindings??[]};
  if(m==='RecreateFile'||m==='SkipNote'){ (window.calls??=[]).push([m,a[0].notebookId,a[0].noteId]); return {data:window.bindings=[]}; }
  if(m==='LoadLibrary') return {data:clone(db)};
  if(m==='SearchNotes') return {data:clone(db.notes)};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,shortcuts:{}}};
  if(m==='Get'||m==='Load'||m==='State') return {};
  if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null}})})});
window.runtime=new Proxy({},{get:(_,m)=>(name,fn)=>{
  if(m==='EventsOnMultiple') (listeners[name]??=[]).push(fn);
  return ()=>{};
}});
`

const open = async (page) => {
  await page.goto(url)
  await page.waitForSelector('.cm-content')
  await page.waitForTimeout(300)
  await page.click('.cm-content')
  await page.keyboard.press('Control+End')
}
const external = (page, patch, announce = true) =>
  page.evaluate(
    ([patch, announce]) => {
      Object.assign(
        window.db.notes.find((n) => n.id === 'n1'),
        patch,
      )
      if (announce) for (const fn of window.listeners['library:changed']) fn()
    },
    [patch, announce],
  )
const read = (page) =>
  page.evaluate(() => ({
    editor: [...document.querySelectorAll('.cm-line')]
      .map((line) => line.textContent)
      .join('\n'),
    title: document.querySelector('#title').value,
    notes: window.db.notes.map((n) => [n.title, n.body]),
  }))
const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)

const cases = {
  'switching notes before the save delay keeps the text': async (page) => {
    await external(page, {}, false)
    await page.evaluate(() => {
      window.db.notes.push({ ...window.db.notes[0], id: 'n2', title: 'Other', body: 'two' })
      for (const fn of window.listeners['library:changed']) fn()
    })
    await page.waitForSelector('.note-item >> text=Other')
    await page.click('.cm-content')
    await page.keyboard.press('Control+End')
    await page.keyboard.type(' quick')
    await page.click('.note-item >> text=Other')
    await page.waitForTimeout(900)
    const got = await read(page)
    return [got.editor === 'two', same(got.notes, [['Shared', 'base quick'], ['Other', 'two']])]
  },
  'no local changes: the open note reloads': async (page) => {
    await external(page, { title: 'Renamed', body: 'agent' })
    await page.waitForTimeout(700)
    const got = await read(page)
    await page.keyboard.press('Control+End')
    await page.keyboard.type('!')
    await page.waitForTimeout(900)
    return [
      got.editor === 'agent' && got.title === 'Renamed',
      same((await read(page)).notes, [['Renamed', 'agent!']]),
    ]
  },
  'unsaved text: both versions are kept': async (page) => {
    await page.keyboard.type(' mine')
    await external(page, { body: 'agent' })
    await page.waitForTimeout(900)
    const got = await read(page)
    const warned = await page.locator('.notice-warning').textContent()
    await page.locator('.note-item').first().click({ button: 'right' })
    await page.getByRole('button', { name: 'Copy ID' }).click()
    await page.locator('.notice-toast.notice-success').waitFor()
    const together = await page.locator('.notice-warning').count()
    await page.waitForTimeout(4300)
    const remaining = [
      await page.locator('.notice-toast').count(),
      await page.locator('.notice-warning').count(),
    ]
    await page.getByRole('button', { name: 'Dismiss warning' }).click()
    const dismissed = await page.locator('.notice-warning').count()
    await page.click('.cm-content')
    await page.keyboard.press('Control+End')
    await page.keyboard.type('!')
    await page.waitForTimeout(900)
    return [
      got.editor === 'base mine' && got.title === 'Shared (conflicted copy)',
      warned.includes('Shared (conflicted copy)'),
      together === 1 && same(remaining, [0, 1]) && dismissed === 0,
      same((await read(page)).notes, [
        ['Shared (conflicted copy)', 'base mine!'],
        ['Shared', 'agent'],
      ]),
    ]
  },
  'write missed by the event: the save still does not overwrite': async (
    page,
  ) => {
    await external(page, { body: 'agent' }, false)
    await page.keyboard.type(' mine')
    await page.waitForTimeout(900)
    return [
      same((await read(page)).notes, [
        ['Shared (conflicted copy)', 'base mine'],
        ['Shared', 'agent'],
      ]),
    ]
  },
  'typing while the conflicting save is in flight stays in the copy': async (
    page,
  ) => {
    await page.evaluate(() => {
      window.hold = new Promise((r) => (window.release = r))
    })
    await external(page, { body: 'agent' }, false)
    await page.keyboard.type(' one')
    await page.waitForTimeout(600)
    await page.keyboard.type(' two')
    await page.evaluate(() => {
      window.hold = null
      window.release()
    })
    await page.waitForTimeout(1000)
    const got = await read(page)
    return [
      got.editor === 'base one two',
      same(got.notes, [
        ['Shared (conflicted copy)', 'base one two'],
        ['Shared', 'agent'],
      ]),
    ]
  },
  'a title edit keeps an external body': async (page) => {
    await external(page, { body: 'agent' }, false)
    await page.fill('#title', 'Mine')
    await page.waitForTimeout(900)
    const got = await read(page)
    return [got.editor === 'agent', same(got.notes, [['Mine', 'agent']])]
  },
  'a missing file is announced on the note with its two actions': async (
    page,
  ) => {
    const results = []
    for (const [button, method] of [
      ['.note-recreate-file', 'RecreateFile'],
      ['.note-skip-sync', 'SkipNote'],
    ]) {
      await page.evaluate(() => {
        window.bindings = [
          {
            notebookId: 'b1',
            folder: '/f',
            state: 'active',
            files: { 'Shared.md': { noteId: 'n1', hash: 'h', missing: true } },
          },
        ]
        for (const fn of window.listeners['folder-sync:state']) fn()
      })
      const notice = page.locator('.note-file-missing')
      await notice.waitFor({ timeout: 2000 })
      results.push((await notice.textContent()).includes('Shared.md'))
      await page.click(button)
      await notice.waitFor({ state: 'detached', timeout: 2000 })
      const call = await page.evaluate(() => window.calls.at(-1))
      results.push(same(call, [method, 'b1', 'n1']))
    }
    return results
  },
}

async function waitForServer() {
  for (let i = 0; i < 80; i++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {}
    await new Promise((r) => setTimeout(r, 250))
  }
  throw new Error('vite did not start')
}

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], {
  stdio: 'ignore',
})
let failed = 1
try {
  await waitForServer()
  const browser = await chromium.launch({ executablePath: chromePath() })
  failed = 0
  for (const [name, run] of Object.entries(cases)) {
    const page = await browser.newPage()
    await page.addInitScript(stub)
    let results
    try {
      await open(page)
      results = await run(page)
    } catch (error) {
      console.error(error.message)
      results = [false]
    }
    const ok = results.every(Boolean)
    if (!ok) failed++
    console.log(`${ok ? 'PASS' : 'FAIL'} ${name}`, ok ? '' : results)
    if (!ok) console.log(await read(page).catch(() => null))
    await page.close()
  }
  await browser.close()
} catch (error) {
  console.error(error)
} finally {
  vite.kill()
}
process.exit(failed ? 1 : 0)
