// Narrow windows: tiling compositors ignore the minimum window size.
import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))

const port = process.env.PORT ?? '5200'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_NARROW_SHOTS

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

const long = 'https://example.invalid/' + 'very-long-path-segment-'.repeat(8)
const body = [
  '# A heading that is long enough to wrap in a narrow window',
  '',
  `- [ ] Task with a link ${long} and \`${'inline_code_'.repeat(12)}\``,
  `- [x] Done task ${'word '.repeat(30)}`,
  '',
  '| Column one | Column two | Column three | Column four | Column five |',
  '|---|---|---|---|---|',
  '| alpha beta | gamma delta | epsilon zeta | eta theta | iota kappa |',
  '',
  '```',
  'code_block_line_'.repeat(20),
  '```',
  '',
  'x'.repeat(300),
].join('\n')

// What the Go renderer gives for that body.
const html = [
  '<h1>A heading that is long enough to wrap in a narrow window</h1>',
  `<ul><li><input type="checkbox" class="md-task-check"> Task with a link <a href="${long}">${long}</a> and <code>${'inline_code_'.repeat(12)}</code></li>`,
  `<li><input type="checkbox" class="md-task-check" checked> <span class="md-task-done">Done task ${'word '.repeat(30)}</span></li></ul>`,
  '<table><thead><tr><th>Column one</th><th>Column two</th><th>Column three</th><th>Column four</th><th>Column five</th></tr></thead>',
  '<tbody><tr><td>alpha beta</td><td>gamma delta</td><td>epsilon zeta</td><td>eta theta</td><td>iota kappa</td></tr></tbody></table>',
  `<pre><code>${'code_block_line_'.repeat(20)}\n</code></pre>`,
  `<p>${'x'.repeat(300)}</p>`,
].join('\n')

const stub = `
const db={notebooks:[{id:'b1',name:'Work'},{id:'b2',name:'Home'}],notes:[
 {id:'n1',notebookId:'b1',title:'A rather long note title that does not fit',body:${JSON.stringify(body)},tags:['one','two','three'],status:'Active',updatedAt:2,origin:{client:'claude-code',project:'long-project-name-'.repeat(12),branch:'feat/login',commit:'3f2a91c123456789',at:Date.now()-7200000}},
 {id:'n2',notebookId:'b2',title:'Second',body:'short',tags:[],status:'Active',updatedAt:1}]};
window.saved=[];
window.addNotes=()=>db.notes.push(...Array.from({length:18},(_,i)=>({...db.notes[0],id:'extra'+i,title:'Additional note '+i,body:'short'})));
const clone=(v)=>JSON.parse(JSON.stringify(v));
window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...a)=>{
  if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if(m==='LoadLibrary') return {data:clone(db)};
  if(m==='SearchNotes') return {data:clone(db.notes.filter(n=>!a[0].notebookId||n.notebookId===a[0].notebookId))};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',fontWeight:400,lineHeight:1.6,wrap:true,statusBars:true,shortcuts:{sidebar:'Ctrl+/',focus:'Ctrl+Shift+D',search:'Ctrl+Shift+F'}}};
  if(m==='RenderNote') return {data:a[0].source.startsWith('#') ? ${JSON.stringify(html)} : '<p>short</p>'};
  if(m==='UpdateUIState') window.saved.push(a[0].patch);
  if(m==='GetUIState') return {data:{}};
  if(m==='UpdateUIState'||m==='Get'||m==='Load'||m==='State') return {};
  if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[{notebookId:'b1',branch:'feature/sidebar-branch-that-is-deliberately-long'}]};
  return null}})})});
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
`

// What must hold at any width: nothing leaves the editor pane, and the pane
// stays inside the window.
const layout = () => {
  const width = innerWidth
  const pane = document.querySelector('.editor-pane').getBoundingClientRect()
  const inside = (el) => {
    const r = el.getBoundingClientRect()
    return (
      r.width > 0 && r.left >= pane.left - 0.5 && r.right <= pane.right + 0.5
    )
  }
  const link = document.querySelector('#preview a')
  return {
    scroll: document.documentElement.scrollWidth,
    pane: [pane.left, pane.width, pane.right],
    hidden: ['#openNoteTools', '#windowMin', '#windowMax', '#windowClose']
      .concat(pane.width > 260 ? ['.view-switch button:last-child'] : [])
      .filter((s) => !inside(document.querySelector(s))),
    cut: [...document.querySelectorAll('.editor-pane *')]
      .filter((el) => !el.closest('pre, table, .toolbar-nav, .cm-editor, svg'))
      .filter((el) => el.getBoundingClientRect().width > 0 && !inside(el))
      .map((el) => el.id || el.getAttribute('class') || el.tagName)
      .slice(0, 5),
    scrolls: ['#preview', '.cm-scroller'].filter((s) => {
      const el = document.querySelector(s)
      return el?.offsetParent && el.scrollWidth > el.clientWidth
    }),
    urlLines: link?.offsetParent ? link.getClientRects().length : 0,
  }
}

const results = []
const check = (name, ok, detail) => {
  results.push(Boolean(ok))
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}`)
  if (!ok) console.log('  ', JSON.stringify(detail))
}
const settle = (page) => page.waitForTimeout(450)

async function run(page) {
  await page.goto(url)
  await page.waitForSelector('.cm-content')
  await settle(page)
  const branch = page.locator('.book-branch')
  check('linked notebook branch is clipped with its full value available', await branch.count() === 1 && await branch.evaluate((element) => getComputedStyle(element).textOverflow === 'ellipsis' && element.getAttribute('title') === 'feature/sidebar-branch-that-is-deliberately-long'), await branch.getAttribute('title'))
  if (shots) {
    mkdirSync(shots, { recursive: true })
    for (const theme of ['light', 'dark']) {
      await page.evaluate((value) => document.documentElement.dataset.theme = value, theme)
      await page.screenshot({ path: `${shots}/linked-branch-${theme}.png` })
    }
  }
  const origin = page.locator('.note-origin-line')
  check('long origin stays in note card', await origin.count() === 1 && await origin.evaluate((element) => {
    const line = element.getBoundingClientRect()
    const card = element.closest('.note-item').getBoundingClientRect()
    return line.width <= card.width && getComputedStyle(element.querySelector('.note-origin-project')).textOverflow === 'ellipsis'
  }), await origin.getAttribute('title'))
  const originText = await origin.innerText()
  check('origin shows branch and short commit', originText.includes('feat/login') && originText.includes('3f2a91c'), originText)
  check('origin title keeps the full commit', (await origin.getAttribute('title')).includes('3f2a91c123456789'), await origin.getAttribute('title'))
  for (const focus of [false, true]) {
    if (focus) {
      await page.setViewportSize({ width: 1000, height: 700 })
      await page.click('#toggleFocus')
    }
    for (const width of [1000, 720, 600, 550, 505, 420, 360]) {
      // The sidebar and list leave no room at all for the editor here.
      if (!focus && width < 420) continue
      await page.setViewportSize({ width, height: 700 })
      await settle(page)
      for (const name of ['Edit', 'Split view', 'Preview']) {
        // The switch is hidden in a very narrow pane; its shortcuts remain.
        await page.evaluate(
          (name) =>
            document
              .querySelector(`.view-switch button[aria-label="${name}"]`)
              .click(),
          name,
        )
        if (name !== 'Edit') await page.waitForSelector('#preview table')
        await settle(page)
        const got = await page.evaluate(layout)
        const mode = focus ? 'focus' : 'normal'
        check(
          `${mode} ${width}px ${name}`,
          got.scroll === width &&
            got.pane[2] <= width &&
            (!focus || got.pane[1] === width) &&
            !got.hidden.length &&
            // Under 150px nothing fits whole: it only has to stay in the pane.
            (got.pane[1] <= 150 || !got.cut.length) &&
            (got.pane[1] <= 150 || !got.scrolls.length) &&
            (name === 'Edit' || got.urlLines > 1),
          got,
        )
        if (shots)
          await page.screenshot({
            path: `${shots}/${mode}-${width}-${name[0]}.png`,
          })
      }
    }
  }
  const own = await page.evaluate(() =>
    ['pre', 'table'].map((tag) => {
      const el = document.querySelector(`#preview ${tag}`)
      return el.scrollWidth > el.clientWidth
    }),
  )
  check('code block and table scroll by themselves', own.every(Boolean), own)
  await page.click('#toggleFocus')
  await page.setViewportSize({ width: 600, height: 700 })
  await page.evaluate(async () => {
    const { useNoteList } = await import('/src/composables/useNoteList.ts')
    await useNoteList().enterWorkspace('b1')
  })
  await settle(page)
  const workspace = await page.evaluate(() => {
    const sidebar = document.querySelector('.sidebar').getBoundingClientRect()
    const leave = document.querySelector('#leaveWorkspace')
    const box = leave.getBoundingClientRect()
    return {
      scroll: document.documentElement.scrollWidth,
      fits: box.width > 0 && box.left >= sidebar.left && box.right <= sidebar.right,
      cut: leave.scrollWidth > leave.clientWidth,
    }
  })
  check(
    'the workspace exit fits a narrow window',
    workspace.scroll === 600 && workspace.fits && !workspace.cut,
    workspace,
  )
  if (shots) await page.screenshot({ path: `${shots}/workspace-600.png` })
  await page.setViewportSize({ width: 1000, height: 420 })
  await page.evaluate(async () => {
    const { useLibrary } = await import('/src/composables/useLibrary.ts')
    const { useUiStore } = await import('/src/stores/uiStore.ts')
    window.addNotes()
    await useLibrary().reload()
    const ui = useUiStore()
    ui.setWidth('list', 180)
    ui.sidebarHidden = true
  })
  const client = { id: 's', name: 'claude-code', project: 'a-project-with-a-very-long-name', connectedAt: 1 }
  const proposal = { id: 'p', notebookId: 'b1', noteId: 'n1', title: 'A', kind: 'patch', name: 'Claude', sessionId: 's', createdAt: 1, busy: false }
  for (const [name, expanded, pending] of [
    ['collapsed', false, 0],
    ['expanded', true, 0],
    ['collapsed with proposals', false, 12],
    ['expanded with proposals', true, 12],
  ]) {
    await page.evaluate(
      async ({ client, proposal, expanded, pending }) => {
        const { useAgent } = await import('/src/composables/useAgent.ts')
        const agent = useAgent()
        agent.apply({
          enabled: true, books: [], clients: [client], connectionSound: true, proposalSound: true,
          pending: Array.from({ length: pending }, (_, i) => ({ ...proposal, id: `p${i}` })),
          activity: [{ name: 'claude-code', type: 'read', noteId: 'n1', sessionId: 's', at: Date.now() }],
        })
        agent.panel.value.expanded = expanded
      },
      { client, proposal, expanded, pending },
    )
    await settle(page)
    const got = await page.evaluate(() => {
      const pane = document.querySelector('.list-pane').getBoundingClientRect()
      const panel = document.querySelector('.list-pane #agentActivity')
      const list = document.querySelector('#noteList')
      list.scrollTop = 1000
      const summary = document.querySelector('#agentSummary')
      return {
        width: pane.width,
        outside: [...panel.querySelectorAll('*')]
          .filter((el) => el.getBoundingClientRect().width > 0)
          .filter((el) => {
            const r = el.getBoundingClientRect()
            return r.left < pane.left - 0.5 || r.right > pane.right + 0.5
          })
          .filter((el) => !el.closest('.agent-event-title, .agent-session-title'))
          .map((el) => el.id || el.className),
        bottom: panel.getBoundingClientRect().bottom <= innerHeight + 0.5,
        scrolls: list.clientHeight > 0 && list.scrollTop > 0,
        ellipsis: [summary, document.querySelector('#agentReviewLabel'), document.querySelector('.agent-event-title')]
          .filter(Boolean)
          .every((el) => getComputedStyle(el).textOverflow === 'ellipsis'),
      }
    })
    check(
      `list at 180px, panel ${name}`,
      got.width === 180 && !got.outside.length && got.bottom && got.scrolls && got.ellipsis,
      got,
    )
    if (shots) await page.screenshot({ path: `${shots}/list-180-${name.replaceAll(' ', '-')}.png` })
  }
  await page.setViewportSize({ width: 1000, height: 1200 })
  await page.evaluate(async () => (await import('/src/composables/useAgent.ts')).useAgent().resize(500))
  await page.setViewportSize({ width: 1000, height: 420 })
  await settle(page)
  const short = await page.evaluate(() => {
    const panel = document.querySelector('#agentActivity').getBoundingClientRect()
    const list = document.querySelector('#noteList')
    list.scrollTop = 1000
    return { height: panel.height, fits: panel.bottom <= innerHeight, scrolls: list.scrollTop > 0 }
  })
  check('shrinking the window caps the expanded agent panel', short.height === 210 && short.fits && short.scrolls, short)
  await page.setViewportSize({ width: 1000, height: 1200 })
  const restored = await page.locator('#agentSessions').evaluate((element) => element.getBoundingClientRect().height)
  check('growing the window restores the preferred panel height', restored === 500, restored)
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
  const page = await browser.newPage({ viewport: { width: 1000, height: 700 } })
  page.setDefaultTimeout(5000)
  await page.addInitScript(stub)
  page.on('pageerror', (error) => check('no page errors', false, error.message))
  await run(page)
  failed = results.filter((ok) => !ok).length
  await browser.close()
} catch (error) {
  console.error(error.message)
} finally {
  vite.kill()
}
process.exit(failed ? 1 : 0)
