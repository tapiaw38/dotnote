import assert from 'node:assert/strict'
import { existsSync, readdirSync } from 'node:fs'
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
    const { parseColor, renderSwatches } = await import('/src/preview/swatchService.ts')
    const { mathService } = await import('/src/preview/mathService.ts')
    const { createPreviewFind } = await import('/src/preview/findService.ts')
    const { activityStreaks } = await import('/src/utils/activity.ts')
    const { commandRegistry } = await import('/src/menus/commands.ts')
    const { appMenuItems } = await import('/src/menus/appMenu.ts')
    const { noteLinkText, parseNoteLink } = await import('/src/utils/noteLinks.ts')
    const collectMenuIds = (items) => items.flatMap((item) =>
      item.type === 'separator' ? [] : [
        ...(item.id ? [item.id] : []),
        ...(item.items ? collectMenuIds(item.items) : []),
      ],
    )
    const menuIds = [...new Set(collectMenuIds(appMenuItems))]
    const missingLabels = menuIds.filter((id) => !commandRegistry.some((c) => c.id === id && c.label))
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
    const includeHasSwatch = Boolean([...root.querySelectorAll('code')]
      .find((el) => el.textContent === '#include')
      ?.nextElementSibling?.classList.contains('color-swatch'))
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
    await codeService.render(technical, async (text) => { copiedCode = text; return copyWorks })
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
      return { found, native: finder.usesHighlight(), intact: technical.textContent === before }
    }
    const code = {
      heads: boxes.map((box) => [...(box.querySelector('.md-code-head')?.children ?? [])].map((part) => part.textContent).join(' ')),
      text: boxes[0].querySelector('code').textContent,
      keywords: boxes.map((box) => box.querySelectorAll('.tok-keyword').length),
      firstLine: boxes[0].querySelector('pre').style.getPropertyValue('--md-first-line'),
      rows: boxes[0].querySelectorAll('.md-code-row').length,
      numbered: boxes.map((box) => box.querySelector('pre').classList.contains('md-code-numbered')),
      mermaidUntouched: Boolean(technical.querySelector(':scope > pre > code.language-mermaid')),
      copiedCode,
      failedCopy,
      copied: copy.title,
      unicode: [findUnicode(true), findUnicode(false)],
      native: findAcross(true),
      fallback: findAcross(false),
    }
    const exported = document.createElement('div')
    exported.innerHTML = '<pre><code class="language-go">func main() {}</code></pre>'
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
      const key = `${d.getFullYear()}-${String(d.getMonth()+1).padStart(2,'0')}-${String(d.getDate()).padStart(2,'0')}`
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
      if (source.dataset.text) event.dataTransfer.setData('text/plain', source.dataset.text)
    })
    const dragFrom = (text) => {
      source.dataset.text = text
      source.dispatchEvent(new DragEvent('dragstart', { dataTransfer: new DataTransfer(), bubbles: true, cancelable: true }))
    }
    const stopSharing = shareDragText((text) => sent.push(text))
    dragFrom('[Año: está — ñ 🚀](dotnote:x)')
    dragFrom('')
    stopSharing()
    dragFrom('after')
    source.remove()
    // Right click on a tag offers its name; a status has no such menu.
    const { createApp } = await import('/@id/vue')
    const { default: SidebarFilterList } = await import('/src/components/sidebar/SidebarFilterList.vue')
    let copied = null
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: (text) => { copied = text; return Promise.resolve() } } })
    const menus = {}
    for (const kind of ['tag', 'status']) {
      const host = document.createElement('div')
      document.body.append(host)
      const list = createApp(SidebarFilterList, { id: kind, kind, entries: [{ value: kind === 'tag' ? 'diseño 🚀' : 'Active', count: 1 }], activeValue: '' })
      list.mount(host)
      host.querySelector('button').dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }))
      const item = document.querySelector('.cm-gutter-menu button')
      menus[kind] = item?.textContent ?? null
      item?.click()
      list.unmount()
      host.remove()
    }
    // A paused link is announced once per interruption, never when the window
    // opens onto one that was already paused.
    // The very pinia module the store imports, or it would not see this one.
    const storeSource = await (await fetch('/src/stores/folderSyncStore.ts')).text()
    const { createPinia, setActivePinia } = await import(storeSource.match(/from "([^"]*pinia[^"]*)"/)[1])
    setActivePinia(createPinia())
    const { useFolderSyncStore } = await import('/src/stores/folderSyncStore.ts')
    const sync = useFolderSyncStore({ suggest: async () => [] })()
    const link = (notebookId, state) => ({ notebookId, state, folder: '/p/' + notebookId, conflicts: 0, lastError: '', only: [] })
    const notices = []
    for (const states of [['paused', 'active'], ['paused', 'paused'], ['paused', 'paused'], ['paused', 'active'], ['paused', 'paused']]) {
      sync.apply([link('old', states[0]), link('new', states[1])])
      notices.push(sync.notices.map((n) => n.notebookId).join(','))
    }
    sync.dismiss('new')
    sync.apply([link('old', 'paused'), link('new', 'paused')])
    notices.push(sync.notices.map((n) => n.notebookId).join(','))
    const pausedMarks = [...sync.paused].join(',')
    const headingLink = noteLinkText({ id: '00000000-0000-4000-8000-000000000001', title: 'Plan' }, { id: 'deploy', text: 'Deploy' })
    const parsedHeading = parseNoteLink(headingLink.slice(headingLink.indexOf('](') + 2, -1))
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
      colors: [parseColor('#65cfb2'), parseColor('rgb(1, 2, 3)'), parseColor('hsl(120, 50%, 50%)'), parseColor('#include')],
      count,
      first,
      second,
      wrapped,
      highlight: finder.usesHighlight(),
    }
  })
  const { code } = result
  assert.deepEqual(code.heads, ['src/<b>.ts sums TypeScript', 'Go', 'nothing', ''])
  assert.equal(code.text, 'const total = 1 // one\n\nreturn "a < b"')
  assert.ok(code.keywords[0] >= 2 && code.keywords[1] === 1, `keywords ${code.keywords}`)
  assert.deepEqual(code.keywords.slice(2), [0, 0])
  assert.deepEqual([code.firstLine, code.rows], ['69', 3])
  assert.deepEqual(code.numbered, [true, true, true, false])
  assert.ok(code.mermaidUntouched)
  assert.equal(code.copiedCode, code.text)
  assert.deepEqual([code.failedCopy, code.copied], ['Copy code', 'Copied'])
  for (const unicode of code.unicode)
    assert.deepEqual(unicode, { found: [2, 1, 1, 1, 0, 1], marked: 'İ', intact: true })
  assert.deepEqual(code.native, { found: [1, 0, 0], native: true, intact: true })
  assert.deepEqual(code.fallback, { found: [1, 0, 0], native: false, intact: true })
  assert.deepEqual([code.exportButtons, code.exportKeywords], [0, 1])
  assert.ok(result.katexCount >= 2, `katex rendered ${result.katexCount}`)
  assert.equal(result.mathError, true)
  assert.equal(result.codeText, 'const cost = 1; // $PATH')
  assert.equal(result.swatches, 3)
  assert.equal(result.includeHasSwatch, false)
  assert.equal(result.colors[3], null)
  assert.deepEqual(result.colors.slice(0, 3), ['#65cfb2', 'rgb(1, 2, 3)', 'hsl(120, 50%, 50%)'])
  assert.equal(result.count, 2)
  assert.equal(result.first, 0)
  assert.equal(result.second, 1)
  assert.equal(result.wrapped, 0)
  assert.deepEqual(result.missingLabels, [])
  assert.equal(result.streaks.current, 4)
  assert.equal(result.streaks.longest, 4)
  assert.equal(result.emptyStreaks.current, 0)
  assert.equal(result.emptyStreaks.longest, 0)
  assert.equal(result.headingLink, '[Plan › Deploy](dotnote:00000000-0000-4000-8000-000000000001#deploy)')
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
  const wide = [[400, 300], [500, 375], [500, 100], [160, 120], [300, 225], [400, 300]]
  assert.deepEqual(sized.wide, wide)
  assert.deepEqual(sized.narrow, [[300, 225], [300, 225], [300, 60], [160, 120], [150, 113], [300, 225]])
  assert.deepEqual(sized.again, wide)
  const app = await browser.newPage({ viewport: { width: 1000, height: 420 } })
  await app.addInitScript(() => {
    const note = { id: 'n', notebookId: 'b', title: 'Notes', body: 'x', tags: [], status: 'Active', updatedAt: 1, createdAt: 1 }
    const html = `<p>Claim<sup id="dn-fnref:1"><a href="#dn-fn:1" class="footnote-ref" role="doc-noteref">1</a></sup></p>${'<p>text</p>'.repeat(40)}<div class="footnotes" role="doc-endnotes"><hr><ol><li id="dn-fn:1"><p>Reason <a href="#dn-fnref:1" class="footnote-backref" role="doc-backlink">back</a></p></li></ol></div>`
    const answers = { LoadLibrary: { notebooks: [{ id: 'b', name: 'B' }], notes: [note] }, SearchNotes: [note], ListTemplates: [], ListNotebookTemplates: [], IndexStatus: '', Status: [], GetUIState: { view: 'preview', noteId: 'n' }, RenderNote: html }
    window.go = new Proxy({}, { get: () => new Proxy({}, { get: () => new Proxy({}, { get: (_, method) => async () => ({ data: answers[method] ?? {} }) }) }) })
    window.runtime = new Proxy({}, { get: () => () => () => {} })
  })
  await app.goto(server.resolvedUrls.local[0])
  const scroll = () => app.locator('#preview').evaluate((node) => node.scrollTop)
  await app.locator('.footnote-ref').click()
  assert.ok(await scroll() > 200, 'a footnote reference scrolls to its definition')
  await app.locator('.footnote-backref').click()
  assert.equal(await scroll(), 0, 'the back link returns to the reference')
  assert.equal(await app.getByText('Heading not found').count(), 0)
  console.log('Preview math, swatch and find checks passed')
} finally {
  await browser?.close()
  await server.close()
}
