import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))

const port = process.env.PORT ?? '5198'
const url = `http://localhost:${port}/`
const shots = process.env.DOTNOTE_MODAL_SHOTS ?? '/tmp/dotnote-ui-shell/modals'
const lowViewport = { width: 900, height: 500 }
const normalViewport = { width: 1200, height: 800 }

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

const stub = `
const ai={active:'',suggestions:false,pending:'custom-1',providers:[
 {id:'anthropic',name:'Anthropic (Claude)',model:'a',fastModel:'a',configured:false},
 {id:'openai',name:'OpenAI (ChatGPT)',model:'o',fastModel:'o',configured:false},
 {id:'custom-1',name:'Azure OpenAI',model:'m',fastModel:'m',url:'https://x.invalid/v1',auth:'api-key',custom:true,configured:false}]};
const now=Date.now();
const body=Array.from({length:40},(_,i)=>'## Section '+(i+1)+'\\n\\nText '+i+'\\n').join('\\n');
const lib={
 notebooks:[{id:'b1',name:'Work'},{id:'b2',name:'Home'},{id:'b3',name:'Projects',parentId:'b1'}],
 notes:[
  {id:'n1',notebookId:'b1',title:'Weekly plan',body,tags:['plan','work'],status:'Active',updatedAt:now,
   revisions:Array.from({length:12},(_,i)=>({title:'Weekly plan',body:'rev '+i,updatedAt:now-i*1e6,savedAt:now-i*1e6}))},
  {id:'n2',notebookId:'b2',title:'Groceries',body:'milk',tags:['home'],status:'Active',updatedAt:now-5e5},
  ...Array.from({length:30},(_,i)=>({id:'x'+i,notebookId:'b1',title:'Note number '+i,body:'text',tags:[],status:'Active',updatedAt:now-i*1e4}))],
 templates:Array.from({length:8},(_,i)=>({id:'t'+i,title:'Custom template '+i,body:'# T'+i+'\\n\\nbody'}))};
const catalog=Array.from({length:24},(_,i)=>({id:'c'+i,title:'Built-in '+i,body:'# Heading\\n\\ntext',category:'Cat '+(i%3)}));
window.noteCalls=[];
let terminalEnabled=false;
window.go=new Proxy({},{get:(_,ns)=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
  if(api==='TerminalAPI'&&m==='State') return {data:{enabled:terminalEnabled}};
  if(api==='TerminalAPI'&&m==='Configure') { if(window.rejectTerminal) throw JSON.stringify({code:'terminal:configure:internal',message:'Could not save the setting.'}); terminalEnabled=args[0].enabled; return {data:{enabled:terminalEnabled}}; }
  if(api==='CodeLinksAPI'&&m==='GetEditor') return {data:{settings:{editor:'code',terminal:'',command:''},editors:['code'],terminals:[]}};
  if(api==='LibraryAPI') window.noteCalls.push({method:m,args});
  if(m==='SaveNoteEdit') return new Promise(()=>{});
  if(m==='CreateNote') return {data:args[0]};
  if(api==='AIAPI'&&m==='Get') return {data:ai};
  if(api==='AccountAPI'&&m==='Session') return {data:{signedIn:false,user:{id:'',email:'',name:''},coreUrl:window.__coreUrl||'http://127.0.0.1:18080'}};
  if(api==='AccountAPI'&&m==='SetEndpoints') { const next=args[0]&&args[0].coreUrl?args[0].coreUrl:'https://api.dotnoteapp.com'; window.__coreUrl=next; window.__savedCore=args[0]?args[0].coreUrl:''; return {data:{coreUrl:next}}; }
  if(api==='AccountAPI'&&m==='StartSignIn') { if(window.__failSignIn) throw JSON.stringify({code:'account:connect:internal',message:'Could not reach Dotnote Cloud or the sign-in service. Try again later.'}); return {data:{userCode:'ABCD-EFGH',linkUrl:'https://app.dotnoteapp.com/link?code=ABCD-EFGH',interval:30}}; }
  if(api==='AccountAPI'&&m==='CancelSignIn') return {data:{signedIn:false,user:{id:'',email:'',name:''},coreUrl:window.__coreUrl||'http://127.0.0.1:18080'}};
  if(api==='AccountAPI'&&m==='Account') return {data:{signedIn:false,user:{id:'',email:'',name:''},entitlements:[],storage:{quotaBytes:0,usedBytes:0,availableBytes:0},ai:{}}};
  if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:400,lineHeight:1.6,spellcheck:false,wrap:true,highlightActiveLine:true,statusBars:true,shortcuts:{}}};
  if(m==='LoadLibrary') return {data:lib};
  if(m==='SearchNotes') return {data:lib.notes};
  if(m==='ListTemplates') return {data:catalog};
  if(m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if(m==='Get'||m==='Load'||m==='State') return {};
  if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null}})})});
window.runtime=new Proxy({},{get:()=>()=>{}});
`

const seed = `
async (theme) => {
  const lib = await import('/src/composables/useLibrary.ts')
  const list = await import('/src/composables/useNoteList.ts')
  const agent = await import('/src/composables/useAgent.ts')
  const ui = await import('/src/stores/uiStore.ts')
  await lib.useLibrary().load()
  list.useNoteList().noteId.value = 'n1'
  agent.useAgent().agent.value.pending = Array.from({ length: 8 }, (_, i) => ({
    id: 'p' + i, notebookId: 'b1', noteId: 'n1', title: 'Proposal ' + i, kind: 'patch', name: 'Claude', sessionId: 's', createdAt: Date.now(), busy: false }))
  if (theme) ui.useUiStore().theme = theme
}
`

const cases = [
  ['templatePicker', { kind: 'templatePicker' }, { special: true }],
  ['saveTemplate', { kind: 'saveTemplate', noteId: 'n1' }],
  ['editTemplate', { kind: 'editTemplate', templateId: 't1' }],
  [
    'removeTemplate',
    { kind: 'removeTemplate', templateId: 't1' },
    { confirm: true },
  ],
  ['deleteNote', { kind: 'deleteNote', noteId: 'n1' }, { confirm: true }],
  [
    'deleteNotebook',
    { kind: 'deleteNotebook', notebookId: 'b1' },
    { confirm: true },
  ],
  ['outline', { kind: 'outline', noteId: 'n1' }],
  ['linkPicker', { kind: 'linkPicker', noteId: 'n1' }],
  ['revisions', { kind: 'revisions', noteId: 'n1' }],
  ['revisionPreview', { kind: 'revisionPreview', noteId: 'n1', index: 0 }],
  [
    'notebookName',
    { kind: 'notebookName', parentId: null },
    { selectsInput: true },
  ],
  [
    'notebookRename',
    { kind: 'notebookName', parentId: null, renameId: 'b1' },
    { selectsInput: true },
  ],
  ['notebookContext', { kind: 'notebookContext', notebookId: 'b1' }],
  ['noteContext', { kind: 'noteContext', noteId: 'n1' }],
  [
    'moveNote',
    { kind: 'moveTarget', target: 'note', id: 'n1' },
    { select: true },
  ],
  ['guide', { kind: 'guide' }],
  ['agentProposals', { kind: 'agentProposals' }],
  ['agentReview', { kind: 'agentReview', proposalId: 'p0' }],
  ['ai', { kind: 'ai' }],
  ['library', { kind: 'library' }],
  [
    'pathImportFolder',
    { kind: 'path', purpose: 'importFolder' },
    { select: true },
  ],
  ['pathExportNote', { kind: 'path', purpose: 'exportNote', noteId: 'n1' }],
  [
    'preferences',
    { kind: 'preferences', tab: 'integrations' },
    { special: true, select: true },
  ],
  ['quickOpen', { quick: true }, { special: true }],
]

const results = []
function report(ok, label, detail = '') {
  results.push(ok)
  console.log(`${ok ? 'PASS' : 'FAIL'} ${label}${detail ? ` — ${detail}` : ''}`)
}

async function checkNotices(page, theme) {
  const painted = await page.evaluate(async () => {
    const { useUiStore } = await import('/src/stores/uiStore.ts')
    const ui = useUiStore()
    const canvas = document.createElement('canvas').getContext('2d', { willReadFrequently: true })
    const light = (color) => {
      canvas.fillStyle = color
      canvas.fillRect(0, 0, 1, 1)
      return [...canvas.getImageData(0, 0, 1, 1).data].slice(0, 3).reduce((sum, v, i) => {
        const c = v / 255
        return sum + [0.2126, 0.7152, 0.0722][i] * (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
      }, 0)
    }
    const paint = (element) => {
      const { color, backgroundColor } = getComputedStyle(element)
      const [a, b] = [light(color), light(backgroundColor)]
      return { background: backgroundColor, ratio: (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05) }
    }
    const next = () => new Promise((done) => requestAnimationFrame(() => done()))
    const probe = document.createElement('p')
    probe.className = 'error'
    document.body.append(probe)
    const result = { error: paint(probe) }
    probe.remove()
    ui.warn('Check warning')
    ui.warn('Check warning')
    for (const level of ['success', 'info']) {
      ui.notify('Check ' + level, level)
      await next()
      result[level] = paint(document.querySelector('.notice-toast'))
    }
    result.warning = paint(document.querySelector('.notice-warning'))
    result.warnings = document.querySelectorAll('.notice-warning').length
    return result
  })
  const levels = ['error', 'success', 'info', 'warning'].map((name) => painted[name])
  report(
    new Set(levels.map((level) => level.background)).size === 4 && levels.every((level) => level.ratio >= 4.5),
    `[${theme}] each notice level has its own readable color`,
    JSON.stringify(painted),
  )
  await page.screenshot({ path: `${shots}/notices-${theme}.png` })
  await page.waitForTimeout(4200)
  const toasts = await page.locator('.notice-toast').count()
  const warnings = await page.locator('.notice-warning').count()
  report(
    painted.warnings === 1 && toasts === 0 && warnings === 1,
    `[${theme}] success and info expire, a repeated warning stays once`,
    `${painted.warnings}/${toasts}/${warnings}`,
  )
  await page.getByRole('button', { name: 'Dismiss warning' }).click()
  report((await page.locator('.notice-stack').count()) === 0, `[${theme}] a warning closes on request`)
}

const noticeParts = ['.notice-warning', '.notice-warning button', '.notice-toast']

function noticeState(page) {
  return page.evaluate((selectors) => {
    const dialog = document.querySelector('dialog[open]')
    const parts = selectors.map((selector) => {
      const element = document.querySelector(selector)
      if (!element) return null
      const rect = element.getBoundingClientRect()
      const style = getComputedStyle(element)
      const hit = document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2)
      return {
        onTop: element.contains(hit),
        look: [
          rect.x, rect.y, rect.width, rect.height,
          style.font, style.lineHeight, style.letterSpacing, style.textAlign,
          style.color, style.backgroundColor, style.padding, style.border,
        ].join('|'),
      }
    })
    const box = dialog?.getBoundingClientRect()
    return {
      parts,
      dialog: dialog?.id ?? '',
      box: box ? [box.x, box.y, box.width, box.height, dialog.scrollHeight].join() : '',
      stacks: document.querySelectorAll('.notice-stack').length,
      warnings: document.querySelectorAll('.notice-warning').length,
      inside: Boolean(document.querySelector('dialog[open] .notice-stack')),
    }
  }, noticeParts)
}

async function showNotices(page, action) {
  await page.evaluate(async (action) => {
    const { useUiStore } = await import('/src/stores/uiStore.ts')
    const { useModalStore } = await import('/src/stores/modalStore.ts')
    const ui = useUiStore()
    const modal = useModalStore()
    if (action.close) {
      modal.close()
      modal.closeQuick()
    }
    if (action.quick) modal.openQuick()
    if (action.open) modal.open(action.open)
    if (action.warn) ui.warn(action.warn)
    if ('notify' in action) ui.notify(action.notify)
  }, action)
  await page.waitForTimeout(200)
}

async function tabToDismiss(page) {
  for (let i = 0; i < 80; i++) {
    const found = await page.evaluate(
      () => document.activeElement?.getAttribute('aria-label') === 'Dismiss warning',
    )
    if (found) return true
    await page.keyboard.press('Tab')
  }
  return false
}

async function checkDialogNotices(page, theme) {
  const dialogs = [
    ['workspaceDialog', { open: { kind: 'guide' } }],
    ['settingsDialog', { open: { kind: 'preferences', tab: 'integrations' } }],
    ['quickDialog', { quick: true }],
  ]
  await showNotices(page, { warn: 'Check warning', notify: 'Check success' })
  const outside = await noticeState(page)
  for (const [id, action] of dialogs) {
    await showNotices(page, { close: true })
    await showNotices(page, action)
    const bare = (await noticeState(page)).box
    await showNotices(page, { notify: '' })
    await showNotices(page, { notify: 'Check success' })
    const state = await noticeState(page)
    report(
      state.dialog === id && state.parts.every((part) => part?.onTop),
      `[${theme}] ${id} keeps notices above it and reachable`,
      JSON.stringify(state.parts.map((part) => part?.onTop ?? null)),
    )
    report(
      state.stacks === 1 && state.warnings === 1 &&
        state.parts.every((part, i) => part?.look === outside.parts[i]?.look) &&
        state.box === bare,
      `[${theme}] ${id} leaves the notices and itself unchanged`,
      `${state.stacks}/${state.warnings}`,
    )
    await page.screenshot({ path: `${shots}/notices-${id}-${theme}.png` })

    const button = await page.locator('.notice-warning button').boundingBox()
    await page.mouse.click(button.x + button.width / 2, button.y + button.height / 2)
    await page.waitForTimeout(100)
    const clicked = await noticeState(page)
    report(
      clicked.warnings === 0 && clicked.dialog === id,
      `[${theme}] ${id} dismisses a warning by mouse and stays open`,
      `${clicked.warnings} ${clicked.dialog}`,
    )
    await showNotices(page, { warn: 'Check warning' })
    const reached = await tabToDismiss(page)
    if (reached) await page.keyboard.press('Enter')
    await page.waitForTimeout(100)
    const pressed = await noticeState(page)
    report(
      reached && pressed.warnings === 0 && pressed.dialog === id,
      `[${theme}] ${id} dismisses a warning by keyboard and stays open`,
      `${reached} ${pressed.warnings} ${pressed.dialog}`,
    )
    await showNotices(page, { warn: 'Check warning' })
  }
  await showNotices(page, { open: { kind: 'guide' } })
  await showNotices(page, { notify: '' })
  await showNotices(page, { notify: 'Check expiry' })
  await page.waitForTimeout(4200)
  const expired = await noticeState(page)
  report(
    expired.parts[2] === null && expired.warnings === 1 && expired.inside,
    `[${theme}] a toast expires over a dialog and the warning stays`,
    `${expired.warnings} ${expired.inside}`,
  )
  await showNotices(page, { close: true })
  const closed = await noticeState(page)
  report(
    !closed.dialog && closed.stacks === 1 && closed.warnings === 1 &&
      (await page.locator('.app > .notice-stack').count()) === 1,
    `[${theme}] the warning returns to the app when the dialog closes`,
    `${closed.stacks}/${closed.warnings}`,
  )
  await page.getByRole('button', { name: 'Dismiss warning' }).click()
}

async function checkRevisions(page, theme) {
  const dialog = page.locator('dialog[open]')
  const openRevision = () => open(page, ['revisionPreview', { kind: 'revisionPreview', noteId: 'n1', index: 0 }])
  await openRevision()
  await page.evaluate(() => { window.restoreLoadCount = window.noteCalls.filter((call) => call.method === 'LoadLibrary').length })
  await dialog.getByRole('button', { name: 'Restore this version' }).click()
  await page.waitForFunction(() => window.noteCalls.some((call) => call.method === 'RestoreRevision'))
  await page.waitForFunction(() => window.noteCalls.filter((call) => call.method === 'LoadLibrary').length > window.restoreLoadCount)
  await page.waitForTimeout(200)
  const restores = await page.evaluate(() => window.noteCalls.filter((call) => call.method === 'RestoreRevision'))
  report(restores.length === 1 && restores[0].args[0].id === 'n1' && restores[0].args[0].index === 0,
    `[${theme}] restoring from a revision calls the existing restore operation`)

  await page.evaluate(async () => {
    const library = (await import('/src/composables/useLibrary.ts')).useLibrary()
    const save = (await import('/src/composables/useNoteSave.ts')).useNoteSave()
    const note = library.allNotes.value.find((item) => item.id === 'n1')
    const lines = Array.from({ length: 500 }, (_, i) => `line ${i + 1}`)
    Object.assign(note, { title: 'Old title', body: lines.join('\n'), revisions: [{ title: 'Old title', body: lines.join('\n'), updatedAt: 1, savedAt: 1 }] })
    save.editTitle('n1', 'Unsaved title')
    save.editBody('n1', [...lines.slice(0, -1), 'Unsaved final line'].join('\n'))
  })
  await openRevision()
  await dialog.getByText('Unsaved final line').waitFor()
  const details = await dialog.evaluate((root) => ({
    headings: [...root.querySelectorAll('.text-diff h3')].map((item) => item.textContent.trim()),
    removed: [...root.querySelectorAll('.text-diff-removed')].map((item) => item.textContent),
    added: [...root.querySelectorAll('.text-diff-added')].map((item) => item.textContent),
    accessible: [...root.querySelectorAll('.text-diff [role=group]')].map((item) => item.getAttribute('aria-label')),
    colors: ['removed', 'added'].map((kind) => getComputedStyle(root.querySelector(`.text-diff-${kind}`)).backgroundColor),
  }))
  report(details.removed.some((text) => text.includes('Old title')) && details.added.some((text) => text.includes('Unsaved title')) &&
    details.removed.some((text) => text.includes('line 500')) && details.added.some((text) => text.includes('Unsaved final line')) &&
    details.headings.length === 1 && details.headings[0] === 'Line 498' && !details.removed.some((text) => text.includes('line 1\n')),
    `[${theme}] diff shows unsaved title and body, numbering only the body`, JSON.stringify(details.headings))
  report(details.accessible.includes('Added') && details.accessible.includes('Removed') && details.colors[0] !== details.colors[1],
    `[${theme}] diff has accessible labels and distinct colors`, details.colors.join(' / '))
  await dialog.getByRole('button', { name: 'Show full text' }).click()
  report((await dialog.locator('.revision-preview').innerText()).includes('line 500'), `[${theme}] full revision text can be shown`)
  await dialog.getByRole('button', { name: 'Show differences' }).click()
  await page.evaluate(async () => {
    const note = (await import('/src/composables/useLibrary.ts')).useLibrary().allNotes.value.find((item) => item.id === 'n1')
    note.revisions[0] = { ...note.revisions[0], title: note.title, body: note.body }
  })
  await dialog.getByText('No differences.').waitFor()
  report(true, `[${theme}] identical revisions report no differences`)
  await page.locator('#closeWorkspace').click()
  const untouched = await page.evaluate(async () => {
    const note = (await import('/src/composables/useLibrary.ts')).useLibrary().allNotes.value.find((item) => item.id === 'n1')
    return note.title === 'Unsaved title' && note.body.endsWith('Unsaved final line') &&
      window.noteCalls.filter((call) => call.method === 'RestoreRevision').length === 1
  })
  report(untouched, `[${theme}] comparing and closing does not restore or change the note`)

  const closed = await page.evaluate(async () => {
    const { nextTick } = await import('/node_modules/.vite/deps/vue.js')
    const note = (await import('/src/composables/useLibrary.ts')).useLibrary().allNotes.value.find((item) => item.id === 'n1')
    const modal = (await import('/src/stores/modalStore.ts')).useModalStore()
    note.revisions[0] = { ...note.revisions[0], body: 'a'.repeat(4 * 1024 * 1024) }
    note.body = 'b'.repeat(4 * 1024 * 1024)
    const start = performance.now()
    modal.open({ kind: 'revisionPreview', noteId: 'n1', index: 0 })
    await nextTick()
    const calculating = document.querySelector('dialog[open] [role=status]')?.textContent.includes('Comparing')
    document.querySelector('#closeWorkspace').click()
    await nextTick()
    return { calculating, closed: !document.querySelector('dialog[open]'), ms: performance.now() - start }
  })
  report(closed.calculating && closed.closed, `[${theme}] 4 MiB comparison can be closed while calculating`, `${closed.ms.toFixed(1)} ms`)
  await page.evaluate(async () => {
    window.revisionStart = performance.now()
    ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'revisionPreview', noteId: 'n1', index: 0 })
  })
  await dialog.getByText('Large changes are shown as whole text rather than line-by-line.').waitFor({ timeout: 15000 })
  const elapsed = await page.evaluate(() => performance.now() - window.revisionStart)
  const paged = await dialog.getByText(/^Page 1 of /).count()
  await dialog.getByRole('button', { name: 'Next page' }).click()
  report(paged === 1 && (await dialog.getByText(/^Page 2 of /).count()) === 1,
    `[${theme}] 4 MiB comparison returns a navigable result`, `${elapsed.toFixed(1)} ms`)
  await page.locator('#closeWorkspace').click()
  const roundtrip = await page.evaluate(async () => {
    const worker = new Worker('/src/workers/revisionDiff.ts', { type: 'module' })
    const before = ('a'.repeat(8191) + '😀\n').repeat(130)
    const after = ('b'.repeat(8191) + '😄\n').repeat(130)
    const result = await new Promise((resolve, reject) => {
      worker.onmessage = (event) => resolve(event.data)
      worker.onerror = reject
      worker.postMessage({ beforeTitle: '', afterTitle: '', beforeBody: before, afterBody: after })
    })
    worker.terminate()
    const blocks = result.pages.flatMap((sections) => sections.flatMap((section) => section.blocks))
    const text = (kind) => blocks.filter((block) => block.kind === kind).map((block) => block.text).join('')
    const validBoundaries = blocks.every(({ text }) => {
      const first = text.charCodeAt(0), last = text.charCodeAt(text.length - 1)
      return !(first >= 0xdc00 && first <= 0xdfff) && !(last >= 0xd800 && last <= 0xdbff)
    })
    return result.coarse && text('removed') === before + '\n' && text('added') === after + '\n' &&
      result.fullPages.join('') === before && validBoundaries
  })
  report(roundtrip, `[${theme}] paginated changes preserve all text and Unicode boundaries`)
  const similar = await page.evaluate(async () => {
    const worker = new Worker('/src/workers/revisionDiff.ts', { type: 'module' })
    const lines = Array.from({ length: 500 }, (_, i) => `line ${i + 1} ${'x'.repeat(8000)}`)
    const before = lines.join('\n')
    const after = [...lines.slice(0, -1), 'changed final line'].join('\n')
    const start = performance.now()
    const result = await new Promise((resolve, reject) => {
      worker.onmessage = (event) => resolve(event.data)
      worker.onerror = reject
      worker.postMessage({ beforeTitle: '', afterTitle: '', beforeBody: before, afterBody: after })
    })
    worker.terminate()
    const blocks = result.pages.flatMap((sections) => sections.flatMap((section) => section.blocks))
    const text = (kind) => blocks.filter((block) => block.kind === kind).map((block) => block.text).join('')
    return { precise: !result.coarse && result.pages[0][0].line === 498 &&
      text('removed').includes('line 500') && text('added').includes('changed final line') &&
      !text('same').includes('line 1 '), ms: performance.now() - start }
  })
  report(similar.precise, `[${theme}] mostly unchanged large notes retain a precise, compact diff`, `${similar.ms.toFixed(1)} ms`)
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

async function open(page, c) {
  await page.evaluate(
    async ([state]) => {
      const modal = await import('/src/stores/modalStore.ts')
      const store = modal.useModalStore()
      if (state.quick) store.openQuick()
      else store.open(state)
    },
    [c[1]],
  )
  await page.waitForSelector('dialog[open]', { timeout: 5000 })
  await page.waitForTimeout(150)
}

async function openCount(page) {
  return page.locator('dialog[open]').count()
}

async function inspect(page) {
  return page.evaluate(() => {
    const dialog = [...document.querySelectorAll('dialog[open]')].pop()
    const rect = dialog.getBoundingClientRect()
    const active = document.activeElement
    const footer = dialog.querySelector('.modal-footer')
    const buttons = footer
      ? [
          ...footer.querySelectorAll(
            ':scope > button, .modal-footer-actions > button',
          ),
        ]
      : []
    const scrollers = [...dialog.querySelectorAll('*'), dialog].filter((el) => {
      const s = getComputedStyle(el)
      return (
        /(auto|scroll)/.test(s.overflowY) &&
        el.scrollHeight > el.clientHeight + 1
      )
    })
    const footerRect = footer?.getBoundingClientRect()
    return {
      id: dialog.id,
      title: dialog.querySelector('h2')?.textContent?.trim() ?? '',
      icon: Boolean(dialog.querySelector('.ui-icon, #workspaceIcon')),
      close: Boolean(
        dialog.querySelector(
          '#closeWorkspace, .icon-button, [aria-label="Close"]',
        ),
      ),
      focusInside: Boolean(
        active && dialog.contains(active) && active !== dialog,
      ),
      focusTag: active
        ? `${active.tagName.toLowerCase()}${active.id ? '#' + active.id : ''}`
        : '',
      selection:
        active instanceof HTMLInputElement
          ? active.selectionEnd - active.selectionStart
          : 0,
      rect: {
        top: rect.top,
        bottom: rect.bottom,
        left: rect.left,
        right: rect.right,
      },
      fits:
        rect.top >= -1 &&
        rect.bottom <= innerHeight + 1 &&
        rect.left >= -1 &&
        rect.right <= innerWidth + 1,
      footerVisible: footerRect
        ? footerRect.bottom <= innerHeight + 1 && footerRect.top >= 0
        : null,
      footer: buttons.map((b) => ({
        text: b.textContent.trim(),
        cls: b.className,
      })),
      cancelFirst: buttons.length
        ? /^cancel$/i.test(buttons[0].textContent.trim())
        : null,
      scrollers: scrollers.map((el) => el.id || el.className || el.tagName),
      overflowing: dialog.scrollHeight > dialog.clientHeight + 1,
    }
  })
}

const notebookStub = `
const now=Date.now();
const note=(id,notebookId,title,extra={})=>({id,notebookId,title,body:'text of '+title,tags:[],status:'Active',updatedAt:now,...extra});
const lib={
 notebooks:[{id:'inbox',name:'Inbox'},{id:'projects',name:'Projects'},{id:'website',name:'Website',parentId:'projects',icon:'🌐'},{id:'empty',name:'Archive'}],
 notes:[note('a','inbox','Draft idea'),note('z','inbox','Unread by agent',{updatedAt:now-5,agentUnread:true}),note('b','website','Landing'),note('c','website','Pricing',{updatedAt:now-1}),note('d','website','Old',{deletedAt:now}),note('e','projects','Roadmap')],
 templates:[]};
const keys={newNote:'Ctrl+N',templates:'Ctrl+T',quick:'Ctrl+K',settings:'Ctrl+,',preview:'Ctrl+E',split:'Ctrl+P',sidebar:'Ctrl+/',focus:'Ctrl+Shift+D',search:'Ctrl+F'};
const settings={order:'updated-desc',fontSize:14,previewFontSize:14,fontFamily:'mono',fontWeight:'400',lineHeight:1.6,wrap:true,statusBars:true,
 shortcuts:{...Object.fromEntries(Object.entries(keys).map(([id,k])=>[id,{context:'global',keys:k}])),goToNotebook:{context:'global',keys:''}}};
window.noteCalls=[];
const inBook=(id)=>id==='projects'?['projects','website']:[id];
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
  if(api==='LibraryAPI') window.noteCalls.push({method:m,args});
  if(m==='LoadLibrary') return {data:structuredClone(lib)};
  if(m==='SearchNotes') return {data:lib.notes.filter((n)=>!n.deletedAt&&(!args[0].notebookId||inBook(args[0].notebookId).includes(n.notebookId)))};
  if(m==='SaveNoteEdit'){const found=lib.notes.find((n)=>n.id===args[0].id);Object.assign(found,args[0].edit,{updatedAt:found.updatedAt+1});return {data:{note:structuredClone(found)}}}
  if(m==='MoveNote'){const found=lib.notes.find((n)=>n.id===args[0].id);found.notebookId=args[0].notebookId;return {data:structuredClone(found)}}
  if(m==='GetWorkspaceSettings') return {data:structuredClone(settings)};
  if(m==='UpdateWorkspaceSettings'){
    const next=args[0].patch.shortcuts;
    if(next){
      const used=Object.values(next).filter((b)=>b.keys).map((b)=>b.context+'|'+b.keys);
      if(new Set(used).size!==used.length) throw JSON.stringify({code:'settings:shortcuts:invalid',message:'Use unique Ctrl shortcuts. Standard editing shortcuts are reserved.'});
      settings.shortcuts=structuredClone(next);
    }
    return {data:structuredClone(settings)};
  }
  if(m==='ListTemplates'||m==='ListNotebookTemplates'||m==='Status'||m==='ListBacklinks') return {data:[]};
  if(m==='IndexStatus'||m==='RenderNote') return {data:''};
  if(m==='GetOnboarding'||m==='UpdateOnboarding') return {data:{hidden:true,completed:[]}};
  if(m==='GetUIState') return {data:{}};
  if(m==='Get'||m==='Load'||m==='State') return {};
  return {data:{}}}})})});
window.runtime=new Proxy({},{get:()=>()=>{}});
`

const paletteState = (page) =>
  page.evaluate(() => ({
    open: Boolean(document.querySelector('#quickDialog[open]')),
    query: document.querySelector('#quickQuery')?.value ?? null,
    caret: document.querySelector('#quickQuery')?.selectionStart ?? null,
    focused: document.activeElement?.id === 'quickQuery',
    kinds: [...new Set([...document.querySelectorAll('#quickResults .quick-kind')].map((item) => item.textContent))],
    labels: [...document.querySelectorAll('#quickResults .quick-label')].map((item) => item.textContent.trim()),
    selected: document.querySelector('#quickResults [aria-selected="true"] .quick-label')?.textContent.trim() ?? null,
    title: document.querySelector('#scopeTitle')?.textContent.trim(),
  }))

const onlyNotebooks = (state) =>
  state.open && state.query === '/' && state.caret === 1 && state.focused && state.kinds.join() === 'Notebook'

async function openNotebookPage(browser, theme) {
  const context = await browser.newContext({ viewport: normalViewport, colorScheme: theme })
  await context.addInitScript(notebookStub)
  const page = await context.newPage()
  const errors = []
  page.on('pageerror', (e) => errors.push(e.message))
  await page.goto(url)
  await page.locator('.note-item').first().waitFor()
  return { context, page, errors }
}

async function saveNotebookShortcut(page, keys) {
  await page.evaluate(async () =>
    (await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences', tab: 'keyboard' }),
  )
  const field = page.locator('.shortcut-field', { hasText: 'Go to Notebook…' }).locator('input')
  const before = await field.inputValue()
  await field.fill(keys)
  await page.locator('#saveShortcuts').click()
  await page.waitForTimeout(250)
  const message = await page.locator('#themeMessage').innerText()
  const after = await field.inputValue()
  await page.locator('#closeSettings').click()
  await page.locator('#settingsDialog').waitFor({ state: 'detached' })
  return { before, after, message }
}

async function checkGoToNotebook(browser, theme) {
  const { context, page, errors } = await openNotebookPage(browser, theme)
  const start = await paletteState(page)

  await page.keyboard.press('Control+/')
  await page.waitForTimeout(300)
  await page.locator('#openAppMenuFromList').click()
  await page.getByRole('menuitem', { name: 'Navigate' }).hover()
  const entries = await page.getByRole('menuitem').allInnerTexts()
  const order = entries.map((text) => text.trim())
  await page.getByRole('menuitem', { name: 'Go to Notebook…' }).click()
  await page.waitForTimeout(150)
  const fromMenu = await paletteState(page)
  report(
    onlyNotebooks(fromMenu) && order.indexOf('Go to Notebook…') === order.indexOf('Quick Open…') + 1,
    `[${theme}] Navigate > Go to Notebook opens the notebooks with the sidebar hidden`,
    JSON.stringify(fromMenu),
  )

  await page.keyboard.press('Escape')
  const closed = await paletteState(page)
  report(
    !closed.open && closed.title === start.title,
    `[${theme}] Esc closes the notebook search and keeps the list`,
    closed.title,
  )

  await page.keyboard.press('Control+k')
  const reopened = await paletteState(page)
  await page.locator('#quickQuery').fill('>go to notebook')
  await page.keyboard.press('Enter')
  await page.waitForTimeout(150)
  const fromPalette = await paletteState(page)
  await page.keyboard.press('Escape')
  report(
    reopened.query === '' && onlyNotebooks(fromPalette),
    `[${theme}] the command in the palette switches it to notebooks`,
    JSON.stringify(fromPalette),
  )

  const unused = await saveNotebookShortcut(page, 'Ctrl+K')
  report(
    unused.before === '' && unused.message.includes('Use unique Ctrl shortcuts') && unused.after === '',
    `[${theme}] a saved profile has no notebook shortcut and a used one is rejected`,
    JSON.stringify(unused),
  )
  const assigned = await saveNotebookShortcut(page, 'Ctrl+Shift+O')
  await page.keyboard.press('Control+Shift+O')
  await page.waitForTimeout(150)
  const byShortcut = await paletteState(page)
  await page.keyboard.press('Escape')
  report(
    assigned.message === 'Shortcuts saved.' && onlyNotebooks(byShortcut),
    `[${theme}] an assigned shortcut opens the notebooks`,
    `${assigned.message} ${JSON.stringify(byShortcut)}`,
  )
  report(errors.length === 0, `[${theme}] go to notebook has no page errors`, errors.slice(0, 2).join('; '))
  await context.close()
}

const notebookRows = (page) =>
  page.evaluate(() =>
    [...document.querySelectorAll('#quickResults .quick-result')].map((row) => ({
      name: row.querySelector('.quick-label').textContent.trim(),
      path: row.querySelector('.quick-detail')?.textContent.trim(),
      count: row.querySelector('.quick-count')?.textContent.trim(),
      icon: Boolean(row.querySelector('.quick-label .lucide-icon, .quick-label .book-icon, .quick-label .ui-icon')),
    })),
  )

async function pickNotebook(page, name, key = 'Enter') {
  await page.keyboard.press('Control+Shift+O')
  await page.locator('#quickQuery').fill(`/${name}`)
  await page.keyboard.press(key)
  await page.waitForTimeout(350)
}

const listState = (page) =>
  page.evaluate(async () => {
    const list = (await import('/src/composables/useNoteList.ts')).useNoteList()
    return {
      title: document.querySelector('#scopeTitle')?.textContent.trim(),
      editor: document.querySelector('#title')?.value ?? null,
      cards: [...document.querySelectorAll('.note-item-title')].map((item) => item.textContent.trim()),
      workspace: list.workspaceId.value,
      paletteOpen: Boolean(document.querySelector('#quickDialog[open]')),
      moves: window.noteCalls.filter((call) => call.method === 'MoveNote').map((call) => call.args[0]),
      read: window.noteCalls.filter((call) => call.method === 'MarkNoteAgentUnread').length,
      unread: document.querySelector('#unreadCount')?.textContent.trim(),
    }
  })

async function checkNotebookRows(browser, theme) {
  const { context, page, errors } = await openNotebookPage(browser, theme)
  await saveNotebookShortcut(page, 'Ctrl+Shift+O')
  await page.keyboard.press('Control+/')
  await page.keyboard.press('Control+Shift+O')
  const rows = await notebookRows(page)
  const website = rows.find((row) => row.name.endsWith('Website'))
  const archive = rows.find((row) => row.name === 'Archive')
  report(
    website?.path === 'Projects › Website' && website.count === '2' && website.icon && archive?.count === '0' && archive.icon,
    `[${theme}] notebook rows show icon, path and note count`,
    JSON.stringify(rows),
  )
  const hint = await page.locator('#quickDialog .dialog-hint').last().innerText()
  report(
    ['Enter Open', 'Ctrl+Enter Workspace', 'Shift+Enter Move note'].every((part) => hint.includes(part)),
    `[${theme}] the footer lists the notebook keys`,
    hint,
  )

  await page.locator('#quickQuery').fill('/proj')
  const filtered = await paletteState(page)
  report(
    filtered.labels.join('|') === 'Projects|🌐 Website' && filtered.selected === 'Projects',
    `[${theme}] notebooks filter by name first and then by path`,
    JSON.stringify(filtered.labels),
  )
  await page.locator('#quickQuery').fill('proj')
  const general = await paletteState(page)
  report(
    general.labels.includes('Projects') && !general.labels.includes('🌐 Website'),
    `[${theme}] the general search does not match notebook paths`,
    JSON.stringify(general.labels),
  )
  await page.locator('#quickQuery').fill('draft')
  await page.keyboard.press('Shift+Enter')
  await page.waitForTimeout(350)
  const note = await listState(page)
  report(
    !note.paletteOpen && note.editor === 'Draft idea' && note.moves.length === 0,
    `[${theme}] Shift+Enter on a note opens it like Enter`,
    JSON.stringify(note),
  )

  await pickNotebook(page, 'website')
  const opened = await listState(page)
  report(
    !opened.paletteOpen && opened.title === 'Website' && opened.cards.join('|') === 'Landing|Pricing',
    `[${theme}] Enter opens the notebook in the list`,
    JSON.stringify(opened),
  )
  await pickNotebook(page, 'projects', 'Control+Enter')
  const workspace = await listState(page)
  report(
    !workspace.paletteOpen && workspace.workspace === 'projects',
    `[${theme}] Ctrl+Enter opens the notebook as a workspace`,
    JSON.stringify(workspace),
  )
  report(errors.length === 0, `[${theme}] notebook rows have no page errors`, errors.slice(0, 2).join('; '))
  await context.close()
}

async function checkMoveFromSearch(browser, theme) {
  const { context, page, errors } = await openNotebookPage(browser, theme)
  await saveNotebookShortcut(page, 'Ctrl+Shift+O')
  await pickNotebook(page, 'inbox')
  await page.locator('.note-item', { hasText: 'Draft idea' }).click()
  await page.waitForTimeout(200)
  const before = await listState(page)
  await pickNotebook(page, 'website', 'Shift+Enter')
  const moved = await listState(page)
  report(
    !moved.paletteOpen && moved.title === 'Inbox' && moved.editor === 'Draft idea' &&
      JSON.stringify(moved.moves) === JSON.stringify([{ id: 'a', notebookId: 'website' }]) &&
      moved.cards.join('|') === 'Unread by agent',
    `[${theme}] Shift+Enter moves the open note and keeps it open`,
    JSON.stringify(moved),
  )
  report(
    moved.read === before.read && moved.unread === before.unread && moved.unread === '1',
    `[${theme}] moving from the search marks no unread note as read`,
    JSON.stringify({ before: before.unread, after: moved.unread, calls: moved.read }),
  )
  await page.locator('.cm-content').click()
  await page.keyboard.type('still here ')
  await page.waitForTimeout(1500)
  const saved = await listState(page)
  const saves = await page.evaluate(() => window.noteCalls.filter((call) => call.method === 'SaveNoteEdit').length)
  report(
    saves > 0 && saved.editor === 'Draft idea' && saved.read === 0,
    `[${theme}] the moved note stays open after it is edited and saved`,
    JSON.stringify({ saves, editor: saved.editor, read: saved.read }),
  )

  await pickNotebook(page, 'archive')
  await pickNotebook(page, 'website', 'Shift+Enter')
  const none = await listState(page)
  report(
    none.paletteOpen && none.editor === null && none.moves.length === 1,
    `[${theme}] Shift+Enter without an open note does nothing`,
    JSON.stringify(none),
  )
  await page.keyboard.press('Escape')
  for (const collection of ['#openTrash', '#openTemplates']) {
    await page.locator(collection).click()
    await page.waitForTimeout(250)
    const notice = await page.getByText('Notes in the trash are deleted after 30 days.').count()
    report(notice === (collection === '#openTrash' ? 1 : 0), `[${theme}] Trash retention notice is scoped to Trash`)
    await pickNotebook(page, 'website', 'Shift+Enter')
    const inside = await listState(page)
    report(
      inside.paletteOpen && inside.moves.length === 1,
      `[${theme}] Shift+Enter does nothing from ${collection}`,
      JSON.stringify(inside.moves),
    )
    await page.keyboard.press('Escape')
  }
  report(errors.length === 0, `[${theme}] moving from the search has no page errors`, errors.slice(0, 2).join('; '))
  await context.close()
}

async function checkDefaultCoreUrl(browser) {
  const context = await browser.newContext({ viewport: normalViewport })
  await context.addInitScript(stub)
  const page = await context.newPage()
  await page.goto(url)
  await page.waitForSelector('#app', { timeout: 10000 })
  await page.evaluate(async () => {
    window.__coreUrl = 'http://127.0.0.1:18080'
    ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences', tab: 'profile' })
  })
  await page.locator('#accountAdvanced').evaluate((node) => { node.open = true })
  await page.locator('#useDefaultCoreUrl').waitFor()
  const shown = await page.locator('#useDefaultCoreUrl').innerText()
  await page.evaluate(() => { window.__failSignIn = true })
  await page.locator('#accountSignIn').click()
  await page.locator('#accountError').waitFor()
  const accountError = await page.locator('#accountError').innerText()
  const advancedError = await page.locator('#themeMessage').count()
  const toast = await page.locator('.notice-warning').count()
  await page.locator('#useDefaultCoreUrl').click()
  await page.waitForTimeout(200)
  const restored = await page.locator('#accountCoreUrl').inputValue()
  const saved = await page.evaluate(() => window.__savedCore)
  const hidden = await page.locator('#useDefaultCoreUrl').count()
  report(
    shown.trim() === 'Use default' && restored === 'https://api.dotnoteapp.com' && saved === '' && hidden === 0,
    'Use default restores the default Core URL',
    `${shown} ${restored} ${saved} ${hidden}`,
  )
  report(
    accountError.includes('Could not reach Dotnote Cloud') && advancedError === 0 && toast === 0,
    'Profile shows the sign-in error once',
    `${accountError} ${advancedError} ${toast}`,
  )
  await page.evaluate(async () => {
    window.__coreUrl = 'https://api.dotnoteapp.com'
    ;(await import('/src/stores/modalStore.ts')).useModalStore().close()
  })
  await page.locator('#settingsDialog').waitFor({ state: 'detached' })
  await page.evaluate(async () => {
    ;(await import('/src/stores/modalStore.ts')).useModalStore().open({ kind: 'preferences', tab: 'profile' })
  })
  await page.locator('#accountAdvanced').evaluate((node) => { node.open = true })
  const absent = await page.locator('#useDefaultCoreUrl').count()
  report(absent === 0, 'Use default stays hidden for the default Core URL', String(absent))
  await context.close()
}

async function main() {
  const vite = spawn(process.execPath, [viteBin, '--port', port, '--strictPort'], {
    stdio: 'ignore',
  })
  const stop = () => vite.kill()
  process.on('exit', stop)
  try {
    await waitForServer()
    mkdirSync(shots, { recursive: true })
    const browser = await chromium.launch({ executablePath: chromePath() })
    await checkDefaultCoreUrl(browser)
    for (const theme of ['light', 'dark']) {
      const context = await browser.newContext({
        viewport: normalViewport,
        colorScheme: theme,
      })
      await context.addInitScript(stub)
      const page = await context.newPage()
      const errors = []
      page.on('pageerror', (e) => errors.push(e.message))
      await page.goto(url)
      await page.waitForSelector('#app', { timeout: 10000 })
      await page.waitForTimeout(600)
      await page.evaluate(`(${seed})('${theme}')`)
      await page.waitForTimeout(300)
      const banner = await page.evaluate(
        () =>
          document
            .querySelector('.notice, .error, [role="alert"]')
            ?.textContent?.trim() ?? '',
      )
      const cards = await page.locator('.note-item').count()
      report(
        !banner && cards > 0,
        `[${theme}] mock data renders`,
        `${cards} notes ${banner}`,
      )
      await page.evaluate((t) => {
        document.documentElement.dataset.theme = t
      }, theme)

      await checkNotices(page, theme)
      await checkDialogNotices(page, theme)

      for (const [selector, internal, expected, suffix] of [
        ['.note-item', 'application/x-dotnote-note', /^\[.+\]\(dotnote:[\w-]+\)$/, (id) => `](dotnote:${id})`],
        ['.book-row', 'application/x-dotnote-notebook', /^.+ \([\w-]+\)$/, (id) => ` (${id})`],
      ]) {
        const payload = await page.locator(selector).first().evaluate((element, mime) => {
          const data = new DataTransfer()
          element.dispatchEvent(new DragEvent('dragstart', { dataTransfer: data, bubbles: true }))
          return { plain: data.getData('text/plain'), uri: data.types.includes('text/uri-list'), id: data.getData(mime) }
        }, internal)
        report(expected.test(payload.plain) && !payload.uri && Boolean(payload.id) && payload.plain.endsWith(suffix(payload.id)),
          `[${theme}] ${selector} drag offers plain text and preserves internal MIME`, JSON.stringify(payload))
      }

      const cards2 = page.locator('.note-item')
      const highlighted = () =>
        page.evaluate(() => {
          const probe = document.createElement('i')
          probe.style.background = 'var(--selected)'
          document.body.append(probe)
          const color = getComputedStyle(probe).backgroundColor
          probe.remove()
          return [...document.querySelectorAll('.note-item')]
            .map((card, i) => (getComputedStyle(card).backgroundColor === color ? i : -1))
            .filter((i) => i >= 0)
            .join()
        })
      const expectCards = async (want, label) => {
        const got = await highlighted()
        report(got === want, `[${theme}] ${label}`, got)
      }
      await cards2.nth(1).click()
      await expectCards('1', 'click highlights only the open note')
      await cards2.nth(3).click({ modifiers: ['Shift'] })
      await expectCards('1,2,3', 'Shift+click selects the range from the open note')
      await cards2.nth(3).click({ modifiers: ['Control'] })
      await expectCards('1,2', 'Ctrl+click removes the highlight')
      await cards2.nth(0).click()
      await expectCards('0', 'plain click clears the multiple selection')
      for (const selector of ['.book-row', '.all-nav']) {
        const row = page.locator(selector).first()
        await (selector === '.book-row' ? row.locator('.book-select') : row).click()
        await row.hover()
        const same = await row.evaluate((element) => {
          const probe = document.createElement('i')
          probe.style.background = 'var(--nav-selected)'
          element.closest('.sidebar').append(probe)
          const color = getComputedStyle(probe).backgroundColor
          probe.remove()
          const inner = element.querySelector('.book-select')
          return (
            getComputedStyle(element).backgroundColor === color &&
            (!inner || getComputedStyle(inner).backgroundColor === 'rgba(0, 0, 0, 0)')
          )
        })
        report(same, `[${theme}] ${selector} stays selected while hovered`)
      }

      const appMenu = page.getByRole('button', { name: 'Application menu' })
      const view = page.getByRole('menuitem', { name: 'View', exact: true })
      for (const [toggle, replacement, option] of [
        ['#toggleSidebar', 'openAppMenuFromList', 'Toggle Sidebar'],
        ['#toggleFocus', 'openAppMenuFromEditor', 'Toggle Focus Mode'],
      ]) {
        await page.locator(toggle).click()
        await page.locator(`#${replacement}`).waitFor()
        report(
          (await appMenu.count()) === 1 &&
            (await appMenu.getAttribute('id')) === replacement,
          `[${theme}] application menu moves to ${replacement}`,
        )
        await appMenu.click()
        await view.hover()
        await page.getByRole('menuitem', { name: option, exact: true }).click()
        await page.locator('#openAppMenu').waitFor()
        report(
          (await appMenu.getAttribute('aria-expanded')) === 'false',
          `[${theme}] ${option} restores the sidebar menu`,
        )
      }

      for (const c of cases) {
        const [name, , opts = {}] = c
        const label = `[${theme}] ${name}`
        await page.setViewportSize(normalViewport)
        await open(page, c)
        const info = await inspect(page)
        await page.screenshot({ path: `${shots}/${name}-${theme}.png` })
        report(info.title.length > 0, `${label} title`, info.title)
        if (!opts.special || name === 'preferences')
          report(info.icon, `${label} header icon`)
        report(info.close || name === 'quickOpen', `${label} × button`)
        report(info.focusInside, `${label} initial focus`, info.focusTag)
        if (opts.selectsInput)
          report(
            info.selection > 0 || name === 'notebookName',
            `${label} input selected`,
          )
        if (info.cancelFirst !== null && !opts.special)
          report(
            info.cancelFirst || info.footer.length === 1,
            `${label} footer Cancel left`,
            info.footer.map((b) => b.text).join(' | '),
          )
        if (opts.confirm) {
          const last = info.footer[info.footer.length - 1]
          report(
            Boolean(last && /danger/.test(last.cls)),
            `${label} destructive primary right`,
          )
        }

        await page.mouse.click(5, 5)
        await page.waitForTimeout(120)
        report(
          (await openCount(page)) === 1,
          `${label} outside click keeps open`,
        )
        if ((await openCount(page)) === 0) await open(page, c)

        await page.keyboard.press('Escape')
        await page.waitForTimeout(150)
        report((await openCount(page)) === 0, `${label} Escape closes`)

        if (name !== 'quickOpen') {
          await open(page, c)
          const close = page
            .locator('dialog[open]')
            .last()
            .locator('#closeWorkspace, [aria-label="Close"], .icon-button')
            .first()
          if (await close.count()) {
            await close.click()
            await page.waitForTimeout(150)
            report((await openCount(page)) === 0, `${label} × closes`)
          } else report(false, `${label} × closes`, 'no button')
        }

        await page.setViewportSize(lowViewport)
        await open(page, c)
        await page.waitForTimeout(100)
        const low = await inspect(page)
        await page.screenshot({ path: `${shots}/${name}-${theme}-low.png` })
        report(
          low.fits,
          `${label} fits ${lowViewport.width}x${lowViewport.height}`,
          JSON.stringify(low.rect),
        )
        if (low.footerVisible !== null)
          report(low.footerVisible, `${label} footer visible when short`)
        report(!low.overflowing, `${label} no dialog-level scroll`)
        await page.keyboard.press('Escape')
        await page.waitForTimeout(100)
        if (await openCount(page))
          await page.evaluate(async () =>
            (await import('/src/stores/modalStore.ts')).useModalStore().close(),
          )
      }

      await page.setViewportSize(normalViewport)
      for (const c of cases.filter((x) => x[2]?.select)) {
        const label = `[${theme}] ${c[0]} select`
        await open(page, c)
        const dialog = page.locator('dialog[open]').last()
        const box = dialog.getByRole('combobox').first()
        try {
          await box.click({ timeout: 3000 })
          const options = page.locator('.dn-select-option')
          await options.nth(1).waitFor({ timeout: 2000 })
          const inside = await page.evaluate(() => {
            const panel = document.querySelector('.dn-select-panel')
            return Boolean(panel?.closest('dialog'))
          })
          const before = await box.innerText()
          const texts = await options.allInnerTexts()
          const pick = options.nth(
            Math.max(
              0,
              texts.findIndex((t) => t.trim() !== before.trim()),
            ),
          )
          const want = await pick.innerText()
          await pick.click({ timeout: 3000 })
          await page.waitForTimeout(150)
          const after = await box.innerText()
          report(
            inside && after === want && after !== before,
            label,
            `${before} -> ${after}`,
          )
        } catch (error) {
          report(false, label, String(error.message).split('\n')[0])
        }
        await page.screenshot({ path: `${shots}/${c[0]}-select-${theme}.png` })
        await page.evaluate(async () =>
          (await import('/src/stores/modalStore.ts')).useModalStore().close(),
        )
        await page.waitForTimeout(100)
      }

      await open(page, ['terminal', { kind: 'preferences', tab: 'integrations' }])
      const terminalCheck = page.locator('#terminalEnabled')
      report(!(await terminalCheck.isChecked()), `[${theme}] terminal commands start disabled`)
      await terminalCheck.check()
      report(await terminalCheck.isChecked(), `[${theme}] terminal commands can be enabled`)
      await terminalCheck.uncheck()
      report(!(await terminalCheck.isChecked()), `[${theme}] terminal commands can be disabled`)
      await page.evaluate(() => (window.rejectTerminal = true))
      await terminalCheck.click()
      await page.waitForFunction(async () => (await import('/src/stores/uiStore.ts')).useUiStore().error === 'Could not save the setting.')
      await page.waitForTimeout(50)
      report(!(await terminalCheck.isChecked()), `[${theme}] a failed save leaves the terminal setting as stored`)
      await page.evaluate(async () => {
        window.rejectTerminal = false
        ;(await import('/src/stores/uiStore.ts')).useUiStore().error = ''
      })
      await terminalCheck.check()
      await page.evaluate(async () =>
        (await import('/src/stores/modalStore.ts')).useModalStore().close(),
      )
      await open(page, ['codeEditor', { kind: 'preferences', tab: 'editor' }])
      await page.locator('#codeLinkEditor').waitFor()
      report(await page.locator('#codeLinkEditor').isVisible(), `[${theme}] code editor preferences coexist with terminal commands`)
      await page.evaluate(async () =>
        (await import('/src/stores/modalStore.ts')).useModalStore().close(),
      )
      await open(page, ['terminalAgain', { kind: 'preferences', tab: 'integrations' }])
      report(await page.locator('#terminalEnabled').isChecked(), `[${theme}] terminal setting survives visiting code editor preferences`)
      await page.locator('#terminalEnabled').uncheck()
      await page.evaluate(async () =>
        (await import('/src/stores/modalStore.ts')).useModalStore().close(),
      )

      for (const [profile, keys, newNote] of [
        ['free', 'Ctrl+Shift+A', 'Ctrl+N'],
        ['taken', '', 'Ctrl+Shift+A'],
      ]) {
        await page.evaluate(
          async ([keys, newNote]) => {
            const { useSettings } = await import('/src/composables/useSettings.ts')
            const { useUiStore } = await import('/src/stores/uiStore.ts')
            useUiStore().focus = false
            document.activeElement?.blur()
            window.noteCalls = []
            useSettings().shortcuts.value = {
              newNote: { context: 'global', keys: newNote },
              reviewProposals: { context: 'global', keys },
            }
          },
          [keys, newNote],
        )
        await page.keyboard.press('Control+Shift+A')
        await page.waitForTimeout(200)
        const title = await page.evaluate(
          () => document.querySelector('dialog[open] h2')?.textContent ?? '',
        )
        const creates = await page.evaluate(
          () => window.noteCalls.filter(({ method }) => method === 'CreateNote').length,
        )
        report(
          profile === 'free' ? title === 'Agent proposals' && creates === 0 : !title && creates === 1,
          `[${theme}] proposal shortcut on a profile with the combination ${profile}`,
          title,
        )
        await page.evaluate(async () =>
          (await import('/src/stores/modalStore.ts')).useModalStore().close(),
        )
        await page.waitForTimeout(100)
        await open(page, ['keys', { kind: 'preferences', tab: 'keyboard' }])
        const field = page
          .locator('.shortcut-field', { hasText: 'Review agent proposals' })
          .locator('input')
        report(
          (await field.inputValue()) === keys,
          `[${theme}] Preferences shows the proposal shortcut, ${profile}`,
          await field.inputValue(),
        )
        await page.evaluate(async () =>
          (await import('/src/stores/modalStore.ts')).useModalStore().close(),
        )
        await page.waitForTimeout(100)
      }
      await page.evaluate(async () => {
        const { useSettings } = await import('/src/composables/useSettings.ts')
        useSettings().shortcuts.value = {}
      })

      await page.evaluate(async () => {
        const { createApp, h, ref } =
          await import('/node_modules/.vite/deps/vue.js')
        const ModalForm = (await import('/src/components/modals/ModalForm.vue'))
          .default
        const TagInput = (await import('/src/components/editor/TagInput.vue'))
          .default
        const DnActionMenu = (
          await import('/src/components/common/DnActionMenu.vue')
        ).default
        const el = document.createElement('div')
        el.id = 'probe'
        document.body.append(el)
        const open = ref(false)
        const tags = ref(['plan'])
        const anchor = ref(null)
        createApp({
          render: () =>
            h(
              ModalForm,
              { title: 'Probe', icon: 'tag', onClose: () => el.remove() },
              {
                default: () => [
                  h(TagInput, {
                    tags: tags.value,
                    known: [
                      ['alpha', 3],
                      ['alps', 1],
                      ['beta', 2],
                    ],
                    onChange: (t) => (tags.value = t),
                  }),
                  h(
                    'button',
                    {
                      id: 'probeMenu',
                      type: 'button',
                      ref: (n) => (anchor.value = n),
                      onClick: () => (open.value = !open.value),
                    },
                    'Menu',
                  ),
                  open.value && anchor.value
                    ? h(DnActionMenu, {
                        anchor: anchor.value,
                        items: [
                          { label: 'One', action: () => (open.value = false) },
                          { label: 'Two', action: () => (open.value = false) },
                        ],
                        onClose: () => (open.value = false),
                      })
                    : null,
                ],
              },
            ),
        }).mount(el)
      })
      const probe = page.locator('dialog[open]', { hasText: 'Probe' })
      await probe.waitFor()
      const tagLabel = `[${theme}] TagInput in modal`
      const tagInput = probe.locator('input').first()
      await tagInput.evaluate((el) => el.focus())
      await page.keyboard.type('al')
      await page.waitForTimeout(150)
      const tagState = await page.evaluate(() => {
        const panel = document.querySelector('#tagSuggestions')
        if (!panel) return { found: false }
        const r = panel.getBoundingClientRect()
        const top = document.elementFromPoint(
          r.left + r.width / 2,
          r.top + r.height / 2,
        )
        return {
          found: true,
          inside: Boolean(panel.closest('dialog')),
          hit: panel.contains(top),
        }
      })
      await page.screenshot({ path: `${shots}/tag-input-${theme}.png` })
      report(
        tagState.found && tagState.inside && tagState.hit,
        tagLabel,
        JSON.stringify(tagState),
      )
      await page.keyboard.press('Enter')
      await page.waitForTimeout(100)
      const chips = await probe.locator('.note-tag').count()
      report(chips >= 2, `[${theme}] TagInput add`, `${chips} chips`)
      await page.keyboard.press('Escape')
      await page.waitForTimeout(100)
      const menuLabel = `[${theme}] DnActionMenu in modal`
      if (await page.locator('#probeMenu').count()) {
        await page.locator('#probeMenu').click()
        await page.waitForTimeout(150)
        const menuState = await page.evaluate(() => {
          const root = document.querySelector('.dn-action-root')
          if (!root) return { found: false }
          const r = root.getBoundingClientRect()
          const top = document.elementFromPoint(r.left + 5, r.top + 5)
          return {
            found: true,
            inside: Boolean(root.closest('dialog')),
            hit: root.contains(top),
          }
        })
        await page.screenshot({ path: `${shots}/action-menu-${theme}.png` })
        report(
          menuState.found && menuState.inside && menuState.hit,
          menuLabel,
          JSON.stringify(menuState),
        )
      } else report(false, menuLabel, 'probe closed')
      await page.locator('dialog[open]', { hasText: 'Probe' }).evaluate((dialog) => { dialog.close(); dialog.remove() })
      await page.evaluate(async () =>
        (await import('/src/stores/modalStore.ts')).useModalStore().close(),
      )
      await checkRevisions(page, theme)
      report(
        errors.length === 0,
        `[${theme}] no page errors`,
        errors.slice(0, 2).join('; '),
      )
      await context.close()
      await checkGoToNotebook(browser, theme)
      await checkNotebookRows(browser, theme)
      await checkMoveFromSearch(browser, theme)
    }
    await browser.close()
  } finally {
    stop()
  }
  const failed = results.filter((ok) => !ok).length
  console.log(
    `\n${results.length - failed}/${results.length} checks passed; screenshots in ${shots}`,
  )
  process.exit(failed ? 1 : 0)
}

main().catch((error) => {
  console.error(error)
  process.exit(1)
})
