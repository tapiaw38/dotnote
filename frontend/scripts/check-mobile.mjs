import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const port = process.env.PORT ?? '5206'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_MOBILE_SHOTS
const viteBin = fileURLToPath(
  new URL('../node_modules/vite/bin/vite.js', import.meta.url),
)
const cache = join(homedir(), '.cache/ms-playwright')
const executablePath =
  process.env.CHROME ??
  (existsSync(cache)
    ? readdirSync(cache)
        .filter((n) => /^chromium-\d+$/.test(n))
        .sort()
        .reverse()
        .map((n) => join(cache, n, 'chrome-linux64/chrome'))
        .find(existsSync)
    : undefined)

const hour = 3600000
const note = (id, title, body, extra = {}) => ({
  id,
  notebookId: 'w',
  title,
  body,
  tags: [],
  status: 'Active',
  createdAt: Date.now() - 90 * hour,
  ...extra,
  updatedAt: Date.now() - (extra.age ?? 1) * hour,
})
const library = {
  notebooks: [
    { id: 'w', name: 'Dotnote app', icon: 'lucide:rocket' },
    { id: 's', name: 'Sync engine', parentId: 'w', icon: 'lucide:refresh-cw' },
    { id: 'h', name: 'Home', icon: 'lucide:house' },
    { id: 'r', name: 'Reading list', icon: 'lucide:book-open' },
  ],
  notes: [
    note(
      'n1',
      'Ship the Android app',
      '## Before release\n\n- [x] Link the Go core\n- [x] Keystore secrets\n- [ ] Try it on a real phone\n\n> [!NOTE]\n> Sync stays **end-to-end** encrypted.\n\n```go\nfunc Open(dir string) (*Core, error)\n```\n\nSee [docs](https://example.com) and ~~old plan~~.',
      { pinned: true, tags: ['mobile', 'release'], age: 0.2 },
    ),
    note(
      'n2',
      'Conflict copies',
      'When two devices edit the same line, both versions are kept. The second one is saved as a conflicted copy.',
      { notebookId: 's', status: 'On hold', tags: ['sync'], age: 5 },
    ),
    note('n3', 'Groceries', '- [x] Coffee\n- [ ] Yerba mate\n- [ ] Lemons', {
      notebookId: 'h',
      status: 'Completed',
      age: 30,
    }),
    note(
      'n4',
      'A very long title that does not fit on one line of a small phone screen',
      'Short body',
      { notebookId: 'r', status: 'Dropped', tags: ['books', 'later'], age: 80 },
    ),
    ...Array.from({ length: 30 }, (_, i) =>
      note(`x${i}`, `Note ${i}`, `Body ${i}`, { age: 100 + i }),
    ),
  ],
}
const stub = `
const db=${JSON.stringify(library)}; const clone=(v)=>JSON.parse(JSON.stringify(v));
window.calls=[]; window.listeners={}; window.syncStatus={phase:'idle',reason:'',lastSyncedAt:Date.now()-60000,pending:0,conflicts:0,skipped:0};
const find=(r)=>db.notes.find(n=>n.id===(r.noteId??r.id));
const api={
 LoadLibrary:()=>{if(sessionStorage.failLoad)throw new Error('closed');return {data:clone({...db,templates:[]})}},
 SearchNotes:(q)=>({data:clone(db.notes.filter(n=>!n.deletedAt&&(!q.notebookId||n.notebookId===q.notebookId)&&(!q.pinnedOnly||n.pinned)&&(!q.status||n.status===q.status)&&(!q.tag||n.tags.includes(q.tag))&&(!q.search||(n.title+n.body).toLowerCase().includes(q.search.toLowerCase())))),terms:q.search?[{field:'',value:q.search.toLowerCase()}]:[]}),
 CreateNote:(r)=>{const n={...r,tags:r.tags??[],updatedAt:Date.now()};db.notes.unshift(n);return {data:clone(n)}},
 SaveNoteEdit:(r)=>{const n=find(r);Object.assign(n,r.edit);return {data:{note:clone(n)}}},
 ListBacklinks:()=>({data:[]}), GetUIState:()=>({data:{noteId:'n2'}}),
 GetWorkspaceSettings:()=>({data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,inlineImageWidgets:true,shortcuts:{}}}),
 ListTemplates:()=>({data:[]}),ListNotebookTemplates:()=>({data:[]}),IndexStatus:()=>({data:''}),GetOnboarding:()=>({data:{hidden:true,completed:[]}}),
 Session:()=>{if(sessionStorage.failLoad)throw new Error('closed');return {data:{signedIn:true,user:{id:'u',email:'ana@example.com',name:'Ana Torres'},coreUrl:''}}},
 Get:()=>({data:{active:sessionStorage.ai?'test':'',suggestions:true,providers:[]}}),
 Suggest:()=>({data:' and ship it'}),
 GetSyncStatus:()=>{if(sessionStorage.failLoad)throw new Error('closed');return {data:clone(window.syncStatus)}},
 ListUnusedImages:()=>({data:{count:1,bytes:1024,items:[{entityId:'image',revision:1,sizeBytes:1024}]}}),
 StartSyncSetup:()=>({data:{mode:'join'}}),
 RenderNote:()=>({data:'<h2>Before release</h2><ul><li>Link the Go core</li></ul><p>Sync stays <strong>encrypted</strong>.</p>'}),
};
const allowed=new Set(['App','LibraryAPI','SettingsAPI','UIStateAPI','MarkdownAPI','AttachmentAPI','AIAPI','AccountAPI','CloudSyncAPI','WebPageAPI']);
window.go={wailsadapter:new Proxy({},{get:(_,a)=>new Proxy({},{get:(_,m)=>async(...v)=>{window.calls.push([a,m,clone(v)]);if(!allowed.has(a))throw JSON.stringify({code:'mobile:method:not-found',message:'Not available on mobile: '+a+'.'+m});return api[m]?api[m](...v):{data:null}}})})};
window.runtime=new Proxy({},{get:(_,m)=>m==='EventsOnMultiple'?(n,f)=>{(window.listeners[n]??=[]).push(f);return ()=>{}}:()=>{}});
`

async function waitServer() {
  for (let i = 0; i < 80; i++) {
    try {
      if ((await fetch(url)).ok) return
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  throw new Error('Vite did not start')
}

async function open(browser, viewport, colorScheme = 'dark') {
  const context = await browser.newContext({
    viewport,
    hasTouch: true,
    isMobile: true,
    deviceScaleFactor: 2,
    colorScheme,
  })
  const page = await context.newPage()
  page.failures = []
  page.on('pageerror', (error) => page.failures.push(String(error)))
  await page.addInitScript(stub)
  await page.goto(url)
  await page.locator('[data-note="n1"]').waitFor()
  return page
}

const shot = async (page, name) => {
  if (!shots) return
  mkdirSync(shots, { recursive: true })
  await page.waitForTimeout(350)
  await page.screenshot({ path: join(shots, `${name}.png`) })
}
const overflow = (page) =>
  page.evaluate(() => document.documentElement.scrollWidth - innerWidth)
const inView = (page, selector) =>
  page.evaluate((s) => {
    const r = document.querySelector(s).getBoundingClientRect()
    return r.left >= -1 && r.left < innerWidth - 1
  }, selector)
const smallTargets = (page, root) =>
  page.evaluate(
    (root) =>
      [...document.querySelectorAll(`${root} button`)]
        .filter((b) => b.checkVisibility({ visibilityProperty: true }))
        .map((b) => ({
          name: b.getAttribute('aria-label') || b.textContent.trim(),
          box: b.getBoundingClientRect(),
        }))
        .filter(({ box }) => box.height < 44 || box.width < 28)
        .map(
          ({ name, box }) =>
            `${name} ${Math.round(box.width)}x${Math.round(box.height)}`,
        ),
    root,
  )
const body = (page) =>
  page.evaluate(
    () =>
      document
        .querySelector('.cm-content')
        .cmTile?.view?.state.doc.toString() ??
      document.querySelector('.cm-content').innerText,
  )

async function phone(browser, viewport, label) {
  const page = await open(browser, viewport)
  assert.equal(await inView(page, '.m-note'), false, 'starts on the list')
  assert.equal(
    await page.locator('.notice-stack').count(),
    0,
    'no startup errors',
  )
  assert.ok((await overflow(page)) <= 0)
  await shot(page, `${label}-list`)
  assert.deepEqual(await smallTargets(page, '.m-list'), [])

  await page.getByRole('button', { name: 'Open library' }).tap()
  await page.waitForTimeout(350)
  assert.ok(await inView(page, '.m-drawer'))
  await page.getByText('Ana Torres').waitFor()
  await page.getByText(/^Synced /).waitFor()
  await shot(page, `${label}-drawer`)
  assert.deepEqual(await smallTargets(page, '.m-drawer'), [])
  await page.locator('.m-drawer .book-select', { hasText: 'Home' }).tap()
  await page.waitForTimeout(350)
  assert.equal(await inView(page, '.m-drawer'), false)
  assert.equal(await page.locator('.m-scope h1').textContent(), 'Home')
  assert.equal(await page.locator('.m-list .note-item').count(), 1)
  await page.getByRole('button', { name: 'Open library' }).tap()
  await page.locator('.m-drawer .all-nav').tap()

  await page.getByRole('searchbox', { name: 'Search notes' }).fill('conflict')
  await page.waitForTimeout(400)
  assert.equal(await page.locator('.m-list .note-item').count(), 1)
  await shot(page, `${label}-search`)
  await page.getByRole('button', { name: 'Clear search' }).tap()
  await page.waitForTimeout(400)

  await page.locator('[data-note="n1"]').tap()
  await page.waitForTimeout(400)
  assert.ok(await inView(page, '.m-note'))
  assert.equal(
    await page.locator('#title').inputValue(),
    'Ship the Android app',
  )
  assert.equal(
    await page.evaluate(
      () => document.activeElement?.closest('.m-note') !== null,
    ),
    false,
    'opening a note keeps the keyboard closed',
  )
  await shot(page, `${label}-note`)
  assert.deepEqual(await smallTargets(page, '.m-note-head, .m-bar'), [])

  await page.locator('.cm-line', { hasText: 'Try it' }).tap()
  await page.getByRole('toolbar', { name: 'Markdown formatting' }).waitFor()
  await shot(page, `${label}-editing`)
  await page.getByRole('button', { name: 'Bullet list', exact: true }).tap()
  assert.ok(
    await page.evaluate(() =>
      document.activeElement.classList.contains('cm-content'),
    ),
    'formatting keeps focus',
  )
  assert.match(await body(page), /\n- Try it on a real phone/)
  await page.getByRole('button', { name: 'Task list', exact: true }).tap()
  assert.match(await body(page), /\n- \[ \] Try it on a real phone/)
  await page.getByRole('button', { name: 'Hide keyboard' }).tap()
  await page.getByRole('toolbar', { name: 'Note navigation' }).waitFor()

  await page.getByRole('button', { name: 'Find in note' }).tap()
  await page.locator('.cm-search').waitFor()
  await shot(page, `${label}-find`)
  assert.deepEqual(await smallTargets(page, '.cm-search'), [])
  assert.equal(
    await page.getByRole('toolbar', { name: 'Markdown formatting' }).count(),
    0,
    'search does not show formatting',
  )
  assert.deepEqual(
    await page.evaluate(() => {
      const b = [
        ...document.querySelectorAll('.cm-search button, .cm-search input'),
      ]
        .filter((e) => e.checkVisibility())
        .map((e) => e.getBoundingClientRect())
      return b.filter(
        (x, i) =>
          x.right > innerWidth ||
          b.some(
            (y, j) =>
              j > i &&
              x.left < y.right &&
              y.left < x.right &&
              x.top < y.bottom &&
              y.top < x.bottom,
          ),
      ).length
    }),
    0,
    'search controls do not overlap',
  )
  await page.locator('.cm-search [name=close]').tap()

  await page.getByRole('button', { name: 'Preview note' }).tap()
  await page.locator('#preview h2').waitFor()
  await shot(page, `${label}-preview`)
  await page.getByRole('button', { name: 'Edit note' }).tap()

  await page.getByRole('button', { name: 'Note tools' }).tap()
  await page.getByRole('menuitem', { name: 'Revision history' }).waitFor()
  await shot(page, `${label}-tools`)
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Back to notes' }).tap()
  await page.waitForTimeout(400)
  assert.equal(await inView(page, '.m-note'), false)

  await page.getByRole('button', { name: 'New note', exact: true }).tap()
  await page.waitForTimeout(500)
  assert.ok(await inView(page, '.m-note'))
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'title')
  await page.keyboard.type('From my phone')
  await page.getByRole('button', { name: 'Back to notes' }).tap()
  await page.locator('.note-item-title', { hasText: 'From my phone' }).waitFor()
  assert.ok(
    await page.evaluate(() =>
      window.calls.some(
        ([, m, [r]]) =>
          m === 'SaveNoteEdit' && r.edit.title === 'From my phone',
      ),
    ),
    'leaving a note saves it',
  )
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function preferences(browser, width) {
  const page = await open(browser, { width, height: 844 })
  await page.getByRole('button', { name: 'Open library' }).tap()
  await page.getByRole('button', { name: 'Settings', exact: true }).tap()
  const checkGroups = async () => {
    const groups = await page
      .locator('.preference-content .dialog-actions')
      .evaluateAll((elements) =>
        elements
          .filter((group) => group.checkVisibility())
          .map((group) => {
            const bounds = group.getBoundingClientRect()
            const buttons = [...group.querySelectorAll(':scope > button')]
              .filter((button) => button.checkVisibility())
              .map((button) => {
                const box = button.getBoundingClientRect()
                return {
                  left: box.left,
                  right: box.right,
                  top: box.top,
                  width: box.width,
                  text: button.textContent.trim(),
                }
              })
            return { left: bounds.left, right: bounds.right, buttons }
          }),
      )
    assert.ok(groups.length > 0)
    for (const group of groups) {
      assert.ok(group.left >= -1 && group.right <= width + 1)
      const rows = Map.groupBy(group.buttons, (button) =>
        Math.round(button.top),
      )
      for (const buttons of rows.values()) {
        assert.ok(
          Math.abs(buttons[0].left - group.left) < 1 &&
            Math.abs(buttons.at(-1).right - group.right) < 1,
          JSON.stringify(buttons),
        )
        if (buttons.length === 2)
          assert.ok(
            Math.abs(buttons[0].width - buttons[1].width) < 1,
            JSON.stringify(buttons),
          )
      }
    }
    assert.ok((await overflow(page)) <= 0)
  }
  await page.getByRole('button', { name: 'AI provider' }).tap()
  await page.getByRole('button', { name: 'Save & use' }).waitFor()
  await checkGroups()
  const aiButtons = page.locator('.preference-content .dialog-actions button')
  assert.deepEqual(await aiButtons.allTextContents(), [
    ' Remove key ',
    ' Test connection ',
    ' Save & use ',
  ])
  await page.getByRole('button', { name: 'Back to preferences' }).tap()
  await page.getByRole('button', { name: 'Data synchronization' }).tap()
  await page.getByRole('button', { name: 'Delete unused images' }).waitFor()
  await checkGroups()
  const check = page.locator('.compression .preference-check')
  const positions = await check.evaluate((label) => {
    const input = label.querySelector('input').getBoundingClientRect()
    const text = label.querySelector('span').getBoundingClientRect()
    return {
      inputLeft: input.left,
      inputRight: input.right,
      textLeft: text.left,
      textRight: text.right,
    }
  })
  assert.ok(
    positions.inputLeft >= 0 &&
      positions.inputRight <= positions.textLeft &&
      positions.textRight <= width,
  )
  await page.getByText(/on this device stay unchanged/).waitFor()
  for (const button of await page
    .locator('.preference-content .dialog-actions .danger')
    .all()) {
    assert.equal(
      await button.evaluate(
        (element) =>
          getComputedStyle(element).color ===
          getComputedStyle(element).borderTopColor,
      ),
      true,
    )
  }
  await page.getByRole('button', { name: 'Back to preferences' }).tap()
  await page.evaluate(() => {
    window.syncStatus.phase = 'off'
  })
  await page.getByRole('button', { name: 'Data synchronization' }).tap()
  await page.getByRole('button', { name: /Dotnote Cloud/ }).tap()
  await page.getByRole('button', { name: 'Join', exact: true }).waitFor()
  await checkGroups()
  assert.deepEqual(
    await page
      .locator('.preference-content form .dialog-actions button')
      .allTextContents(),
    [' Cancel ', ' Join '],
  )
  await page.getByRole('button', { name: 'Cancel', exact: true }).tap()
  await page.getByRole('button', { name: 'Back to preferences' }).tap()
  await page.getByRole('button', { name: /Email/ }).tap()
  await page.getByRole('button', { name: 'Check cloud storage' }).waitFor()
  await checkGroups()
  await page.getByRole('button', { name: 'Back to preferences' }).tap()
  await page.getByRole('button', { name: 'Text size / editor' }).tap()
  assert.equal(
    await page
      .locator('.dialog-actions:has(#editorCompactAppearance)')
      .isVisible(),
    false,
  )
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function contextMenus(browser) {
  const page = await open(browser, { width: 390, height: 844 })
  await page.locator('[data-note="n3"]').dispatchEvent('contextmenu')
  await page.getByRole('button', { name: 'Move to…' }).waitFor()
  assert.equal(
    await page.getByText(/Export|Publish|Import/).count(),
    0,
    'no desktop-only actions',
  )
  await shot(page, 'context-note')
  await page.getByRole('button', { name: 'Close', exact: true }).tap()
  await page.getByRole('button', { name: 'Open library' }).tap()
  await page
    .locator('.m-drawer .book-row', { hasText: 'Home' })
    .dispatchEvent('contextmenu')
  await page.getByRole('button', { name: 'New sub-notebook' }).waitFor()
  await shot(page, 'context-notebook')
  await page.getByRole('button', { name: 'Rename' }).tap()
  await page.locator('#workspaceDialog input').waitFor()
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function workspace(browser) {
  const page = await open(browser, { width: 360, height: 780 })
  const names = (selector) =>
    page.locator(`.m-drawer ${selector} .nav-label`).allTextContents()
  await page.getByRole('button', { name: 'Open library' }).tap()
  await page.getByRole('button', { name: 'Sort tags by number of notes' }).tap()
  await page
    .getByRole('button', { name: 'Sort notebooks by number of notes' })
    .tap()
  assert.deepEqual(await names('.book-row'), [
    'Dotnote app',
    'Sync engine',
    'Home',
    'Reading list',
  ])
  await page.waitForTimeout(500)
  const saved = await page.evaluate(() =>
    window.calls
      .filter(([, m]) => m === 'UpdateUIState')
      .map(([, , [patch]]) => patch),
  )
  assert.ok(
    saved.some((patch) => JSON.stringify(patch).includes('"tagsByCount":true')),
    'the tag order is saved',
  )
  assert.ok(
    saved.some((patch) =>
      JSON.stringify(patch).includes('"notebooksByCount":true'),
    ),
    'the notebook order is saved',
  )
  await page
    .getByRole('button', { name: 'Open Dotnote app as workspace' })
    .tap()
  await page.waitForTimeout(300)
  assert.equal(
    await page.locator('.m-workspace strong').textContent(),
    'Dotnote app',
  )
  assert.deepEqual(
    await names('.book-row'),
    ['Sync engine'],
    'the workspace is not listed inside itself',
  )
  assert.equal(await page.locator('.m-trash').count(), 0)
  assert.deepEqual(await smallTargets(page, '.m-drawer'), [])
  await shot(page, 'workspace')
  await page.getByRole('button', { name: 'New notebook', exact: true }).tap()
  await page.locator('#workspaceDialog input').waitFor()
  await page.getByText('Under “Dotnote app”').waitFor()
  await shot(page, 'workspace-new-notebook')
  await page.keyboard.press('Escape')
  await page.getByRole('button', { name: 'Leave workspace' }).tap()
  await page.locator('.m-trash').waitFor()
  await page.locator('.m-trash').tap()
  await page
    .getByText('Notes in the trash are deleted after 30 days.')
    .waitFor()
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function tablet(browser) {
  const page = await open(browser, { width: 1024, height: 768 }, 'light')
  await page.locator('[data-note="n1"]').tap()
  await page.waitForTimeout(400)
  assert.ok(await inView(page, '.m-note'))
  assert.ok(await inView(page, '.m-list'))
  await shot(page, 'tablet')
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function pull(browser) {
  const page = await open(browser, { width: 390, height: 844 })
  const session = await page.context().newCDPSession(page)
  const touch = (type, y) =>
    session.send('Input.dispatchTouchEvent', {
      type,
      touchPoints: type === 'touchEnd' ? [] : [{ x: 180, y }],
    })
  await touch('touchStart', 200)
  for (let y = 220; y <= 420; y += 20) await touch('touchMove', y)
  await touch('touchEnd')
  await page.waitForFunction(() =>
    window.calls.some(([, m]) => m === 'SyncNow'),
  )
  await page.context().close()
}

async function swipe(browser) {
  const page = await open(browser, { width: 390, height: 844 })
  const session = await page.context().newCDPSession(page)
  const touch = (type, x, y) =>
    session.send('Input.dispatchTouchEvent', {
      type,
      touchPoints: type === 'touchEnd' ? [] : [{ x, y }],
    })
  const drag = async (from, to, steps, y = 400, toY = y) => {
    await touch('touchStart', from, y)
    for (let i = 1; i <= steps; i++) {
      await touch(
        'touchMove',
        from + ((to - from) * i) / steps,
        y + ((toY - y) * i) / steps,
      )
      await page.waitForTimeout(16)
    }
  }
  const settled = async (expected, message) => {
    await page.waitForTimeout(400)
    assert.equal(
      await page.evaluate(() =>
        document.querySelector('.m-shell').classList.contains('drawer-open'),
      ),
      expected,
      message,
    )
    assert.equal(await inView(page, '.m-drawer'), expected, message)
    assert.equal(await page.locator('.drawer-dragging').count(), 0)
    assert.equal(
      await inView(page, '.m-note'),
      false,
      'a swipe never opens a note',
    )
  }
  await drag(100, 260, 10)
  const left = await page.evaluate(
    () => document.querySelector('.m-drawer').getBoundingClientRect().left,
  )
  assert.ok(
    left > -340 && left < -20,
    `the drawer follows the finger (${left})`,
  )
  assert.equal(
    await page.evaluate(() =>
      Number(
        getComputedStyle(document.querySelector('.note-item')).getPropertyValue(
          '--drawer',
        ),
      ),
    ),
    0,
    'dragging does not restyle the notes',
  )
  await touch('touchEnd')
  await settled(true, 'a swipe right opens the drawer')
  await drag(300, 120, 10)
  await touch('touchEnd')
  await settled(false, 'a swipe left closes the drawer')
  await drag(100, 180, 10)
  await page.waitForTimeout(200)
  await touch('touchEnd')
  await settled(false, 'a short slow drag returns')
  await drag(200, 230, 10, 600, 300)
  await touch('touchEnd')
  await settled(false, 'vertical scrolling does not open it')
  assert.ok(
    await page.evaluate(
      () => document.querySelector('.m-scroll').scrollTop > 0,
    ),
    'the list still scrolls',
  )
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function suggestion(browser) {
  const page = await open(browser, { width: 390, height: 844 })
  await page.evaluate(() => sessionStorage.setItem('ai', '1'))
  await page.reload()
  const write = async (text) => {
    await page.keyboard.press('End')
    await page.keyboard.type(text)
    await page.locator('.ai-ghost').waitFor()
  }
  await page.locator('[data-note="n4"]').tap()
  await page.waitForTimeout(400)
  await page.locator('.cm-line', { hasText: 'Short body' }).tap()
  await write(' one')
  await shot(page, 'suggestion')
  assert.equal(await page.locator('.ai-ghost-hint').textContent(), 'Tab')
  await page.locator('.ai-ghost-hint').tap()
  assert.equal(
    await body(page),
    'Short body one and ship it',
    'tapping Tab accepts',
  )
  assert.ok(
    await page.evaluate(() =>
      document.activeElement.classList.contains('cm-content'),
    ),
    'accepting keeps the keyboard open',
  )
  await write(' two')
  const text = await page.locator('.ai-ghost').evaluate((ghost) => {
    const r = ghost.getClientRects()[0]
    return [r.left + r.width / 2, r.top + r.height / 2]
  })
  await page.touchscreen.tap(...text)
  assert.equal(
    await body(page),
    'Short body one and ship it two and ship it',
    'tapping the text accepts',
  )
  await write(' three')
  await page.keyboard.type('x')
  assert.equal(
    await body(page),
    'Short body one and ship it two and ship it threex',
    'typing on ignores it',
  )
  assert.deepEqual(page.failures, [])
  await page.context().close()
}

async function loadError(browser) {
  const page = await open(browser, { width: 390, height: 844 })
  await page.evaluate(() => sessionStorage.setItem('failLoad', '1'))
  await page.reload()
  await page.getByText('Your notes could not be opened.').waitFor()
  if (await page.getByText('No notes here yet.').count())
    throw new Error('a failed load looks like an empty library')
  await page.locator('.notice-warning').waitFor()
  await shot(page, 'load-error')
  await page.evaluate(() => sessionStorage.removeItem('failLoad'))
  await page.getByRole('button', { name: 'Try again' }).tap()
  await page.locator('[data-note="n1"]').waitFor()
  if (await page.locator('.notice-warning').count())
    throw new Error('retry left the open failure warning')
  await page.getByRole('button', { name: 'Open library' }).tap()
  await page.getByText('Ana Torres').waitFor()
  await page.context().close()
}

const vite = spawn(
  process.execPath,
  [viteBin, '--mode', 'mobile', '--port', port, '--strictPort'],
  { stdio: 'ignore' },
)
try {
  await waitServer()
  const browser = await chromium.launch({ executablePath })
  try {
    await phone(browser, { width: 390, height: 844 }, 'phone')
    await phone(browser, { width: 360, height: 640 }, 'small')
    await preferences(browser, 390)
    await preferences(browser, 320)
    await contextMenus(browser)
    await workspace(browser)
    await tablet(browser)
    await pull(browser)
    await suggestion(browser)
    await loadError(browser)
    await swipe(browser)
    console.log('mobile shell: ok')
  } finally {
    await browser.close()
  }
} finally {
  vite.kill()
}
