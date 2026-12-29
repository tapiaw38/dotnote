import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync, readFileSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const corpus = JSON.parse(readFileSync(new URL('../../testdata/task-progress.json', import.meta.url), 'utf8'))
const port = process.env.PORT ?? '5202'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_LIST_SHOTS ?? '/tmp/dotnote-ui-shell/notes-list'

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

const target = 'aaaaaaaa-1111-4222-8333-444455556666'
const note = (id, title, body, extra = {}) => ({
  id, notebookId: 'w', title, body, tags: [], status: 'Active', updatedAt: 1000, ...extra,
})
const library = {
  notebooks: [{ id: 'w', name: 'Work' }, { id: 't', name: 'Travel', parentId: 'w' }, { id: 'h', name: 'Home' }],
  notes: [
    note(target, 'Plan route', '- [x] one\n- [x] two\n- [ ] three\n- [ ] four\n- [ ] five\n', { updatedAt: 9000 }),
    note('far', 'Long note', `${'filler words here. '.repeat(200)}\nthen debounce appears`, { updatedAt: 8000, tags: ['work', 'two', 'three'], published: { gistId: 'g', url: 'u', updatedAt: 1 } }),
    note('html', 'Markup', 'a <b>ruta</b> <img src=x onerror=window.pwned=1> here', { updatedAt: 7000 }),
    note('uni', 'İstanbul ﬁn ＡＢＣ 😀 route', 'İİİ then 😀 ﬁnal ｒｏｕｔｅ and cafe\u0301 ΟΔΟΣ done', { updatedAt: 6000 }),
    note('linker', 'Linker', `intro\nsee [Plan](dotnote:${target}) here`, { notebookId: 'h', updatedAt: 5000 }),
    note('none', 'No tasks', 'plan without boxes', { updatedAt: 4000 }),
    ...Array.from({ length: 200 }, (_, i) => note(`x${i}`, `Filler ${i}`, '- [ ] task', { updatedAt: 100 - i / 10 })),
  ],
}

const stub = `
const db=${JSON.stringify(library)};
window.queries=0;window.moves=[];window.backlinkRequests=[];window.delays={};
const clone=(v)=>JSON.parse(JSON.stringify(v));
const wait=(ms)=>new Promise(r=>setTimeout(r,ms));
const fold=(s)=>s.normalize('NFKC').toLowerCase();
const terms=(q)=>(q.match(/-?(?:[a-z]+:)?(?:"[^"]*"|\\S+)/gi)??[]).filter(t=>!t.startsWith('-')).flatMap(t=>{const m=/^(?:([a-z]+):)?"?([^"]*)"?$/i.exec(t);const field=m[1]??'';return field===''||field==='title'?[{field,value:fold(m[2])}]:[]});
const backlinks=(id)=>db.notes.filter(n=>!n.deletedAt&&n.id!==id&&n.body.includes('dotnote:'+id)).map(n=>({noteId:n.id,title:n.title,notebookId:n.notebookId,lines:[{line:n.body.split('\\n').findIndex(l=>l.includes('dotnote:'+id))+1,text:n.body.split('\\n').find(l=>l.includes('dotnote:'+id))}]}));
const api={
  LoadLibrary:()=>({data:clone(db)}),
  SearchNotes:async(q)=>{const t=terms(q.search??'');const ids=q.notebookId?new Set([q.notebookId,...db.notebooks.filter(b=>b.parentId===q.notebookId).map(b=>b.id)]):null;
    const data=db.notes.filter(n=>!n.deletedAt&&(!ids||ids.has(n.notebookId))&&t.every(x=>fold(x.field==='title'?n.title:n.title+' '+n.body).includes(x.value)));
    await wait(window.delays[q.search]??0);return {data:clone(data),terms:t}},
  ListBacklinks:async(r)=>{window.backlinkRequests.push(r.noteId);const data=backlinks(r.noteId);await wait(window.delays[r.noteId]??0);return {data}},
  SaveNoteEdit:(r)=>{const n=db.notes.find(n=>n.id===r.id);Object.assign(n,r.edit);return {data:{note:clone(n)}}},
  SetNoteTags:(r)=>{const n=db.notes.find(n=>n.id===r.id);n.tags=r.tags;return {data:clone(n)}},
  MoveNote:(r)=>{const w=JSON.parse(JSON.stringify(r));window.moves.push(w);const n=db.notes.find(n=>n.id===w.id);n.notebookId=w.notebookId??null;return {data:clone(n)}},
  TrashNote:(r)=>{const n=db.notes.find(n=>n.id===r.id);n.deletedAt=Date.now();return {data:clone(n)}},
  RestoreNote:(r)=>{const n=db.notes.find(n=>n.id===r.id);delete n.deletedAt;return {data:clone(n)}},
  GetUIState:()=>({data:{}}),
  GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,shortcuts:{}}}),
  ListTemplates:()=>({data:[]}),ListNotebookTemplates:()=>({data:[]}),IndexStatus:()=>({data:''}),
  GetOnboarding:()=>({data:{hidden:true,completed:[]}}),Status:()=>({data:[]}),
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
  console.log(`${ok ? 'PASS' : 'FAIL'} ${label}${!ok && detail !== '' ? ` — ${JSON.stringify(detail)}` : ''}`)
}
const settle = (page, ms = 700) => page.waitForTimeout(ms)

const card = (page, id) =>
  page.evaluate((id) => {
    const element = document.querySelector(`#noteList [data-note="${id}"]`)
    if (!element) return null
    const marks = (selector) => [...element.querySelectorAll(`${selector} mark`)].map((m) => m.textContent)
    return {
      progress: element.querySelector('.note-progress')?.textContent ?? null,
      title: element.querySelector('.note-item-title').textContent,
      titleMarks: marks('.note-item-title'),
      excerpt: element.querySelector('.note-excerpt').textContent,
      excerptMarks: marks('.note-excerpt'),
      elements: element.querySelector('.note-excerpt').querySelectorAll('*:not(mark)').length,
      height: element.getBoundingClientRect().height,
    }
  }, id)

async function search(page, text) {
  await page.fill('#search', text)
  await settle(page)
}

async function utilities(page) {
  const got = await page.evaluate(async (corpus) => {
    const { taskProgress } = await import('/src/utils/taskProgress.ts')
    return corpus.flatMap(({ name, source, done, total }) => {
      const found = taskProgress(source) ?? { done: 0, total: 0 }
      return found.done === done && found.total === total ? [] : [`${name}: ${found.done}/${found.total}`]
    })
  }, corpus)
  report(got.length === 0, `task progress agrees with the preview on ${corpus.length} cases`, got)

  const marks = await page.evaluate(async () => {
    const { highlight, matchExcerpt } = await import('/src/utils/searchHighlight.ts')
    const hits = (text, needle) => highlight(text, [needle]).filter((p) => p.hit).map((p) => p.text)
    const whole = (text, needle) => highlight(text, [needle]).map((p) => p.text).join('') === text
    const cases = [
      ['İstanbul', 'i̇stanbul', ['İstanbul']],
      ['İİ route', 'route', ['route']],
      ['the ﬁnal word', 'final', ['ﬁnal']],
      ['the ﬁnal word', 'i', ['ﬁ']],
      ['ＡＢＣ then abc', 'abc', ['ＡＢＣ', 'abc']],
      ['😀😀 party 😀', 'party', ['party']],
      ['a 👩‍👩‍👧 b', 'b', ['b']],
      ['un cafe\u0301 solo', 'café', ['cafe\u0301']],
      ['ΟΔΟΣ', 'οδος', ['ΟΔΟΣ']],
      ['abababa', 'aba', ['aba', 'aba']],
      ['nothing', '', []],
    ]
    const failed = cases.filter(([text, needle, want]) => JSON.stringify(hits(text, needle)) !== JSON.stringify(want) || !whole(text, needle))
      .map(([text, needle]) => [text, needle, hits(text, needle)])
    const excerpt = matchExcerpt(`${'😀'.repeat(100)}needle`, ['needle'])
    if (!excerpt || /^…?[\udc00-\udfff]/.test(excerpt[0].text)) failed.push(['surrogate cut'])
    if (matchExcerpt('only title', ['zzz']) !== null) failed.push(['no match'])
    return failed
  })
  report(marks.length === 0, 'highlights keep the original positions when folding changes lengths', marks)
}

async function cards(page, theme) {
  const height = async (id) => (await card(page, id)).height
  report((await card(page, target)).progress === '2 of 5' && (await card(page, 'none')).progress === null,
    `[${theme}] progress shows only for notes with tasks`, await card(page, target))
  report((await height(target)) === 106 && (await height('far')) === 106 && (await height('none')) === 106,
    `[${theme}] cards stay 106px with progress, tags and Published`, [await height(target), await height('far'), await height('none')])
  await page.click(`[data-note="${target}"]`)
  await page.click('.cm-content')
  await page.keyboard.press('Control+End')
  await page.keyboard.type('- [x] six')
  await settle(page)
  report((await card(page, target)).progress === '3 of 6', `[${theme}] editing updates the progress`, (await card(page, target)).progress)
  await page.keyboard.press('Control+z')
  await settle(page)

  const outside = await page.evaluate(() => document.querySelector('[data-note="x199"] .note-progress'))
  report(outside === null, `[${theme}] cards out of view are not measured`)
  await page.locator('#noteList').evaluate((list) => (list.scrollTop = list.scrollHeight))
  await settle(page)
  report((await card(page, 'x199')).progress === '0 of 1', `[${theme}] scrolling measures the cards that appear`, await card(page, 'x199'))
  await page.locator('#noteList').evaluate((list) => (list.scrollTop = 0))

  await search(page, 'debounce')
  let got = await card(page, 'far')
  report(got.excerptMarks.join() === 'debounce' && got.excerpt.startsWith('…') && got.height === 106,
    `[${theme}] the excerpt shows a distant match`, got)
  await search(page, 'title:plan -borrador tag:work route')
  got = await card(page, target)
  report(got.titleMarks.join() === 'Plan,route' && got.excerptMarks.length === 0,
    `[${theme}] qualified terms mark only where they apply`, got)
  await search(page, 'ruta')
  got = await card(page, 'html')
  report(got.excerpt.includes('<b>ruta</b>') && got.excerptMarks.join() === 'ruta' && got.elements === 0 &&
    !(await page.evaluate(() => window.pwned)), `[${theme}] markup stays text`, got)
  await search(page, 'route')
  got = await card(page, 'uni')
  report(got.titleMarks.join() === 'route' && got.excerptMarks.join() === 'ｒｏｕｔｅ' && got.title === 'İstanbul ﬁn ＡＢＣ 😀 route',
    `[${theme}] unicode titles and excerpts keep their text`, got)
  await page.screenshot({ path: `${shots}/search-${theme}.png` })

  await page.evaluate(() => (window.delays.de = 1500))
  await page.fill('#search', 'de')
  await page.waitForTimeout(300)
  await search(page, 'ruta')
  await page.waitForTimeout(1500)
  got = await card(page, 'html')
  report(got.excerptMarks.join() === 'ruta' && (await page.locator('#noteList mark', { hasText: /^de$/i }).count()) === 0,
    `[${theme}] a late search response leaves no highlight`, got)
  await search(page, '')
  report((await page.locator('#noteList mark').count()) === 0, `[${theme}] clearing the search removes highlights`)
}

const counter = (page) => page.evaluate(() => document.querySelector('#backlinkCount')?.textContent.trim() ?? null)
const run = (page, id) =>
  page.evaluate(async (id) => (await import('/src/composables/useCommands.ts')).useCommands().run(id), id)
const list = (page, action, ...args) =>
  page.evaluate(async ([action, args]) => {
    const notes = (await import('/src/composables/useNoteList.ts')).useNoteList()
    const library = (await import('/src/composables/useLibrary.ts')).useLibrary()
    const all = { ...library, ...notes }
    await all[action](...args)
  }, [action, args])

async function backlinks(page, theme) {
  await list(page, 'openNote', target)
  await settle(page)
  report((await counter(page)) === '1 backlink', `[${theme}] the header counts backlinks`, await counter(page))
  await list(page, 'openNote', 'none')
  await settle(page)
  report((await counter(page)) === null, `[${theme}] nothing is shown without backlinks`)
  await run(page, 'backlinks')
  await settle(page)
  report((await page.locator('dialog[open]').innerText()).includes('No notes link to this one.'),
    `[${theme}] the command says there are no links`)
  await page.keyboard.press('Escape')

  await page.evaluate((id) => (window.delays[id] = 1200), target)
  await list(page, 'openNote', target)
  await page.waitForTimeout(500)
  await list(page, 'openNote', 'html')
  await page.waitForTimeout(1500)
  report((await counter(page)) === null, `[${theme}] a late answer for another note is discarded`, await counter(page))
  await page.evaluate((id) => delete window.delays[id], target)

  await list(page, 'openNote', target)
  await settle(page)
  const before = await page.evaluate(() => window.backlinkRequests.length)
  await page.click('.cm-content')
  await page.keyboard.type('abcdef', { delay: 20 })
  report((await page.evaluate(() => window.backlinkRequests.length)) === before, `[${theme}] typing does not query backlinks`)
  await page.keyboard.press('Control+z')
  await settle(page, 1200)

  await list(page, 'openNote', 'linker')
  await settle(page)
  await run(page, 'trashNote')
  await list(page, 'openNote', target)
  await settle(page)
  report((await counter(page)) === null, `[${theme}] a trashed note stops counting`, await counter(page))
  await list(page, 'restoreNote', 'linker')
  await list(page, 'openNote', target)
  await settle(page)
  report((await counter(page)) === '1 backlink', `[${theme}] restoring it counts again`, await counter(page))

  await page.click('#backlinkCount')
  await page.waitForSelector('.backlink')
  const row = await page.locator('.backlink').innerText()
  report(row.includes('Linker') && row.includes('Home') && row.includes('Line 2 · see [Plan]'),
    `[${theme}] the list shows title, path and line`, row)
  await page.screenshot({ path: `${shots}/backlinks-${theme}.png` })
  await page.locator('.backlink button').click()
  await settle(page)
  report((await page.inputValue('#title')) === 'Linker' && (await page.locator('dialog[open]').count()) === 0,
    `[${theme}] choosing a backlink opens it`)

  await list(page, 'enterWorkspace', 'w')
  await list(page, 'openNote', target)
  await settle(page)
  await page.click('#backlinkCount')
  await page.locator('.backlink button').click()
  await settle(page)
  report((await page.locator('#leaveWorkspace').count()) === 0 && (await page.inputValue('#title')) === 'Linker',
    `[${theme}] a backlink outside the workspace leaves it`)

  await list(page, 'openNote', target)
  await page.evaluate(async () => {
    const settings = (await import('/src/composables/useEditorSettings.ts')).useEditorSettings()
    settings.settings.value.statusBars = false
  })
  await settle(page)
  report(!(await page.locator('.editor-foot').isVisible()) && (await page.locator('#backlinkCount').isVisible()),
    `[${theme}] the header keeps the count with the footer hidden`)
  await run(page, 'quick')
  await page.fill('#quickQuery', '>backlinks')
  await page.keyboard.press('Enter')
  await page.waitForSelector('.backlink')
  report(true, `[${theme}] the palette command opens the list`)
  await page.keyboard.press('Escape')
}

const layout = (page) =>
  page.evaluate(() => {
    const box = (selector) => {
      const rect = document.querySelector(selector)?.getBoundingClientRect()
      return rect ? [rect.x, rect.y, rect.width, rect.height].map(Math.round).join() : null
    }
    return {
      others: ['#title', '[aria-label="Note notebook"]', '[aria-label="Note status"]', '.tags-row'].map(box).join(' | '),
      writing: box('.writing-area'),
      count: box('#backlinkCount'),
      word: document.querySelector('#backlinkCount span')?.offsetParent != null,
      fits: (document.querySelector('#backlinkCount')?.getBoundingClientRect().right ?? 0) <= document.querySelector('.editor-pane').getBoundingClientRect().right,
    }
  })

async function editorMove(page, theme) {
  const pick = async (name) => {
    await page.locator('[aria-label="Note notebook"]').click()
    await page.locator('[role="option"]', { hasText: name }).first().click()
    await settle(page)
  }
  const seen = () =>
    page.evaluate(() => ({
      title: document.querySelector('#title')?.value,
      select: document.querySelector('[aria-label="Note notebook"]')?.textContent?.trim(),
      listed: [...document.querySelectorAll('#noteList [data-note]')].map((element) => element.dataset.note),
      moves: window.moves.splice(0),
    }))
  await page.locator('.book-row', { hasText: 'Work' }).first().click()
  await settle(page)
  await page.locator(`#noteList [data-note="${target}"]`).click()
  await settle(page)
  await pick('Unfiled')
  const unfiled = await seen()
  report(
    unfiled.title === 'Plan route' && unfiled.select === 'Unfiled' && !unfiled.listed.includes(target) &&
      unfiled.moves.length === 1 && unfiled.moves[0].id === target && unfiled.moves[0].notebookId == null,
    `[${theme}] moving the open note to Unfiled keeps it open`,
    unfiled,
  )
  await pick('Home')
  const home = await seen()
  report(
    home.title === 'Plan route' && home.select === 'Home' &&
      home.moves.length === 1 && home.moves[0].id === target && home.moves[0].notebookId === 'h',
    `[${theme}] the next notebook change moves the same note, not the next one in the list`,
    home,
  )
  await pick('Work')
  await seen()
}

async function header(page, theme) {
  await list(page, 'openNote', target)
  await settle(page)
  report((await page.locator('.properties > #backlinkCount').count()) === 1, `[${theme}] the count sits with the note properties`)
  for (const width of [1200, 900, 720, 600]) {
    await page.setViewportSize({ width, height: 800 })
    await settle(page, 300)
    const shown = await layout(page)
    await page.evaluate(() => (document.querySelector('#backlinkCount').style.display = 'none'))
    const hidden = await layout(page)
    await page.evaluate(() => (document.querySelector('#backlinkCount').style.display = ''))
    report(shown.others === hidden.others && shown.writing === hidden.writing && shown.fits,
      `[${theme}] at ${width}px the count moves nothing else`, { shown, hidden })
    if (width === 600) report(!shown.word, `[${theme}] a narrow pane shows only the number`)
  }
  await page.screenshot({ path: `${shots}/header-narrow-${theme}.png` })
  await list(page, 'setTags', target, ['planning', 'travel', 'weekend'])
  await settle(page)
  for (const width of [1200, 900, 720, 600]) {
    await page.setViewportSize({ width, height: 800 })
    await settle(page, 300)
    const shown = await layout(page)
    await page.evaluate(() => (document.querySelector('#backlinkCount').style.display = 'none'))
    const hidden = await layout(page)
    await page.evaluate(() => (document.querySelector('#backlinkCount').style.display = ''))
    console.log(`     [${theme}] ${width}px with tags: others ${shown.others === hidden.others ? 'still' : 'moved'}, writing area ${shown.writing === hidden.writing ? 'still' : `${hidden.writing} -> ${shown.writing}`}`)
    report(shown.others === hidden.others && shown.fits, `[${theme}] at ${width}px with tags the properties stay put`, { shown, hidden })
  }
  await list(page, 'setTags', target, [])
  await page.setViewportSize({ width: 1200, height: 800 })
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
    page.setDefaultTimeout(8000)
    const errors = []
    page.on('pageerror', (error) => errors.push(error.message))
    await page.goto(url)
    await page.waitForSelector('.cm-content')
    await settle(page)
    if (theme === 'light') await utilities(page)
    await cards(page, theme)
    await backlinks(page, theme)
    await header(page, theme)
    await editorMove(page, theme)
    report(errors.length === 0, `[${theme}] no page errors`, errors.slice(0, 3))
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
