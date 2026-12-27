import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const port = process.env.PORT ?? '5199'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_WORKSPACE_SHOTS ?? '/tmp/dotnote-ui-shell/workspace'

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

const note = (id, notebookId, title, extra = {}) => ({
  id, notebookId, title, body: `${title} shared text`, tags: [], status: 'Active', updatedAt: 1000, ...extra,
})

const in1 = '00000000-0000-4000-8000-000000000001'
const out1 = '00000000-0000-4000-8000-000000000002'

const library = {
  notebooks: [
    { id: 'w', name: 'Work' },
    { id: 't', name: 'Travel planner', parentId: 'w' },
    { id: 'j', name: 'Japan', parentId: 't' },
    { id: 'h', name: 'Home' },
    { id: 'g', name: 'Garden', parentId: 'h' },
  ],
  notes: [
    note(in1, 't', 'Itinerary', { tags: ['bug', 'trip'], pinned: true, updatedAt: 9000 }),
    note('in2', 'j', 'Kyoto', { tags: ['bug'], status: 'On hold', agentUnread: true, updatedAt: 8000 }),
    note('in3', 'j', 'Osaka', { updatedAt: 7000 }),
    ...[1, 2, 3, 4, 5].map((n) => note(n === 1 ? out1 : `out${n}`, 'h', `Outside ${n}`, { tags: ['bug'] })),
    note('solo', 'w', 'Parent note', { tags: ['elsewhere'], pinned: true, agentUnread: true, status: 'On hold' }),
    note('loose', undefined, 'Unfiled note'),
  ],
}

const stub = `
const read=(key,fallback)=>JSON.parse(sessionStorage.getItem(key)??'null')??fallback;
const db=read('db',${JSON.stringify(library)});
const ui=read('ui',{});
const persist=()=>{sessionStorage.setItem('db',JSON.stringify(db));sessionStorage.setItem('ui',JSON.stringify(ui))};
window.calls=[];
const clone=(v)=>JSON.parse(JSON.stringify(v));
const subtree=(id)=>{const ids=new Set([id]);for(let n=0;n<db.notebooks.length;n++)for(const b of db.notebooks)if(ids.has(b.parentId))ids.add(b.id);return ids};
const find=(id)=>db.notes.find(n=>n.id===id);
const search=(q)=>{
  const ids=q.notebookId?subtree(q.notebookId):null;
  const words=(q.search??'').split(/\\s+/).filter(Boolean);
  return db.notes.filter(n=>!n.deletedAt
    &&(!ids||ids.has(n.notebookId))
    &&(!q.tag||n.tags.includes(q.tag))
    &&(!q.status||n.status===q.status)
    &&(!q.pinnedOnly||n.pinned)
    &&words.every(w=>w==='is:unread'?n.agentUnread:(n.title+' '+n.body).toLowerCase().includes(w.toLowerCase())))
};
const change=(id,patch)=>{const n=find(id);Object.assign(n,patch);persist();return {data:clone(n)}};
const api={
  LoadLibrary:()=>({data:clone(db)}),
  SearchNotes:(q)=>({data:clone(search(q))}),
  GetUIState:()=>({data:clone(ui)}),
  UpdateUIState:(r)=>{Object.assign(ui,r.patch);persist()},
  SetCaptureNotebook:(r)=>{window.capture=r.notebookId??null},
  CreateNote:(r)=>{const n={...clone(r),tags:r.tags??[]};db.notes.unshift(n);persist();return {data:clone(n)}},
  CreateNoteFromTemplate:(r)=>{const n={id:'made'+db.notes.length,notebookId:r.notebookId,title:'From template',body:'',tags:r.tags,status:r.status,updatedAt:Date.now()};db.notes.unshift(n);persist();return {data:clone(n)}},
  AddNotebook:(r)=>{db.notebooks.push(clone(r));persist()},
  DeleteNotebook:(r)=>{const ids=subtree(r.id);db.notebooks=db.notebooks.filter(b=>!ids.has(b.id));for(const n of db.notes)if(ids.has(n.notebookId))delete n.notebookId;persist()},
  CreateNotebookFromTemplate:()=>{const b={id:'starter',name:'Starter'};db.notebooks.push(b);persist();return {data:clone(b)}},
  MoveNotebook:(r)=>{const b=db.notebooks.find(b=>b.id===r.id);if(r.parentId)b.parentId=r.parentId;else delete b.parentId;persist()},
  MoveNote:(r)=>change(r.id,{notebookId:r.notebookId}),
  SetNoteTags:(r)=>change(r.id,{tags:r.tags}),
  TrashNote:(r)=>change(r.id,{deletedAt:Date.now()}),
  MarkNoteAgentUnread:(r)=>change(r.id,{agentUnread:r.unread}),
  SaveNoteEdit:(r)=>{window.calls.push(['SaveNoteEdit',r.edit.body]);return {data:{note:change(r.id,{title:r.edit.title,body:r.edit.body}).data}}},
  RenderNote:()=>({data:'<p><a href="dotnote:${out1}">Elsewhere</a> <a href="dotnote:${in1}">Here</a></p>'}),
  GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,shortcuts:{}}}),
  ListTemplates:()=>({data:[{id:'c1',title:'Built-in',body:'x',category:'Cat'}]}),
  ListNotebookTemplates:()=>({data:[]}),
  IndexStatus:()=>({data:''}),
  GetOnboarding:()=>({data:{hidden:true,completed:[]}}),
  Status:()=>({data:[]}),
};
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(api[m]) return api[m](...a);
  if(m==='Get'||m==='Load'||m==='State') return {};
  return null}})})});
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
`

const results = []
function report(ok, label, detail = '') {
  results.push(Boolean(ok))
  console.log(`${ok ? 'PASS' : 'FAIL'} ${label}${!ok && detail ? ` — ${detail}` : ''}`)
}

const settle = (page) => page.waitForTimeout(500)

const state = (page) =>
  page.evaluate(() => {
    const text = (selector) => document.querySelector(selector)?.textContent.trim() ?? null
    const counts = (selector) =>
      [...document.querySelectorAll(selector)].map((row) =>
        row.textContent.replace(/\s+/g, ' ').trim(),
      )
    return {
      books: [...document.querySelectorAll('.book-select')].map((b) => b.getAttribute('aria-label')),
      tags: counts('#tags button'),
      statuses: counts('#statuses button'),
      all: text('#allCount'),
      unread: text('#unreadCount'),
      notes: [...document.querySelectorAll('#noteList [data-note]')].map((n) => n.dataset.note),
      paths: counts('#noteList .note-item-book'),
      leave: Boolean(document.querySelector('#leaveWorkspace')),
      capture: window.capture,
      saved: JSON.parse(sessionStorage.getItem('ui') ?? '{}'),
    }
  })

async function run(page, action, ...args) {
  await page.evaluate(
    async ([action, args]) => {
      const lib = await import('/src/composables/useLibrary.ts')
      const list = await import('/src/composables/useNoteList.ts')
      const commands = await import('/src/composables/useCommands.ts')
      const all = {
        ...lib.useLibrary(),
        ...list.useNoteList(),
        ...commands.useCommands(),
      }
      await all[action](...args)
    },
    [action, args],
  )
  await settle(page)
}

const list = (page, name) =>
  page.evaluate(async (name) => {
    const list = await import('/src/composables/useNoteList.ts')
    const value = list.useNoteList()[name].value
    return Array.isArray(value) ? [...value] : value
  }, name)

async function enter(page, book = 'Travel planner') {
  await page.locator('.book-select', { hasText: book }).click({ button: 'right' })
  await page.click('#toggleWorkspace')
  await settle(page)
}

const same = (a, b) => JSON.stringify([...a].sort()) === JSON.stringify([...b].sort())
const inside = [in1, 'in2', 'in3']

async function scoping(page, theme) {
  const before = await state(page)
  report(before.books.length === 5 && before.all === '10' && !before.leave,
    `[${theme}] a profile without a workspace shows the whole library`, JSON.stringify(before))

  await run(page, 'toggleCollapsed', 'h')
  await run(page, 'showNotebook', 'h')
  await enter(page)
  const got = await state(page)
  await page.screenshot({ path: `${shots}/workspace-${theme}.png` })
  report(same(got.books, ['Travel planner', 'Japan']), `[${theme}] the tree shows only the workspace`, got.books)
  report(got.tags.length === 2 && /bug\D*2$/.test(got.tags[0]) && /trip\D*1$/.test(got.tags[1]),
    `[${theme}] tags and their counts are scoped`, JSON.stringify(got.tags))
  report(got.statuses.join('|').match(/Active\D*2.*On hold\D*1/), `[${theme}] status counts are scoped`, got.statuses.join('|'))
  report(got.all === '3' && got.unread === '1', `[${theme}] all and unread counts are scoped`, `${got.all} ${got.unread}`)
  report(same(got.notes, inside), `[${theme}] the list is scoped`, got.notes)
  report(got.paths.every((path) => path.startsWith('Travel planner')), `[${theme}] paths start at the workspace`, got.paths.join('|'))
  report(got.capture === 't' && got.saved.workspaceId === 't', `[${theme}] capture and the saved state follow the workspace`, `${got.capture} ${got.saved.workspaceId}`)

  await page.locator('#tags button', { hasText: 'bug' }).click()
  await settle(page)
  report(same((await state(page)).notes, [in1, 'in2']), `[${theme}] a tag lists only workspace notes`)
  await page.locator('#tags button', { hasText: 'bug' }).click()
  await page.fill('#search', 'shared')
  await settle(page)
  report(same((await state(page)).notes, inside), `[${theme}] search stays in the workspace`)
  await page.fill('#search', '')
  await settle(page)
  await run(page, 'showPinned')
  report(same((await state(page)).notes, [in1]), `[${theme}] pinned notes are scoped`)
  await run(page, 'showPinned')
  await run(page, 'showUnread')
  report((await state(page)).notes.every((id) => inside.includes(id)), `[${theme}] the unread view is scoped`)
  await run(page, 'showAllNotes')

  await run(page, 'setTags', in1, ['trip'])
  report((await state(page)).tags.some((t) => /^\D*bug\D*1$/.test(t)), `[${theme}] editing tags updates scoped counts`)
  await run(page, 'moveNote', 'in3', 'h')
  let after = await state(page)
  report(after.leave && after.all === '2' && same(after.notes, [in1, 'in2']),
    `[${theme}] moving a note out updates counts and keeps the workspace`, JSON.stringify(after))
  await run(page, 'moveNote', 'in3', 'j')
  await run(page, 'selectNoteById', 'in3')
  await run(page, 'trashSelected')
  after = await state(page)
  report(after.all === '2' && after.leave, `[${theme}] deleting a note updates counts`, after.all)

  await page.click('#leaveWorkspace')
  await settle(page)
  const left = await state(page)
  report(!left.leave && left.books.length === 4 && same(await list(page, 'collapsed'), ['h']) && left.capture !== 't',
    `[${theme}] leaving shows the library with the same folded notebooks`, JSON.stringify(left.books))
}

async function destinations(page, theme) {
  await enter(page)
  const created = () => page.evaluate(() => JSON.parse(sessionStorage.getItem('db')).notes[0])
  await page.keyboard.press('Control+n')
  await settle(page)
  report((await created()).notebookId === 't', `[${theme}] a new note is created in the workspace`)
  await run(page, 'createNote', { id: 'c1', title: 'Built-in', body: 'x', custom: false })
  report((await created()).notebookId === 't', `[${theme}] a template note is created in the workspace`)
  await run(page, 'createLinkedNote', 'Linked')
  report((await created()).notebookId === 't', `[${theme}] a linked note is created in the workspace`)

  await run(page, 'run', 'importMarkdown')
  const destination = await page.locator('dialog[open] [role="combobox"]').first().innerText()
  report(destination.includes('Travel planner'), `[${theme}] import defaults to the workspace`, destination)
  await page.keyboard.press('Escape')
  await settle(page)

  await page.click('#newNotebook')
  await page.fill('#bookDialogName', 'Plans')
  await page.locator('dialog[open] button.primary').click()
  await settle(page)
  const book = await page.evaluate(() => JSON.parse(sessionStorage.getItem('db')).notebooks.at(-1))
  report(book.parentId === 't' && (await state(page)).leave, `[${theme}] a new notebook is nested in the workspace`, JSON.stringify(book))
  await run(page, 'createNotebookFromTemplate', 'any')
  const starter = await page.evaluate(() => JSON.parse(sessionStorage.getItem('db')).notebooks.at(-1))
  report(starter.parentId === 't' && (await state(page)).leave, `[${theme}] a starter notebook is nested in the workspace`, JSON.stringify(starter))
  await run(page, 'deleteNotebook', 'starter')
  await run(page, 'showAllNotes')
}

async function outside(page, theme) {
  await run(page, 'openNote', 'in2')
  report((await state(page)).leave, `[${theme}] opening a note inside keeps the workspace`)

  await page.click('.view-switch button[aria-label="Preview"]')
  await settle(page)
  await page.locator('#preview a', { hasText: /^Here$/ }).click()
  await settle(page)
  report((await state(page)).leave && (await list(page, 'noteId')) === in1, `[${theme}] a link to a note inside keeps the workspace`)
  await page.locator('#preview a', { hasText: 'Elsewhere' }).click()
  await settle(page)
  report(!(await state(page)).leave && (await list(page, 'noteId')) === out1, `[${theme}] a link outside leaves the workspace`)
  await page.click('.view-switch button[aria-label="Edit"]')

  await run(page, 'openNote', 'in2')
  await enter(page)
  await run(page, 'stepNote', -1)
  report(!(await state(page)).leave && (await list(page, 'noteId')) === out1, `[${theme}] back to a note outside leaves the workspace`, await list(page, 'noteId'))

  await enter(page)
  await run(page, 'openNote', 'in2')
  await run(page, 'openNote', in1)
  await run(page, 'stepNote', -1)
  report((await state(page)).leave && (await list(page, 'noteId')) === 'in2', `[${theme}] back to a note inside keeps the workspace`)
  await run(page, 'stepNote', 1)
  report((await state(page)).leave && (await list(page, 'noteId')) === in1, `[${theme}] forward to a note inside keeps the workspace`)

  await run(page, 'run', 'quick')
  await page.fill('#quickQuery', 'Outside 2')
  await page.keyboard.press('Enter')
  await settle(page)
  report(!(await state(page)).leave && (await list(page, 'noteId')) === 'out2', `[${theme}] the palette reaches a note outside and leaves`)
  await enter(page)
  await run(page, 'openTag', 'elsewhere')
  report(!(await state(page)).leave, `[${theme}] a tag used only outside leaves the workspace`)
  await run(page, 'showAllNotes')
}

async function commands(page, theme) {
  const palette = async (query) => {
    await run(page, 'run', 'quick')
    await page.fill('#quickQuery', `>${query}`)
    const labels = await page.locator('#quickResults .quick-label').allInnerTexts()
    await page.keyboard.press('Escape')
    await settle(page)
    return labels
  }
  report(!(await palette('leave workspace')).includes('Leave workspace'), `[${theme}] leaving is not offered outside a workspace`)
  await run(page, 'run', 'openWorkspace')
  report(!(await state(page)).leave, `[${theme}] opening a workspace needs a selected notebook`)
  await run(page, 'showNotebook', 't')
  await run(page, 'run', 'openWorkspace')
  report((await state(page)).leave, `[${theme}] a command opens the selected notebook as workspace`)
  report((await palette('leave workspace')).includes('Leave workspace'), `[${theme}] the palette offers leaving`)
  await run(page, 'run', 'leaveWorkspace')
  report(!(await state(page)).leave, `[${theme}] a command leaves the workspace`)
  await run(page, 'showAllNotes')
}

async function remembered(page, theme) {
  await enter(page)
  await run(page, 'selectNoteById', 'in2')
  await page.click('.cm-content')
  await page.keyboard.press('Control+End')
  await page.keyboard.type(' unsaved')
  await page.click('#leaveWorkspace')
  await settle(page)
  const saved = await page.evaluate(() => window.calls.map((call) => call[1]))
  report(saved.some((body) => body.endsWith(' unsaved')), `[${theme}] leaving keeps unsaved text`)

  await enter(page)
  await page.reload()
  await page.waitForSelector('#leaveWorkspace')
  await settle(page)
  report(same((await state(page)).books, ['Travel planner', 'Japan', 'Plans']), `[${theme}] the workspace survives a restart`)

  await run(page, 'moveNotebook', 't', 'h')
  report((await state(page)).leave && (await list(page, 'workspaceId')) === 't', `[${theme}] moving the workspace notebook keeps it open`)
  await run(page, 'deleteNotebook', 'h')
  let got = await state(page)
  report(!got.leave && got.books.length === 1 && got.saved.workspaceId === null,
    `[${theme}] deleting an ancestor returns to the library`, JSON.stringify(got.books))

  await enter(page, 'Work')
  await run(page, 'deleteNotebook', 'w')
  got = await state(page)
  report(!got.leave && got.notes.length > 0, `[${theme}] deleting the workspace notebook returns to the library`)

  await page.evaluate(() => {
    const ui = JSON.parse(sessionStorage.getItem('ui'))
    sessionStorage.setItem('ui', JSON.stringify({ ...ui, workspaceId: 'gone', notebookId: 'gone' }))
  })
  await page.reload()
  await page.waitForSelector('#noteList [data-note]')
  await settle(page)
  got = await state(page)
  report(!got.leave && (await page.locator('.notice-toast, .app .error').count()) === 0,
    `[${theme}] a missing saved workspace is ignored`, JSON.stringify(got))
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

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], { stdio: 'ignore' })
process.on('exit', () => vite.kill())
let failed = 1
try {
  await waitForServer()
  mkdirSync(shots, { recursive: true })
  const browser = await chromium.launch({ executablePath: chromePath() })
  for (const theme of ['light', 'dark']) {
    const context = await browser.newContext({ viewport: { width: 1200, height: 800 }, colorScheme: theme })
    await context.addInitScript(stub)
    const page = await context.newPage()
    page.setDefaultTimeout(5000)
    const errors = []
    page.on('pageerror', (error) => errors.push(error.message))
    await page.goto(url)
    await page.waitForSelector('.cm-content')
    await settle(page)
    await scoping(page, theme)
    await destinations(page, theme)
    await outside(page, theme)
    await commands(page, theme)
    await remembered(page, theme)
    report(errors.length === 0, `[${theme}] no page errors`, errors.slice(0, 3).join('; '))
    await context.close()
  }
  await browser.close()
  failed = results.filter((ok) => !ok).length
  console.log(`\n${results.length - failed}/${results.length} checks passed; screenshots in ${shots}`)
} catch (error) {
  console.error(error)
} finally {
  vite.kill()
}
process.exit(failed ? 1 : 0)
