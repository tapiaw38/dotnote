import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath = process.env.CHROME ?? readdirSync(cache).filter((n) => /^chromium-\d+$/.test(n)).sort().reverse().map((n) => join(cache, n, 'chrome-linux64/chrome')).find(existsSync)
const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage({ viewport: { width: 1300, height: 800 } })
  await page.addInitScript(() => {
    window.vimSaves = []
    const notes = [
      { id: 'n1', notebookId: 'b', title: 'Alpha', body: 'alpha\nbeta', tags: [], status: 'Active', updatedAt: 2 },
      { id: 'n2', notebookId: 'b', title: 'Beta', body: 'second' + '\nline'.repeat(200), tags: [], status: 'Active', updatedAt: 1 },
    ]
    const db = { notebooks: [{ id:'b', name:'Books' }, { id:'child', parentId:'b', name:'Child' }], notes }
    let settings = {order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',fontWeight:'normal',lineHeight:1.5,wrap:true,vimMode:true,shortcuts:{newNote:'Ctrl+N',templates:'Ctrl+T',quick:'Ctrl+K',settings:'Ctrl+,',preview:'Ctrl+E',split:'Ctrl+P',sidebar:'Ctrl+/',focus:'Ctrl+Shift+D',search:'Ctrl+F'}}
    let clip = ''
    window.go = new Proxy({}, { get: () => new Proxy({}, { get: () => new Proxy({}, { get: (_, m) => async (...args) => {
      if(m==='ListTemplates'||m==='ListNotebookTemplates') return {data:[]};
  if(m==='IndexStatus') return {data:''};
  if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
  if (m === 'DuplicateNote') { window.duplicated = (window.duplicated ?? 0) + 1; return null }
      if (m === 'LoadLibrary') return {data:JSON.parse(JSON.stringify(db))}
      if (m === 'SearchNotes') return {data:notes}
      if (m === 'GetWorkspaceSettings') return {data:settings}
      if (m === 'UpdateWorkspaceSettings') return {data: settings = {...settings, ...args[0].patch}}
      if (m === 'RenderNote') return {data:'<p>' + 'long preview '.repeat(5000) + '</p>'}
      if (m === 'GetUIState') return {data:{view:'split',noteId:'n1',sidebarHidden:false}}
      if (m === 'SaveNoteEdit') { window.vimSaves.push(args); if (window.vimSaveFail) throw JSON.stringify({code:'note:update:internal',message:'save failed'}); const note=notes.find(n=>n.id===args[0].id); Object.assign(note,args[0].edit ?? {}); return {data:{note,copy:null}} }
      if (m === 'UpdateNoteBody') return null
      if (m === 'Get'||m === 'Load'||m === 'State') return {}
      if(m==='GetUIState') return {data:{}};
  if(m==='Status') return {data:[]};
  return null
    }})})})
    window.runtime = new Proxy({ClipboardGetText:async()=>clip,ClipboardSetText:async(s)=>{clip=s;return true}}, {get:(o,p)=>p in o?o[p]:()=>()=>{}})
  })
  await page.goto(server.resolvedUrls.local[0])
  await page.locator('.vim-mode-indicator').waitFor({ state: 'attached' })
  const editor = page.locator('.cm-content')
  await editor.click()
  const ex = async (text) => { await page.keyboard.press('Escape'); await page.keyboard.type(':'+text); await page.keyboard.press('Enter'); await page.waitForTimeout(250) }
  await ex('n')
  await page.waitForTimeout(300)
  assert.equal(await page.locator('.note-item.active, .note-item.selected').count() > 0, true)
  const content = await editor.innerText()
  assert.ok(content.includes('second'), content)
  await editor.focus()
  await ex('prev')
  assert.ok((await editor.innerText()).includes('alpha'))
  await editor.focus()
  await ex('side')
  await editor.focus()
  await ex('cmd split')
  await editor.focus()
  await ex('cmd missing-thing')
  await page.getByText('Unknown command: missing-thing').waitFor()
  await editor.focus()
  await page.keyboard.type('iX')
  await page.keyboard.press('Escape')
  await ex('write')
  assert.ok((await page.evaluate(() => window.vimSaves.length)) > 0, 'write flushes save')
  await page.evaluate(() => { window.vimSaveFail = true })
  await editor.focus()
  await page.keyboard.type('iZ')
  await page.keyboard.press('Escape')
  await ex('w')
  await page.getByText(/save failed/i).first().waitFor()
  await page.evaluate(() => { window.vimSaveFail = false })
  await editor.focus()
  await ex('preview')
  await page.locator('#preview').focus()
  const preview = page.locator('#preview')
  await page.keyboard.press('G')
  assert.ok(await preview.evaluate(e => e.scrollTop > 0))
  await page.keyboard.type('gg')
  assert.equal(await preview.evaluate(e => e.scrollTop), 0)
  await page.keyboard.type('j')
  assert.equal(await preview.evaluate(e => e.scrollTop), 30)
  await page.keyboard.type('k')
  assert.equal(await preview.evaluate(e => e.scrollTop), 0)
  await page.keyboard.press('G')
  const bottom = await preview.evaluate(e => e.scrollTop)
  await page.keyboard.press('Control+u')
  const half = await preview.evaluate(e => e.scrollTop)
  assert.ok(half < bottom)
  await page.keyboard.press('Control+b')
  assert.ok(await preview.evaluate(e => e.scrollTop) < half)
  await page.keyboard.press('Control+f')
  await page.locator('#previewFindInput').waitFor()
  await page.keyboard.press('Escape')
  await page.click('.view-switch button[aria-label="Split view"]')
  await page.locator('#noteList').focus()
  await page.keyboard.type('j')
  await page.waitForTimeout(300)
  assert.ok((await editor.innerText()).includes('second'))
  // The cursor tells the modes apart whatever shape is set for typing.
  const width = (selector) => page.locator(selector).first().evaluate(e => e.getBoundingClientRect().width)
  await editor.click()
  await page.keyboard.press('Escape')
  assert.ok(await width('.cm-fat-cursor') > 5, 'normal mode is a block')
  await page.keyboard.press('i')
  await page.waitForTimeout(150)
  assert.equal(await page.locator('.editor-host').getAttribute('data-cursor-style'), 'block')
  assert.equal(await width('.cm-cursor-primary'), 2, 'insert mode is a thin bar')
  await page.keyboard.press('Escape')
  // Ctrl+D scrolls for Vim and duplicates everywhere else.
  const duplicated = () => page.evaluate(() => window.duplicated ?? 0)
  const scrolled = () => page.locator('.cm-scroller').evaluate(e => e.scrollTop)
  await editor.click()
  await page.keyboard.press('Escape')
  await page.keyboard.type('gg')
  await page.keyboard.press('Control+d')
  await page.keyboard.press('Control+d')
  await page.waitForTimeout(200)
  assert.ok(await scrolled() > 0, 'normal mode scrolls')
  const mode = () => page.locator('.vim-mode-indicator').getAttribute('data-vim-mode')
  await page.keyboard.press('v')
  assert.equal(await mode(), 'visual', 'the indicator follows the mode after changing note')
  await page.keyboard.press('Control+d')
  // The first one closes the selection toolbar.
  await page.keyboard.press('Escape')
  await page.keyboard.press('Escape')
  assert.equal(await mode(), 'normal')
  await preview.focus()
  await preview.evaluate(e => { e.scrollTop = 0 })
  await page.keyboard.press('Control+d')
  assert.ok(await preview.evaluate(e => e.scrollTop) > 0, 'preview scrolls')
  assert.equal(await duplicated(), 0)
  await editor.focus()
  await page.keyboard.press('i')
  await page.keyboard.press('Control+d')
  await page.waitForTimeout(200)
  assert.equal(await duplicated(), 1, 'insert mode duplicates')
  await editor.focus()
  await page.keyboard.press('Escape')
  await page.locator('#noteList').focus()
  await page.keyboard.press('Control+d')
  await page.waitForTimeout(200)
  assert.equal(await duplicated(), 2, 'the list duplicates')
  await page.locator('#allNotes').focus()
  await page.keyboard.type('j')
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'unreadNotes')
  await page.keyboard.type('k')
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'allNotes')
  const book = page.getByRole('button', { name: 'Books', exact: true })
  await book.focus()
  const caret = page.getByRole('button', { name: 'Collapse Books' })
  await page.keyboard.type('h')
  await page.getByRole('button', { name: 'Expand Books' }).waitFor()
  await page.keyboard.type('l')
  await caret.waitFor()
  await page.click('#searchNotebooks')
  await page.locator('#filterNotebooks').focus()
  await page.keyboard.type('jklh')
  assert.equal(await page.locator('#filterNotebooks').inputValue(), 'jklh')
  await page.locator('#filterNotebooks').fill('')
  await page.locator('#allNotes').focus()
  await page.evaluate(() => { const menu = document.createElement('div'); menu.id = 'testMenu'; menu.setAttribute('role','menu'); document.body.append(menu) })
  await page.keyboard.type('j')
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'allNotes', 'open menu blocks Vim navigation')
  await page.evaluate(() => document.getElementById('testMenu').remove())
  await page.click('#openSettings')
  await page.getByRole('button', { name: 'Editing', exact: true }).click()
  await page.locator('#editorVimMappings').focus()
  await page.keyboard.type('jklh')
  assert.equal(await page.locator('#editorVimMappings').inputValue(), 'jklh')
  await page.locator('#editorVimMappings').fill('imap jj <Esc>\ninvalid line')
  await page.locator('#editorVimMappings').blur()
  await page.getByText('Invalid lines: 2').waitFor()
  await page.locator('#editorVimMode').uncheck()
  await page.waitForTimeout(250)
  await page.click('#closeSettings')
  await editor.click()
  assert.ok(await width('.cm-cursor-primary') > 5, 'without Vim the chosen shape is back')
  await page.keyboard.press('Control+d')
  await page.waitForTimeout(200)
  assert.equal(await duplicated(), 3, 'Vim off duplicates')
  await page.locator('#allNotes').focus()
  await page.keyboard.type('j')
  assert.equal(await page.evaluate(() => document.activeElement?.id), 'allNotes', 'Vim off leaves sidebar keys alone')
  console.log('PASS vim app ex and panel navigation')
} finally {
  await browser?.close()
  await server.close()
}
