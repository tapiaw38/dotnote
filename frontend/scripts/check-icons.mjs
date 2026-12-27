import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))
const port = process.env.PORT ?? '5201'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_ICON_SHOTS ?? '/tmp/dotnote-ui-shell/icons'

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

const notebooks = [
  { id: 'w', name: 'Work', icon: 'lucide:rocket' },
  { id: 'h', name: 'Home', icon: '📚' },
  { id: 'u', name: 'Unknown', icon: 'lucide:not-an-icon' },
  { id: 'p', name: 'Prototype', icon: 'lucide:constructor' },
  { id: 'n', name: 'Plain' },
]

const stub = (books) => `
const read=(key,fallback)=>JSON.parse(sessionStorage.getItem(key)??'null')??fallback;
const db=read('db',${JSON.stringify({ notebooks: books, notes: books.map((book, index) => ({ id: `n-${book.id}`, notebookId: book.id, title: `In ${book.name}`, body: 'text', tags: [], status: 'Active', updatedAt: 100 - index })) })});
const persist=()=>sessionStorage.setItem('db',JSON.stringify(db));
const clone=(v)=>JSON.parse(JSON.stringify(v));
const api={
  LoadLibrary:()=>({data:clone(db)}),
  SearchNotes:(q)=>({data:clone(db.notes.filter(n=>!q.notebookId||n.notebookId===q.notebookId))}),
  SetNotebookIcon:(r)=>{const b=db.notebooks.find(b=>b.id===r.id);if(r.icon)b.icon=r.icon;else delete b.icon;persist()},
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
  console.log(`${ok ? 'PASS' : 'FAIL'} ${label}${!ok && detail ? ` — ${detail}` : ''}`)
}

const settle = (page) => page.waitForTimeout(400)

const stored = (page, id) =>
  page.evaluate(
    (id) =>
      JSON.parse(sessionStorage.getItem('db') ?? 'null')?.notebooks.find((book) => book.id === id)?.icon,
    id,
  )

const leaks = (page) =>
  page.evaluate(() => {
    const found = []
    if (document.body.innerText.includes('lucide:')) found.push('text')
    for (const element of document.body.querySelectorAll('*'))
      for (const name of ['title', 'aria-label', 'placeholder'])
        if (element.getAttribute(name)?.includes('lucide:')) found.push(`${name} ${element.tagName}`)
    for (const input of document.querySelectorAll('input'))
      if (input.value.includes('lucide:')) found.push(`value ${input.id}`)
    return found
  })

const glyph = (page, selector) =>
  page.evaluate((selector) => {
    const element = document.querySelector(selector)
    if (!element) return 'missing'
    const svg = element.querySelector('svg.lucide-icon')
    if (svg) return svg.dataset.lucide
    if (element.querySelector('.book-icon')) return element.querySelector('.book-icon').textContent
    return element.querySelector('[data-icon="notebook"]') ? 'folder' : 'none'
  }, selector)

async function open(page, state) {
  await page.evaluate(async (state) => {
    const store = (await import('/src/stores/modalStore.ts')).useModalStore()
    if (!state) {
      store.close()
      store.closeQuick()
    } else if (state.quick) store.openQuick()
    else store.open(state)
  }, state)
  await settle(page)
}

async function places(page, theme) {
  const book = (name) => `.book-select[aria-label="${name}"]`
  report((await glyph(page, book('Work'))) === 'rocket', `[${theme}] sidebar shows a Lucide icon`)
  report((await glyph(page, book('Home'))) === '📚', `[${theme}] sidebar keeps an emoji`)
  report((await glyph(page, book('Unknown'))) === 'folder' && (await glyph(page, book('Prototype'))) === 'folder',
    `[${theme}] an unknown icon shows the folder`)
  report((await stored(page, 'u')) === undefined, `[${theme}] an unknown icon is not rewritten`)
  report((await glyph(page, '[data-note="n-w"] .note-item-book')) === 'rocket', `[${theme}] the note card shows it`)

  await page.click('[data-note="n-w"]')
  await settle(page)
  const meta = await page.evaluate(() => {
    const trigger = document.querySelector('[aria-label="Note notebook"]')
    return {
      label: trigger.textContent.trim(),
      svgs: trigger.closest('label').querySelectorAll('svg.lucide-icon').length,
      folders: trigger.closest('label').querySelectorAll('[data-icon="notebook"]').length,
    }
  })
  report(meta.label === 'Work' && meta.svgs === 1 && meta.folders === 0, `[${theme}] the note header shows one icon and the name`, JSON.stringify(meta))
  await page.click('[aria-label="Note notebook"]')
  await settle(page)
  const options = await page.evaluate(() =>
    [...document.querySelectorAll('.dn-select-option')].map((option) => ({
      text: option.textContent.trim(),
      icon: option.querySelector('svg.lucide-icon')?.dataset.lucide ?? null,
    })),
  )
  report(options.some((o) => o.text === 'Work' && o.icon === 'rocket') && options.some((o) => o.text === '📚 Home'),
    `[${theme}] notebook menus show icons and emoji`, JSON.stringify(options))
  report((await leaks(page)).length === 0, `[${theme}] no raw value in the open menu`, await leaks(page))
  await page.screenshot({ path: `${shots}/menu-${theme}.png` })
  await page.keyboard.press('Escape')

  for (const [name, state] of [
    ['move note', { kind: 'moveTarget', target: 'note', id: 'n-w' }],
    ['move notebook', { kind: 'moveTarget', target: 'notebook', id: 'w' }],
    ['import', { kind: 'path', purpose: 'importFile', notebookId: 'w' }],
    ['default notebook', { kind: 'preferences' }],
    ['notebook menu', { kind: 'notebookContext', notebookId: 'w' }],
    ['unknown notebook menu', { kind: 'notebookContext', notebookId: 'u' }],
  ]) {
    await open(page, state)
    const found = await leaks(page)
    report(found.length === 0, `[${theme}] ${name} hides the raw value`, found)
    if (name === 'move note' || name === 'import')
      report((await glyph(page, 'dialog[open] [role="combobox"]')) === 'rocket', `[${theme}] ${name} shows the icon when closed`)
    await open(page, null)
  }

  await open(page, { quick: true })
  await page.fill('#quickQuery', '/')
  await settle(page)
  const palette = await page.evaluate(() =>
    [...document.querySelectorAll('.quick-result')].map((row) =>
      row.querySelector('svg.lucide-icon')?.dataset.lucide ?? row.querySelector('.book-icon')?.textContent ?? null,
    ),
  )
  report(palette.includes('rocket') && palette.includes('📚'), `[${theme}] the palette shows notebook icons`, JSON.stringify(palette))
  report((await leaks(page)).length === 0, `[${theme}] the palette hides the raw value`)
  await open(page, null)
}

const focused = (page) =>
  page.evaluate(() => document.activeElement?.getAttribute('aria-label') ?? '')

async function openPicker(page, book) {
  await open(page, { kind: 'notebookContext', notebookId: book })
  await page.click('#chooseNotebookIcon')
  await page.waitForSelector('.icon-grid [role="option"]')
}

async function picker(page, theme) {
  await openPicker(page, 'n')
  report((await focused(page)) === 'Search icons', `[${theme}] the picker starts in the search field`)
  const total = Number((await page.locator('dialog[open] [role="status"]').innerText()).match(/of (\d+)/)[1])
  report(total > 1500 && (await page.locator('.icon-grid [role="option"]').count()) === 200,
    `[${theme}] a large catalog renders one page at a time`, total)
  const unnamed = await page.locator('.icon-grid button:not([aria-label])').count()
  report(unnamed === 0, `[${theme}] every icon has an accessible name`)
  await page.locator('.icon-grid').evaluate((grid) => (grid.scrollTop = grid.scrollHeight))
  await settle(page)
  report((await page.locator('.icon-grid [role="option"]').count()) === 400, `[${theme}] scrolling shows more icons`)

  const slowest = await page.evaluate(async () => {
    const input = document.querySelector('#iconSearch')
    let worst = 0
    for (const value of ['a', 'ar', 'arr', '', 'r', 'ro', 'roc', 'rock', 'rocke', 'rocket']) {
      const start = performance.now()
      input.value = value
      input.dispatchEvent(new Event('input'))
      await new Promise((done) => requestAnimationFrame(() => setTimeout(done)))
      worst = Math.max(worst, performance.now() - start)
    }
    return Math.round(worst)
  })
  report(slowest < 200, `[${theme}] typing does not block`, `${slowest} ms`)
  console.log(`     slowest keystroke ${slowest} ms`)
  report((await page.locator('.icon-grid [role="option"]').first().getAttribute('aria-label')) === 'rocket',
    `[${theme}] the exact name comes first`)
  await page.fill('#iconSearch', 'home')
  report((await page.locator('.icon-grid [aria-label="house"]').count()) === 1, `[${theme}] former names are found`)
  await page.fill('#iconSearch', 'zzzz')
  report((await page.locator('dialog[open] [role="status"]').innerText()) === 'No icons found.', `[${theme}] an empty search says so`)

  await page.fill('#iconSearch', '')
  await page.keyboard.press('ArrowDown')
  await settle(page)
  const first = await focused(page)
  await page.keyboard.press('ArrowRight')
  await settle(page)
  const second = await focused(page)
  await page.keyboard.press('ArrowDown')
  await settle(page)
  const third = await focused(page)
  const columns = await page.evaluate(() => getComputedStyle(document.querySelector('.icon-grid')).gridTemplateColumns.split(' ').length)
  const names = await page.locator('.icon-grid [role="option"]').evaluateAll((items) => items.map((i) => i.getAttribute('aria-label')))
  report(first === names[0] && second === names[1] && third === names[1 + columns],
    `[${theme}] arrows move through the grid`, `${first} ${second} ${third} ${columns}`)
  await page.keyboard.press('ArrowUp')
  await page.keyboard.press('ArrowUp')
  await settle(page)
  report((await focused(page)) === 'Search icons', `[${theme}] arrow up returns to the search`)
  await page.screenshot({ path: `${shots}/picker-${theme}.png` })
  await page.keyboard.press('Escape')
  await settle(page)
  report((await page.locator('dialog[open]').count()) === 0 && (await stored(page, 'n')) === undefined,
    `[${theme}] Escape closes without changes`)

  await openPicker(page, 'n')
  await page.keyboard.press('ArrowDown')
  await page.keyboard.press('ArrowRight')
  await settle(page)
  const chosen = await focused(page)
  await page.keyboard.press('Enter')
  await settle(page)
  report((await stored(page, 'n')) === `lucide:${chosen}` && (await glyph(page, '.book-select[aria-label="Plain"]')) === chosen,
    `[${theme}] Enter applies the focused icon`, `${chosen} ${await stored(page, 'n')}`)

  await openPicker(page, 'n')
  await page.fill('#iconSearch', 'rocket')
  await page.keyboard.press('Enter')
  await settle(page)
  report((await stored(page, 'n')) === 'lucide:rocket', `[${theme}] Enter in the search applies the first match`)

  await page.reload()
  await page.waitForSelector('.book-select svg.lucide-icon')
  report((await glyph(page, '.book-select[aria-label="Plain"]')) === 'rocket', `[${theme}] the icon survives a restart`)

  await open(page, { kind: 'notebookContext', notebookId: 'n' })
  const set = page.locator('#setNotebookIcon')
  const remove = page.locator('#removeNotebookIcon')
  report((await page.inputValue('#notebookIcon')) === '', `[${theme}] the emoji field stays empty for a Lucide icon`)
  report((await set.isDisabled()) && (await remove.isVisible()) && (await stored(page, 'n')) === 'lucide:rocket',
    `[${theme}] an empty field cannot remove a Lucide icon`)
  await page.fill('#notebookIcon', '   ')
  report(await set.isDisabled(), `[${theme}] blank text does not enable setting an icon`)
  await page.fill('#notebookIcon', '🧪')
  await set.click()
  await settle(page)
  report((await stored(page, 'n')) === '🧪', `[${theme}] an emoji can still be typed`)
  await page.fill('#notebookIcon', '')
  report((await set.isDisabled()) && (await stored(page, 'n')) === '🧪', `[${theme}] clearing the field keeps the emoji`)
  await remove.click()
  await settle(page)
  report((await stored(page, 'n')) === undefined && (await remove.count()) === 0 &&
    (await glyph(page, '.book-select[aria-label="Plain"]')) === 'folder',
    `[${theme}] Remove icon restores the folder and then hides`)
  await open(page, null)

  await page.setViewportSize({ width: 380, height: 500 })
  await openPicker(page, 'n')
  const fits = await page.evaluate(() => {
    const dialog = document.querySelector('dialog[open]').getBoundingClientRect()
    const grid = document.querySelector('.icon-grid')
    return dialog.left >= 0 && dialog.right <= innerWidth && dialog.bottom <= innerHeight && grid.scrollWidth <= grid.clientWidth
  })
  report(fits, `[${theme}] the picker fits a narrow window`)
  await page.screenshot({ path: `${shots}/picker-narrow-${theme}.png` })
  await open(page, null)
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

async function profile(browser, theme, books) {
  const context = await browser.newContext({ viewport: { width: 1200, height: 800 }, colorScheme: theme })
  await context.addInitScript(stub(books))
  const page = await context.newPage()
  page.setDefaultTimeout(10000)
  const errors = []
  const requests = []
  page.on('pageerror', (error) => errors.push(error.message))
  page.on('request', (request) => requests.push(request.url()))
  await page.goto(url)
  await page.waitForSelector('.cm-content')
  await settle(page)
  return { context, page, errors, requests }
}

const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], { stdio: 'ignore' })
process.on('exit', () => vite.kill())
let failed = 1
try {
  await waitForServer()
  mkdirSync(shots, { recursive: true })
  const browser = await chromium.launch({ executablePath: chromePath() })
  const loaded = (requests) => requests.some((request) => request.includes('lucideData'))

  const plain = await profile(browser, 'light', notebooks.filter((book) => !book.icon?.startsWith('lucide:')))
  report(!loaded(plain.requests), 'icon data is not loaded while no notebook needs it')
  await openPicker(plain.page, 'n')
  report(loaded(plain.requests), 'opening the picker loads the icon data')
  await plain.context.close()

  for (const theme of ['light', 'dark']) {
    const { context, page, errors, requests } = await profile(browser, theme, notebooks)
    await page.waitForSelector('.book-select svg.lucide-icon')
    await places(page, theme)
    await picker(page, theme)
    report(requests.every((request) => request.startsWith(url) || request.startsWith('data:')),
      `[${theme}] no request leaves the app`, requests.filter((r) => !r.startsWith(url) && !r.startsWith('data:')).join(' '))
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
