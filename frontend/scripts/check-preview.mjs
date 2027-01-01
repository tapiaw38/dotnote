import assert from 'node:assert/strict'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { chromium } from 'playwright-core'
import { createServer } from 'vite'

const cache = join(homedir(), '.cache/ms-playwright')
const executablePath =
  process.env.CHROME ??
  (existsSync(cache)
    ? readdirSync(cache)
        .filter((name) => /^chromium-\d+$/.test(name))
        .sort()
        .reverse()
        .map((name) => join(cache, name, 'chrome-linux64/chrome'))
        .find(existsSync)
    : undefined)
const kinds = ['note', 'tip', 'important', 'warning', 'caution']
const syntaxHtml =
  '<p>text<sup id="dn-fnref:1"><a href="#dn-fn:1" class="footnote-ref" role="doc-noteref">1</a></sup> H<sub>2</sub>O <mark>key</mark></p>' +
  kinds
    .map(
      (kind) =>
        `<div class="md-alert md-alert-${kind}" role="note"><p class="md-alert-title">${kind}</p><p>body</p></div>`,
    )
    .join('') +
  '<p>filler</p>'.repeat(80) +
  '<div class="footnotes" role="doc-endnotes"><hr><ol><li id="dn-fn:1"><p>source <a href="#dn-fnref:1" class="footnote-backref" role="doc-backlink">↩︎</a></p></li></ol></div>'

const linksHtml =
  '<p><a href="https://example.com/a_(b)?q=~x!">web</a> <a href="mailto:me@example.com">mail</a> <a href="docs/guia.md">relative</a> <a href="/root">root</a> <a href="?q=1">query</a> <a href="//example.com/x">schemeless</a> <a href="ftp://example.com">ftp</a> <a href="">empty</a> <a href="https://example.com/img"><em>nested</em></a></p>'

const contrastOf = (page, selector) =>
  page.evaluate((selector) => {
    const context = document.createElement('canvas').getContext('2d')
    const paint = (color) => {
      context.fillStyle = color
      context.fillRect(0, 0, 1, 1)
    }
    const luminance = () => {
      const [r, g, b] = [...context.getImageData(0, 0, 1, 1).data].map((v) => {
        const c = v / 255
        return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
      })
      return 0.2126 * r + 0.7152 * g + 0.0722 * b
    }
    const title = document.querySelector(selector)
    const chain = []
    for (let node = title; node; node = node.parentElement) chain.unshift(node)
    paint('#fff')
    for (const node of chain) paint(getComputedStyle(node).backgroundColor)
    const behind = luminance()
    paint(getComputedStyle(title).color)
    const ink = luminance()
    return (Math.max(ink, behind) + 0.05) / (Math.min(ink, behind) + 0.05)
  }, selector)

async function assertTitleContrast(page, root, label) {
  for (const kind of kinds) {
    const ratio = await contrastOf(
      page,
      `${root} .md-alert-${kind} .md-alert-title`,
    )
    if (process.env.VERBOSE) console.log(label, kind, ratio.toFixed(2))
    assert.ok(ratio >= 4.5, `${label} ${kind} title contrast ${ratio}`)
  }
}

async function checkLinks(page, root, opens) {
  await page.evaluate(
    ([root, html]) => {
      document.querySelector(root).innerHTML = html
      window.opened = []
    },
    [root, linksHtml],
  )
  const start = page.url()
  const links = page.locator(`${root} a`)
  for (let index = 0; index < (await links.count()); index++) {
    const link = links.nth(index)
    if (!(await link.textContent())) continue
    await link.click()
    await link.click({ modifiers: ['Control'] })
    await link.click({ modifiers: ['Shift'] })
    await link.click({ button: 'middle' })
    await link.focus()
    await page.keyboard.press('Enter')
    for (const type of ['auxclick', 'dragstart', 'contextmenu'])
      assert.equal(
        await link.evaluate(
          (node, type) =>
            node.dispatchEvent(
              new MouseEvent(type, { bubbles: true, cancelable: true }),
            ),
          type,
        ),
        false,
        `${root} ${type} not held`,
      )
  }
  await page.waitForTimeout(200)
  assert.equal(page.url(), start)
  assert.equal(page.context().pages().length, 1)
  const opened = await page.evaluate(() => window.opened)
  const times = (address) => opened.filter((url) => url === address).length
  const expected = opens ? 4 : 0
  assert.equal(times('https://example.com/a_%28b%29?q=%7Ex%21'), expected)
  assert.equal(times('mailto:me@example.com'), expected)
  assert.equal(times('https://example.com/img'), expected)
  assert.equal(opened.length, expected * 3, `${opened}`)
}

async function checkTaskBullets(context, origin) {
  const page = await context.newPage()
  const html =
    '<ul><li id="plain">plain</li><li id="task"><input type="checkbox" class="md-task-check" disabled> task</li><li id="parent">parent<ul><li id="child">child</li><li id="nested"><input type="checkbox" class="md-task-check" disabled> nested</li></ul></li><li id="late">later <span><input type="checkbox" class="md-task-check" disabled></span></li></ul><ol><li id="num">numbered</li></ol>'
  await page.addInitScript((html) => {
    const note = {
      id: 'n',
      notebookId: 'b',
      title: 'Tasks',
      body: 'x',
      tags: [],
      status: 'Active',
      updatedAt: 1,
      createdAt: 1,
    }
    const answers = {
      LoadLibrary: { notebooks: [{ id: 'b', name: 'B' }], notes: [note] },
      SearchNotes: [note],
      ListTemplates: [],
      ListNotebookTemplates: [],
      IndexStatus: '',
      Status: [],
      GetUIState: { view: 'preview', noteId: 'n' },
      RenderNote: html,
    }
    window.go = new Proxy(
      {},
      {
        get: () =>
          new Proxy(
            {},
            {
              get: () =>
                new Proxy(
                  {},
                  {
                    get: (_, method) => async () => ({
                      data: answers[method] ?? {},
                    }),
                  },
                ),
            },
          ),
      },
    )
    window.runtime = new Proxy({}, { get: () => () => () => {} })
  }, html)
  await page.goto(origin)
  await page.locator('#preview #task').waitFor()
  const shots = process.env.DOTNOTE_PREVIEW_SHOTS
  for (const theme of ['light', 'dark']) {
    await page.evaluate((theme) => {
      document.documentElement.dataset.theme = theme
    }, theme)
    const marks = await page.evaluate(() =>
      Object.fromEntries(
        ['plain', 'task', 'parent', 'child', 'nested', 'late', 'num'].map(
          (id) => [
            id,
            getComputedStyle(document.getElementById(id)).listStyleType,
          ],
        ),
      ),
    )
    assert.equal(marks.task, 'none', `${theme} task bullet`)
    assert.equal(marks.nested, 'none', `${theme} nested task bullet`)
    assert.equal(marks.plain, 'disc', `${theme} plain keeps its bullet`)
    assert.equal(marks.parent, 'disc', `${theme} parent keeps its bullet`)
    assert.equal(
      marks.late,
      'disc',
      `${theme} nested checkbox keeps its bullet`,
    )
    assert.equal(marks.child, 'circle', `${theme} nested item keeps its bullet`)
    assert.equal(marks.num, 'decimal', `${theme} numbered item`)
    if (shots)
      await page
        .locator('#preview')
        .screenshot({ path: `${shots}/tasks-${theme}.png` })
  }
  await page.close()
}

async function checkSyntaxAndLinks(context, origin) {
  const page = await context.newPage()
  const errors = []
  page.on('pageerror', (error) => errors.push(error.message))
  await page.setViewportSize({ width: 1200, height: 700 })
  await page.addInitScript(`
    const db={notebooks:[{id:'b',name:'B'}],notes:[{id:'n1',notebookId:'b',title:'T',body:'x',tags:[],status:'Active',updatedAt:1},{id:'00000000-0000-4000-8000-000000000002',notebookId:'b',title:'Linked note',body:'y',tags:[],status:'Active',updatedAt:2}]};
    window.codeCalls=[]; window.editorCalls=0; window.folderCalls=[]; window.mockEditor='code'; window.mockFolder='/code'; window.mockChosenFolder=''; window.go=new Proxy({},{get:()=>new Proxy({},{get:()=>new Proxy({},{get:(_,m)=>async(...args)=>{
      if(m==='ListTemplates'||m==='ListNotebookTemplates'||m==='Status') return {data:[]};
      if(m==='IndexStatus') return {data:''};
      if(m==='GetOnboarding') return {data:{hidden:false,completed:[]}};
      if(m==='LoadLibrary') return {data:JSON.parse(JSON.stringify(db))};
      if(m==='SearchNotes') return {data:db.notes};
      if(m==='GetWorkspaceSettings') return {data:{order:'updated-desc',fontSize:14,previewFontSize:15,fontFamily:'mono',wrap:true,shortcuts:{}}};
      if(m==='RenderNote'||m==='Render') return {data:${JSON.stringify(syntaxHtml)}};
      if(m==='GetUIState') return {data:{view:'preview',noteId:'n1'}};
      if(m==='GetEditor') {window.editorCalls++; return {data:{settings:{editor:window.mockEditor??'',terminal:'',command:''},editors:['code'],terminals:[]}}}
      if(m==='OpenCode') {window.codeCalls.push(args[0]); return {data:{}}}
      if(m==='GetFolder') return {data:{folder:window.mockFolder}};
      if(m==='SetFolder') {window.folderCalls.push(args[0]); return {data:{folder:args[0].folder}}}
      if(m==='ChooseDirectory') return {data:window.mockChosenFolder};
      if(m==='Get'||m==='Load'||m==='State') return {};
      return null}})})});
    window.opened=[];
    window.runtime=new Proxy({},{get:(_,m)=>m==='BrowserOpenURL'?(url)=>window.opened.push(url):()=>()=>{}});
  `)
  await page.goto(origin)
  await page.locator('#preview mark').waitFor()
  for (const theme of ['light', 'dark']) {
    const painted = await page.evaluate((theme) => {
      document.documentElement.dataset.theme = theme
      const style = (selector) =>
        getComputedStyle(document.querySelector(`#preview ${selector}`))
      return {
        mark: style('mark').backgroundColor,
        markInk: style('mark').color,
        ink: style('p:has(mark)').color,
        sub: style('sub').verticalAlign,
      }
    }, theme)
    assert.notEqual(painted.mark, 'rgba(0, 0, 0, 0)')
    assert.equal(painted.markInk, painted.ink)
    assert.equal(painted.sub, 'sub')
    await assertTitleContrast(page, '#preview', theme)
  }

  await page.evaluate(async () => {
    const { createApp } = await import('/@id/vue')
    const main = await (await fetch('/src/main.ts')).text()
    const { createPinia } = await import(
      main.match(/from "([^"]*pinia[^"]*)"/)[1]
    )
    const { default: MarkdownView } =
      await import('/src/components/common/MarkdownView.vue')
    const host = document.createElement('div')
    host.id = 'second'
    host.style.cssText =
      'position:fixed;inset:0;display:flex;background:var(--bg)'
    document.body.append(host)
    createApp(MarkdownView, { source: 'x' }).use(createPinia()).mount(host)
  })
  await page.locator('#second mark').waitFor()
  await checkLinks(page, '#second .markdown', false)
  await page.evaluate(() => document.querySelector('#second').remove())
  await checkLinks(page, '#preview', true)

  await page.evaluate(() => {
    window.codeCalls = []
    window.editorCalls = 0
    const link = document.createElement('a')
    link.setAttribute('href', 'internal/auth/session.go#L42-L60')
    link.textContent = 'session.go'
    document.querySelector('#preview').append(link)
    link.click()
  })
  await page.waitForTimeout(500)
  assert.deepEqual(
    await page.evaluate(() => ({
      calls: window.codeCalls,
      editorCalls: window.editorCalls,
      error: document.querySelector('[role="alert"]')?.textContent,
    })),
    {
      calls: [{ notebookId: 'b', path: 'internal/auth/session.go', line: 42 }],
      editorCalls: 1,
      error: undefined,
    },
  )
  assert.deepEqual(await page.evaluate(() => window.codeCalls[0]), {
    notebookId: 'b',
    path: 'internal/auth/session.go',
    line: 42,
  })
  await page.evaluate(() => {
    const code = document.createElement('div')
    code.className = 'md-code'
    code.innerHTML =
      '<pre data-filename="src/main.go" data-line="17"><code></code></pre><span class="md-code-file">src/main.go</span>'
    document.querySelector('#preview').append(code)
    code.querySelector('.md-code-file').click()
  })
  await page.waitForFunction(() => window.codeCalls.length === 2)
  assert.deepEqual(await page.evaluate(() => window.codeCalls[1]), {
    notebookId: 'b',
    path: 'src/main.go',
    line: 17,
  })
  await page.evaluate(() => {
    window.mockEditor = ''
    document
      .querySelector('#preview a[href="internal/auth/session.go#L42-L60"]')
      .click()
  })
  await page.locator('#settingsDialog').waitFor()
  assert.equal(await page.locator('#settingsDialog').isVisible(), true)
  await page.locator('#codeLinkEditor').waitFor()
  assert.equal(await page.locator('#codeLinkEditor').isVisible(), true)
  await page.keyboard.press('Escape')
  await page.evaluate(() => {
    window.mockEditor = 'code'
    window.mockFolder = ''
    const link = document.querySelector(
      '#preview a[href="internal/auth/session.go#L42-L60"]',
    )
    link.click()
  })
  await page.waitForTimeout(500)
  assert.equal(await page.evaluate(() => window.folderCalls.length), 0)
  assert.equal(await page.evaluate(() => window.codeCalls.length), 2)

  await page.evaluate(() => {
    const link = document.createElement('a')
    link.href = 'dotnote:00000000-0000-4000-8000-000000000002'
    link.textContent = 'Linked note'
    document.querySelector('#preview').append(link)
    link.click()
  })
  await page.waitForFunction(
    async () =>
      (await import('/src/composables/useNoteList.ts')).useNoteList().noteId
        .value === '00000000-0000-4000-8000-000000000002',
  )
  assert.equal(await page.evaluate(() => window.codeCalls.length), 2)
  assert.equal(await page.evaluate(() => window.opened.length), 12)

  await page.locator('#preview').focus()
  await page.keyboard.press('Control+f')
  await page.locator('#previewFindInput').waitFor()
  const held = await page.evaluate(() => {
    const prevented = (selector, button) =>
      ['mousedown', 'mouseup', 'auxclick'].map((type) => {
        const event = new MouseEvent(type, {
          button,
          bubbles: true,
          cancelable: true,
        })
        document.querySelector(selector).dispatchEvent(event)
        return event.defaultPrevented
      })
    return {
      pane: prevented('.preview-side', 1),
      note: prevented('#preview', 1),
      link: prevented('#preview a', 1),
      findBar: prevented('.preview-find-bar button', 1),
      findInput: prevented('#previewFindInput', 1).slice(0, 2),
      leftClick: prevented('#preview', 0).slice(0, 2),
      editor: prevented('.edit-side .cm-content', 1),
    }
  })
  assert.deepEqual(held, {
    pane: [true, true, true],
    note: [true, true, true],
    link: [true, true, true],
    findBar: [true, true, true],
    findInput: [false, false],
    leftClick: [false, false],
    editor: [false, false, false],
  })

  const frame = await page.evaluate(async () => {
    const { diagramService, diagramFrame } =
      await import('/src/preview/diagramService.ts')
    const svg = await diagramService.renderSvg(
      'flowchart TD\n A[go]\n click A href "https://example.com/diagram"',
      false,
    )
    const iframe = diagramFrame(svg)
    return {
      reachable: iframe.style.pointerEvents !== 'none' || iframe.tabIndex >= 0,
      sandbox: iframe.getAttribute('sandbox'),
    }
  })
  assert.deepEqual(frame, { reachable: false, sandbox: '' })

  const style = readFileSync(
    new URL('../../testdata/golden/html-export/basic.html', import.meta.url),
    'utf8',
  ).match(/<style>[\s\S]*<\/style>/)[0]
  await page.setContent(
    `<!doctype html>${style}<main class="markdown">${syntaxHtml}</main>`,
  )
  await assertTitleContrast(page, 'main', 'export')
  assert.deepEqual(errors, [])
  await page.close()
}

const server = await createServer({ server: { host: '127.0.0.1', port: 0 } })
let browser
try {
  await server.listen()
  browser = await chromium.launch({ executablePath, args: ['--no-sandbox'] })
  const page = await browser.newPage()
  const url = `${server.resolvedUrls.local[0]}__preview-check`
  await page.route(url, (route) =>
    route.fulfill({
      contentType: 'text/html',
      body: `<!doctype html><div id="root"></div>`,
    }),
  )
  await page.goto(url)
  const result = await page.evaluate(async () => {
    const { parseColor, renderSwatches } =
      await import('/src/preview/swatchService.ts')
    const { mathService } = await import('/src/preview/mathService.ts')
    const { createPreviewFind } = await import('/src/preview/findService.ts')
    const { activityStreaks } = await import('/src/utils/activity.ts')
    const { commandRegistry } = await import('/src/menus/commands.ts')
    const { appMenuItems } = await import('/src/menus/appMenu.ts')
    const { noteLinkText, parseNoteLink } =
      await import('/src/utils/noteLinks.ts')
    const collectMenuIds = (items) =>
      items.flatMap((item) =>
        item.type === 'separator'
          ? []
          : [
              ...(item.id ? [item.id] : []),
              ...(item.items ? collectMenuIds(item.items) : []),
            ],
      )
    const menuIds = [...new Set(collectMenuIds(appMenuItems))]
    const missingLabels = menuIds.filter(
      (id) => !commandRegistry.some((c) => c.id === id && c.label),
    )
    const root = document.getElementById('root')
    root.innerHTML = `
      <p>Inline <span class="math" data-tex="e^{i\\pi}">$e^{i\\pi}$</span> and invalid <span class="math" data-tex="\\frac{1">$\\frac{1$</span></p>
      <div class="math display" data-tex="E = mc^2">$$E = mc^2$$</div>
      <pre><code>const cost = 1; // $PATH</code></pre>
      <p><code>#65cfb2</code> <code>rgb(1, 2, 3)</code> <code>hsl(120, 50%, 50%)</code> <code>#include</code></p>
      <pre><code>retryCount = 1</code></pre><p>retryCount again</p>
    `
    await mathService.render(root)
    renderSwatches(root)
    const katexCount = root.querySelectorAll('.katex').length
    const mathError = Boolean(root.querySelector('.math.math-error'))
    const codeText = root.querySelector('pre code')?.textContent ?? ''
    const swatches = root.querySelectorAll('.color-swatch').length
    const includeHasSwatch = Boolean(
      [...root.querySelectorAll('code')]
        .find((el) => el.textContent === '#include')
        ?.nextElementSibling?.classList.contains('color-swatch'),
    )
    const { codeService } = await import('/src/preview/codeService.ts')
    const technical = document.createElement('div')
    technical.className = 'markdown'
    technical.innerHTML = `
      <pre data-filename="src/&lt;b&gt;.ts" data-line="70" data-title="sums"><code class="language-ts">const total = 1 // one\n\nreturn "a &lt; b"\n</code></pre>
      <pre><code class="language-go">func main() {}\n</code></pre>
      <pre><code class="language-nothing">plain text\n</code></pre>
      <pre><code>no language\n</code></pre>
      <pre><code class="language-mermaid">graph LR\n</code></pre>`
    document.body.append(technical)
    let copiedCode = ''
    let copyWorks = false
    await codeService.render(technical, async (text) => {
      copiedCode = text
      return copyWorks
    })
    const boxes = [...technical.querySelectorAll('.md-code')]
    const copy = boxes[0].querySelector('.md-code-copy')
    copy.click()
    await new Promise((resolve) => setTimeout(resolve))
    const failedCopy = copy.title
    copyWorks = true
    copy.click()
    await new Promise((resolve) => setTimeout(resolve))
    const findUnicode = (highlights) => {
      const saved = window.Highlight
      if (!highlights) window.Highlight = undefined
      const text = document.createElement('p')
      text.textContent = 'İabc ABC a.c (x) ΟΔΟΣ'
      document.body.append(text)
      const finder = createPreviewFind(text)
      const found = ['abc', 'İ', 'a.c', '(', '[', 'οδος'].map((query) =>
        finder.search(query),
      )
      finder.search('İ')
      const marked = highlights
        ? [...CSS.highlights.get('dn-find')].join()
        : text.querySelector('mark').textContent
      finder.clear()
      window.Highlight = saved
      const intact = text.textContent === 'İabc ABC a.c (x) ΟΔΟΣ'
      text.remove()
      return { found, marked, intact }
    }
    const findAcross = (highlights) => {
      const saved = window.Highlight
      if (!highlights) window.Highlight = undefined
      const before = technical.textContent
      const finder = createPreviewFind(technical)
      const across = finder.search('const total = 1')
      const found = [across, finder.search('one\nreturn'), finder.search('70')]
      finder.clear()
      window.Highlight = saved
      return {
        found,
        native: finder.usesHighlight(),
        intact: technical.textContent === before,
      }
    }
    const code = {
      heads: boxes.map((box) =>
        [...(box.querySelector('.md-code-head')?.children ?? [])]
          .map((part) => part.textContent)
          .join(' '),
      ),
      text: boxes[0].querySelector('code').textContent,
      keywords: boxes.map((box) => box.querySelectorAll('.tok-keyword').length),
      firstLine: boxes[0]
        .querySelector('pre')
        .style.getPropertyValue('--md-first-line'),
      rows: boxes[0].querySelectorAll('.md-code-row').length,
      numbered: boxes.map((box) =>
        box.querySelector('pre').classList.contains('md-code-numbered'),
      ),
      mermaidUntouched: Boolean(
        technical.querySelector(':scope > pre > code.language-mermaid'),
      ),
      copiedCode,
      failedCopy,
      copied: copy.title,
      unicode: [findUnicode(true), findUnicode(false)],
      native: findAcross(true),
      fallback: findAcross(false),
    }
    const exported = document.createElement('div')
    exported.innerHTML =
      '<pre><code class="language-go">func main() {}</code></pre>'
    await codeService.render(exported)
    code.exportButtons = exported.querySelectorAll('button').length
    code.exportKeywords = exported.querySelectorAll('.tok-keyword').length
    technical.remove()
    const finder = createPreviewFind(root)
    const count = finder.search('retryCount')
    const first = finder.current()
    const second = finder.next(1)
    const wrapped = finder.next(1)
    finder.clear()
    const today = new Date(2026, 4, 14)
    const streakInput = {}
    for (let i = 1; i <= 4; i++) {
      const d = new Date(2026, 4, 14 - i)
      const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
      streakInput[key] = { created: 1, edited: 0 }
    }
    const streaks = activityStreaks(streakInput, today)
    const emptyStreaks = activityStreaks({}, today)
    // Every drag hands its text to the desktop side, after the component filled it.
    const { shareDragText } = await import('/src/utils/dragText.ts')
    const sent = []
    const source = document.createElement('div')
    document.body.append(source)
    source.addEventListener('dragstart', (event) => {
      if (source.dataset.text)
        event.dataTransfer.setData('text/plain', source.dataset.text)
    })
    const dragFrom = (text) => {
      source.dataset.text = text
      source.dispatchEvent(
        new DragEvent('dragstart', {
          dataTransfer: new DataTransfer(),
          bubbles: true,
          cancelable: true,
        }),
      )
    }
    const stopSharing = shareDragText((text) => sent.push(text))
    dragFrom('[Año: está — ñ 🚀](dotnote:x)')
    dragFrom('')
    stopSharing()
    dragFrom('after')
    source.remove()
    // Right click on a tag offers its name; a status has no such menu.
    const { createApp } = await import('/@id/vue')
    const { default: SidebarFilterList } =
      await import('/src/components/sidebar/SidebarFilterList.vue')
    let copied = null
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: {
        writeText: (text) => {
          copied = text
          return Promise.resolve()
        },
      },
    })
    const menus = {}
    for (const kind of ['tag', 'status']) {
      const host = document.createElement('div')
      document.body.append(host)
      const list = createApp(SidebarFilterList, {
        id: kind,
        kind,
        entries: [{ value: kind === 'tag' ? 'diseño 🚀' : 'Active', count: 1 }],
        activeValue: '',
      })
      list.mount(host)
      host
        .querySelector('button')
        .dispatchEvent(
          new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
        )
      const item = document.querySelector('.cm-gutter-menu button')
      menus[kind] = item?.textContent ?? null
      item?.click()
      list.unmount()
      host.remove()
    }
    // A paused link is announced once per interruption, never when the window
    // opens onto one that was already paused.
    // The very pinia module the store imports, or it would not see this one.
    const storeSource = await (
      await fetch('/src/stores/folderSyncStore.ts')
    ).text()
    const { createPinia, setActivePinia } = await import(
      storeSource.match(/from "([^"]*pinia[^"]*)"/)[1]
    )
    setActivePinia(createPinia())
    const { useFolderSyncStore } =
      await import('/src/stores/folderSyncStore.ts')
    const sync = useFolderSyncStore({ suggest: async () => [] })()
    const link = (notebookId, state) => ({
      notebookId,
      state,
      folder: '/p/' + notebookId,
      conflicts: 0,
      lastError: '',
      only: [],
    })
    const notices = []
    for (const states of [
      ['paused', 'active'],
      ['paused', 'paused'],
      ['paused', 'paused'],
      ['paused', 'active'],
      ['paused', 'paused'],
    ]) {
      sync.apply([link('old', states[0]), link('new', states[1])])
      notices.push(sync.notices.map((n) => n.notebookId).join(','))
    }
    sync.dismiss('new')
    sync.apply([link('old', 'paused'), link('new', 'paused')])
    notices.push(sync.notices.map((n) => n.notebookId).join(','))
    const pausedMarks = [...sync.paused].join(',')
    const headingLink = noteLinkText(
      { id: '00000000-0000-4000-8000-000000000001', title: 'Plan' },
      { id: 'deploy', text: 'Deploy' },
    )
    const parsedHeading = parseNoteLink(
      headingLink.slice(headingLink.indexOf('](') + 2, -1),
    )
    return {
      code,
      notices,
      pausedMarks,
      menus,
      copied,
      sent,
      headingLink,
      headingAnchor: parsedHeading?.anchor,
      missingLabels,
      streaks,
      emptyStreaks,
      katexCount,
      mathError,
      codeText,
      swatches,
      includeHasSwatch,
      colors: [
        parseColor('#65cfb2'),
        parseColor('rgb(1, 2, 3)'),
        parseColor('hsl(120, 50%, 50%)'),
        parseColor('#include'),
      ],
      count,
      first,
      second,
      wrapped,
      highlight: finder.usesHighlight(),
    }
  })
  const { code } = result
  assert.deepEqual(code.heads, [
    'src/<b>.ts sums TypeScript',
    'Go',
    'nothing',
    '',
  ])
  assert.equal(code.text, 'const total = 1 // one\n\nreturn "a < b"')
  assert.ok(
    code.keywords[0] >= 2 && code.keywords[1] === 1,
    `keywords ${code.keywords}`,
  )
  assert.deepEqual(code.keywords.slice(2), [0, 0])
  assert.deepEqual([code.firstLine, code.rows], ['69', 3])
  assert.deepEqual(code.numbered, [true, true, true, false])
  assert.ok(code.mermaidUntouched)
  assert.equal(code.copiedCode, code.text)
  assert.deepEqual([code.failedCopy, code.copied], ['Copy code', 'Copied'])
  for (const unicode of code.unicode)
    assert.deepEqual(unicode, {
      found: [2, 1, 1, 1, 0, 1],
      marked: 'İ',
      intact: true,
    })
  assert.deepEqual(code.native, {
    found: [1, 0, 0],
    native: true,
    intact: true,
  })
  assert.deepEqual(code.fallback, {
    found: [1, 0, 0],
    native: false,
    intact: true,
  })
  assert.deepEqual([code.exportButtons, code.exportKeywords], [0, 1])
  assert.ok(result.katexCount >= 2, `katex rendered ${result.katexCount}`)
  assert.equal(result.mathError, true)
  assert.equal(result.codeText, 'const cost = 1; // $PATH')
  assert.equal(result.swatches, 3)
  assert.equal(result.includeHasSwatch, false)
  assert.equal(result.colors[3], null)
  assert.deepEqual(result.colors.slice(0, 3), [
    '#65cfb2',
    'rgb(1, 2, 3)',
    'hsl(120, 50%, 50%)',
  ])
  assert.equal(result.count, 2)
  assert.equal(result.first, 0)
  assert.equal(result.second, 1)
  assert.equal(result.wrapped, 0)
  assert.deepEqual(result.missingLabels, [])
  assert.equal(result.streaks.current, 4)
  assert.equal(result.streaks.longest, 4)
  assert.equal(result.emptyStreaks.current, 0)
  assert.equal(result.emptyStreaks.longest, 0)
  assert.equal(
    result.headingLink,
    '[Plan › Deploy](dotnote:00000000-0000-4000-8000-000000000001#deploy)',
  )
  assert.equal(result.headingAnchor, 'deploy')
  assert.deepEqual(result.notices, ['', 'new', 'new', '', 'new', ''])
  assert.equal(result.pausedMarks, 'old,new')
  assert.deepEqual(result.menus, { tag: 'Copy tag name', status: null })
  assert.equal(result.copied, 'diseño 🚀')
  assert.deepEqual(result.sent, ['', '[Año: está — ñ 🚀](dotnote:x)', ''])
  // Sizes must keep their proportion while the line narrows and widens again.
  await page.addStyleTag({ url: '/src/styles/app.css' })
  const sized = await page.evaluate(async () => {
    const { sizeRenderedImages } = await import('/src/editor/imageSize.ts')
    const canvas = document.createElement('canvas')
    canvas.width = 400
    canvas.height = 300
    const src = canvas.toDataURL('image/png')
    const host = document.createElement('div')
    host.className = 'markdown'
    host.style.cssText = 'padding:0;width:600px;height:auto'
    host.innerHTML = [
      '',
      'width="500"',
      'width="500" height="100"',
      'height="120"',
      'style="width:50%"',
      'style="height:50%"',
    ]
      .map((attrs) => `<p><img src="${src}" ${attrs}></p>`)
      .join('')
    document.body.append(host)
    const images = [...host.querySelectorAll('img')]
    await Promise.all(images.map((img) => img.decode()))
    sizeRenderedImages(host)
    const boxes = () =>
      images.map((img) => {
        const r = img.getBoundingClientRect()
        return [Math.round(r.width), Math.round(r.height)]
      })
    const wide = boxes()
    host.style.width = '300px'
    const narrow = boxes()
    host.style.width = '600px'
    return { wide, narrow, again: boxes() }
  })
  const wide = [
    [400, 300],
    [500, 375],
    [500, 100],
    [160, 120],
    [300, 225],
    [400, 300],
  ]
  assert.deepEqual(sized.wide, wide)
  assert.deepEqual(sized.narrow, [
    [300, 225],
    [300, 225],
    [300, 60],
    [160, 120],
    [150, 113],
    [300, 225],
  ])
  assert.deepEqual(sized.again, wide)
  const app = await browser.newPage({ viewport: { width: 1000, height: 420 } })
  await app.addInitScript(() => {
    const note = {
      id: 'n',
      notebookId: 'b',
      title: 'Notes',
      body: 'x',
      tags: [],
      status: 'Active',
      updatedAt: 1,
      createdAt: 1,
    }
    const html = `<p>Claim<sup id="dn-fnref:1"><a href="#dn-fn:1" class="footnote-ref" role="doc-noteref">1</a></sup></p>${'<p>text</p>'.repeat(40)}<div class="footnotes" role="doc-endnotes"><hr><ol><li id="dn-fn:1"><p>Reason <a href="#dn-fnref:1" class="footnote-backref" role="doc-backlink">back</a></p></li></ol></div>`
    const answers = {
      LoadLibrary: { notebooks: [{ id: 'b', name: 'B' }], notes: [note] },
      SearchNotes: [note],
      ListTemplates: [],
      ListNotebookTemplates: [],
      IndexStatus: '',
      Status: [],
      GetUIState: { view: 'preview', noteId: 'n' },
      RenderNote: html,
    }
    window.go = new Proxy(
      {},
      {
        get: () =>
          new Proxy(
            {},
            {
              get: () =>
                new Proxy(
                  {},
                  {
                    get: (_, method) => async () => ({
                      data: answers[method] ?? {},
                    }),
                  },
                ),
            },
          ),
      },
    )
    window.runtime = new Proxy({}, { get: () => () => () => {} })
  })
  await app.goto(server.resolvedUrls.local[0])
  const scroll = () =>
    app.locator('#preview').evaluate((node) => node.scrollTop)
  await app.locator('.footnote-ref').click()
  assert.ok(
    (await scroll()) > 200,
    'a footnote reference scrolls to its definition',
  )
  await app.locator('.footnote-backref').click()
  assert.equal(await scroll(), 0, 'the back link returns to the reference')
  assert.equal(await app.getByText('Heading not found').count(), 0)
  console.log('Preview math, swatch and find checks passed')
  await checkSyntaxAndLinks(
    await browser.newContext(),
    server.resolvedUrls.local[0],
  )
  console.log('Preview link, tag and contrast checks passed')
  await checkTaskBullets(
    await browser.newContext(),
    server.resolvedUrls.local[0],
  )
  console.log('Preview task bullets stay off their own items')
} finally {
  await browser?.close()
  await server.close()
}
