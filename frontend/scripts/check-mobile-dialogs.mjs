import { spawn } from 'node:child_process'
import { existsSync, mkdirSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import assert from 'node:assert/strict'
import { chromium } from 'playwright-core'

const port = process.env.PORT ?? '5231'
const url = `http://localhost:${port}/`
const vite = fileURLToPath(
  new URL('../node_modules/vite/bin/vite.js', import.meta.url),
)
const cache = join(homedir(), '.cache/ms-playwright')
const chrome =
  process.env.CHROME ??
  (existsSync(cache)
    ? readdirSync(cache)
        .filter((name) => /^chromium-\d+$/.test(name))
        .sort()
        .reverse()
        .map((name) => join(cache, name, 'chrome-linux64/chrome'))
        .find(existsSync)
    : undefined)
const shots = '/tmp/claude-1000/s/749325122752/scratchpad/shots-dialogs'
mkdirSync(shots, { recursive: true })

const stub = `
window.__nativeListeners = {};
window.Capacitor = {
  PluginHeaders: [{name:'App', methods:[{name:'addListener', rtype:'callback'}, {name:'removeListener', rtype:'callback'}]}],
  nativeCallback: (plugin, method, options, callback) => {
    if (plugin === 'App' && method === 'addListener') window.__nativeListeners[options.eventName] = callback;
    if (plugin === 'App' && method === 'removeListener') delete window.__nativeListeners[options.eventName];
    return options.eventName;
  },
};
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>{
 if(m==='LoadLibrary') return {data:{notes:[{id:'n1',title:'Example',body:'Example text',status:'active',tags:[],revisions:[]}],notebooks:[{id:'b1',name:'Notebook'}],templates:[]}};
 if(['SearchNotes','ListTemplates','ListNotebookTemplates','Status'].includes(m)) return {data:[]};
 if(m==='GetWorkspaceSettings') return {data:{shortcuts:{}}};
 if(m==='GetOnboarding') return {data:{hidden:true,completed:[]}};
 if(m==='GetUIState') return {data:{}};
 if(m==='Session') return {data:{signedIn:false,coreUrl:window.__coreUrl||'https://api.dotnoteapp.com'}};
 if(m==='SetEndpoints') { const next=args[0]&&args[0].coreUrl?args[0].coreUrl:'https://api.dotnoteapp.com'; window.__coreUrl=next; window.__savedCore=args[0]?args[0].coreUrl:''; return {data:{coreUrl:next}}; }
 if(m==='StartSignIn') { if(window.__failSignIn) throw JSON.stringify({code:'account:connect:internal',message:'Could not reach Dotnote Cloud or the sign-in service. Try again later.'}); return {data:{userCode:'ABCD-EFGH',linkUrl:'https://app.dotnoteapp.com/link?code=ABCD-EFGH',interval:30}}; }
 if(m==='GetSyncStatus') return {data:{phase:'off',reason:'',pending:0,conflicts:0,skipped:0}};
 return {data:null};
}})})});
window.runtime=new Proxy({},{get:(_,m)=>m==='EventsOnMultiple' ? ()=>()=>{} : ()=>{}});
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

async function open(page, state) {
  await page.evaluate(async (value) => {
    const { useModalStore } = await import('/src/stores/modalStore.ts')
    useModalStore().open(value)
  }, state)
  await page.locator('dialog[open]').waitFor()
}

async function swipe(page, selector, distance, cancel = false) {
  await page.locator(selector).evaluate(
    (element, { distance, cancel }) => {
      const rect = element.getBoundingClientRect()
      const x = rect.left + rect.width / 2
      const y = rect.top + 10
      const fire = (type, at, ended = false) => {
        const touch = new Touch({
          identifier: 1,
          target: element,
          clientX: x,
          clientY: at,
        })
        element.dispatchEvent(
          new TouchEvent(type, {
            bubbles: true,
            cancelable: true,
            touches: ended ? [] : [touch],
            changedTouches: [touch],
          }),
        )
      }
      fire('touchstart', y)
      fire('touchmove', y + distance)
      fire(cancel ? 'touchcancel' : 'touchend', y + distance, true)
    },
    { distance, cancel },
  )
}

async function realSwipe(page, selector, distance, hold = 0) {
  const box = await page.locator(selector).boundingBox()
  assert.ok(box, `missing ${selector}`)
  const x = box.x + box.width / 2
  const y = box.y + Math.min(10, box.height / 2)
  const client = await page.context().newCDPSession(page)
  const touch = (type, points) =>
    client.send('Input.dispatchTouchEvent', { type, touchPoints: points })
  const point = (at) => [{ x, y: at, id: 1 }]
  await touch('touchStart', point(y))
  if (hold) await page.waitForTimeout(hold)
  for (const fraction of [0.1, 0.35, 0.7, 1])
    await touch('touchMove', point(y + distance * fraction))
  await touch('touchEnd', [])
  await client.detach()
}

async function checkLayout(page, name, size) {
  const dialog = page.locator('dialog[open]').last()
  const metrics = await dialog.evaluate((element) => {
    const rect = element.getBoundingClientRect()
    const buttons = [...element.querySelectorAll('button')]
      .filter((item) => {
        const style = getComputedStyle(item)
        const box = item.getBoundingClientRect()
        return (
          style.display !== 'none' &&
          style.visibility !== 'hidden' &&
          box.width > 0 &&
          box.height > 0
        )
      })
      .map((item) => ({
        label: item.getAttribute('aria-label') ?? item.textContent?.trim(),
        height: item.getBoundingClientRect().height,
      }))
    const missingIcons = [...element.querySelectorAll('.ui-icon')]
      .filter((icon) => {
        const box = icon.getBoundingClientRect()
        return (
          box.width > 0 &&
          box.height > 0 &&
          getComputedStyle(icon).visibility !== 'hidden' &&
          !getComputedStyle(icon).getPropertyValue('--glyph').trim()
        )
      })
      .map((icon) => icon.getAttribute('data-icon'))
    return {
      left: rect.left,
      right: rect.right,
      width: innerWidth,
      scroll: element.scrollWidth,
      client: element.clientWidth,
      buttons,
      missingIcons,
    }
  })
  assert.ok(
    metrics.left >= -1 && metrics.right <= metrics.width + 1,
    `${name} outside viewport: ${JSON.stringify(metrics)}`,
  )
  assert.ok(
    metrics.scroll <= metrics.client + 1,
    `${name} horizontal overflow: ${JSON.stringify(metrics)}`,
  )
  assert.ok(
    metrics.buttons.every((button) => button.height >= 43),
    `${name} small buttons: ${JSON.stringify(metrics.buttons)}`,
  )
  assert.deepEqual(metrics.missingIcons, [], `${name} icons without glyph`)
  await page.screenshot({ path: join(shots, `${size}-${name}.png`) })
}

const processVite = spawn(
  process.execPath,
  [vite, '--mode', 'mobile', '--port', port, '--strictPort'],
  { stdio: 'ignore' },
)
try {
  await waitServer()
  const browser = await chromium.launch({ executablePath: chrome })
  try {
    for (const [viewport, colorScheme] of [
      [{ width: 390, height: 844 }, 'light'],
      [{ width: 390, height: 844 }, 'dark'],
      [{ width: 360, height: 640 }, 'light'],
      [{ width: 360, height: 640 }, 'dark'],
      [{ width: 360, height: 360 }, 'light'],
      [{ width: 360, height: 360 }, 'dark'],
    ]) {
      const size = `${viewport.width}x${viewport.height}-${colorScheme}`
      const page = await browser.newPage({
        viewport,
        colorScheme,
        hasTouch: true,
        isMobile: true,
      })
      await page.addInitScript(stub)
      await page.goto(url)
      await page.waitForSelector('.mobile-app', { state: 'attached' })
      await page.evaluate(async () => {
        const { setCapabilities } =
          await import('/src/services/bridge/capabilities.ts')
        setCapabilities([
          'LibraryAPI',
          'SettingsAPI',
          'AIAPI',
          'AccountAPI',
          'CloudSyncAPI',
          'MarkdownAPI',
        ])
      })
      await open(page, { kind: 'preferences', tab: 'agent' })
      const prefs = page.locator('#settingsDialog')
      await prefs.getByRole('button', { name: /^UI theme/ }).waitFor()
      for (const absent of ['Keybindings', 'Backup', 'Integrations', 'Library'])
        assert.equal(
          await prefs
            .getByRole('button', { name: absent, exact: true })
            .count(),
          0,
        )
      await checkLayout(page, 'preferences-list', size)
      for (const [label, selector] of [
        ['Themes', /^UI theme/],
        ['Editing', /^Editing/],
        ['Markdown', /^Markdown/],
        ['Notes', /^Notebook/],
        ['AI', /^AI provider/],
        ['Profile', /^Sign in/],
        ['Sync', /^Data synchronization/],
      ]) {
        await prefs.getByRole('button', { name: selector }).click()
        if (label === 'Notes') {
          await prefs
            .getByRole('combobox', { name: 'Default notebook', exact: true })
            .tap()
          await page
            .locator('.mobile-menu-backdrop')
            .tap({ position: { x: 10, y: 10 } })
          assert.equal(await page.locator('.dn-select-panel').count(), 0)
          assert.equal(await prefs.isVisible(), true)
          await prefs
            .getByRole('combobox', { name: 'Default notebook', exact: true })
            .tap()
          if (size === '390x844-light' && process.env.CAPTURAS_A)
            await page.screenshot({
              path: join(process.env.CAPTURAS_A, 'selector.png'),
            })
          await realSwipe(page, '.dn-select-panel .sheet-handle', 120)
          assert.equal(await page.locator('.dn-select-panel').count(), 0)
          await prefs
            .getByRole('combobox', { name: 'Default notebook', exact: true })
            .tap()
          await page.waitForFunction(
            () => typeof window.__nativeListeners.backButton === 'function',
          )
          await page.evaluate(() =>
            window.__nativeListeners.backButton({ canGoBack: false }),
          )
          await page
            .locator('.dn-select-panel')
            .waitFor({ state: 'detached', timeout: 3000 })
          assert.equal(await prefs.isVisible(), true)
        }
        await checkLayout(page, `preferences-${label.toLowerCase()}`, size)
        if (label === 'Profile' && size.startsWith('390x844-light')) {
          await prefs.locator('#accountAdvanced').evaluate((node) => {
            node.open = true
          })
          assert.equal(await prefs.locator('#useDefaultCoreUrl').count(), 0)
          await page.evaluate(async () => {
            window.__coreUrl = 'http://app.dotnote.localhost/link'
            const { useModalStore } = await import('/src/stores/modalStore.ts')
            useModalStore().close()
          })
          await prefs.waitFor({ state: 'detached' })
          await open(page, { kind: 'preferences', tab: 'profile' })
          await prefs.locator('#accountAdvanced').evaluate((node) => {
            node.open = true
          })
          await prefs.locator('#useDefaultCoreUrl').waitFor()
          await page.evaluate(() => {
            window.__failSignIn = true
          })
          await prefs.locator('#accountSignIn').click()
          await prefs.locator('#accountError').waitFor()
          assert.match(
            await prefs.locator('#accountError').innerText(),
            /Could not reach Dotnote Cloud/,
          )
          assert.equal(await prefs.locator('#themeMessage').count(), 0)
          assert.equal(await page.locator('.notice-warning').count(), 0)
          await prefs.locator('#useDefaultCoreUrl').click()
          await page.waitForTimeout(200)
          assert.equal(
            await prefs.locator('#accountCoreUrl').inputValue(),
            'https://api.dotnoteapp.com',
          )
          assert.equal(await page.evaluate(() => window.__savedCore), '')
          assert.equal(await prefs.locator('#useDefaultCoreUrl').count(), 0)
          await checkLayout(page, 'preferences-profile-default', size)
        }
        await prefs.getByRole('button', { name: 'Back to preferences' }).click()
      }
      await prefs.getByRole('button', { name: 'Close preferences' }).click()
      if (size === '390x844-light') {
        await page.evaluate(async () => {
          const { createApp, h, ref } =
            await import('/node_modules/.vite/deps/vue.js')
          const { default: ModalForm } =
            await import('/src/components/modals/ModalForm.vue')
          const { default: DnMenu } =
            await import('/src/components/common/DnMenu.vue')
          const host = document.createElement('div')
          document.body.append(host)
          const app = createApp({
            setup() {
              const anchor = ref(null)
              const shown = ref(false)
              return () =>
                h(
                  ModalForm,
                  {
                    title: 'Short dialog',
                    form: false,
                    onClose: () => {
                      window.__shortClosed = true
                    },
                  },
                  {
                    default: () => [
                      h(
                        'button',
                        {
                          ref: anchor,
                          onClick: () => {
                            shown.value = true
                          },
                        },
                        'Open selector',
                      ),
                      shown.value &&
                        h(DnMenu, {
                          anchor: anchor.value,
                          items: Array.from({ length: 30 }, (_, i) => ({
                            value: String(i),
                            label: `Option ${i}`,
                          })),
                          onPick: () => {
                            shown.value = false
                          },
                          onClose: () => {
                            shown.value = false
                          },
                        }),
                    ],
                  },
                )
            },
          })
          app.mount(host)
          window.__unmountShort = () => {
            app.unmount()
            host.remove()
          }
        })
        await page.getByRole('button', { name: 'Open selector' }).tap()
        const option = page.locator('.dn-select-option').first()
        const bounds = await option.boundingBox()
        const dialogBounds = await page
          .locator('#workspaceDialog')
          .boundingBox()
        assert.ok(
          bounds.y + bounds.height < dialogBounds.y,
          'option must be above dialog',
        )
        await option.tap()
        assert.notEqual(await page.evaluate(() => window.__shortClosed), true)
        assert.equal(await page.locator('#workspaceDialog').count(), 1)
        await page.getByRole('button', { name: 'Open selector' }).tap()
        await realSwipe(page, '.dn-select-option:nth-child(7)', -120)
        await page.waitForTimeout(300)
        assert.ok(
          (await page
            .locator('.dn-select-options')
            .evaluate((el) => el.scrollTop)) > 0,
          'long list must scroll',
        )
        assert.equal(await page.locator('.dn-select-panel').count(), 1)
        assert.equal(await page.locator('#workspaceDialog').count(), 1)
        await page.evaluate(() => window.__unmountShort())
      }
      await page.evaluate(async () => {
        const { createApp, h } = await import('/node_modules/.vite/deps/vue.js')
        const { default: DnActionMenu } =
          await import('/src/components/common/DnActionMenu.vue')
        const { noteToolsMenuItems } =
          await import('/src/menus/noteToolsMenu.ts')
        const items = noteToolsMenuItems({ pinned: false }).filter(
          (item) => !['export', 'pasteImage'].includes(item.id),
        )
        const host = document.createElement('div')
        const anchor = document.createElement('button')
        anchor.textContent = 'Underlying action'
        anchor.style.cssText =
          'position:fixed;top:0;left:0;width:90px;height:50px;z-index:1;opacity:0'
        anchor.addEventListener('click', () => {
          window.__underlyingClicked = true
        })
        document.body.append(anchor, host)
        window.__openTestAction = () => {
          const menu = createApp({
            render: () =>
              h(DnActionMenu, {
                anchor,
                items,
                onClose: () => menu.unmount(),
              }),
          })
          menu.mount(host)
        }
        window.__openTestAction()
      })
      await swipe(page, '.dn-action-root .sheet-handle', 15)
      assert.equal(await page.locator('.dn-action-root').count(), 1)
      await swipe(page, '.dn-action-root .sheet-handle', 100, true)
      assert.equal(await page.locator('.dn-action-root').count(), 1)
      await page
        .locator('.mobile-menu-backdrop')
        .tap({ position: { x: 10, y: 10 } })
      assert.equal(await page.locator('.dn-action-root').count(), 0)
      assert.notEqual(
        await page.evaluate(() => window.__underlyingClicked),
        true,
      )
      await page.evaluate(() => window.__openTestAction())
      if (size === '390x844-light' && process.env.CAPTURAS_A)
        await page.screenshot({
          path: join(process.env.CAPTURAS_A, 'acciones.png'),
        })
      await realSwipe(page, '.dn-action-root .sheet-handle', 160)
      assert.equal(await page.locator('.dn-action-root').count(), 0)
      await page.evaluate(async () => {
        const { createApp, h } = await import('/node_modules/.vite/deps/vue.js')
        const { default: ModalForm } =
          await import('/src/components/modals/ModalForm.vue')
        const host = document.createElement('div')
        document.body.append(host)
        const app = createApp({
          render: () =>
            h(ModalForm, {
              title: 'Locked',
              locked: true,
              onClose: () => {
                window.__lockedClosed = true
              },
            }),
        })
        app.mount(host)
        window.__unmountLocked = () => {
          app.unmount()
          host.remove()
        }
      })
      await swipe(page, '#workspaceDialog .sheet-handle', 300)
      await page.mouse.click(5, 5)
      assert.notEqual(await page.evaluate(() => window.__lockedClosed), true)
      assert.equal(await page.locator('#workspaceDialog').count(), 1)
      await page.evaluate(() => window.__unmountLocked())
      await page.evaluate(() => {
        document
          .querySelectorAll('body > button')
          .forEach((node) => node.remove())
      })
      if (size === '390x844-light') {
        await open(page, { kind: 'noteContext', noteId: 'n1' })
        await page.locator('.m-context').waitFor()
        if (process.env.CAPTURAS_A)
          await page.screenshot({
            path: join(process.env.CAPTURAS_A, 'menu-largo.png'),
          })
        const height = await page
          .locator('#workspaceDialog')
          .evaluate((el) => el.offsetHeight)
        assert.ok(45 < height * 0.25, 'flick must be below distance threshold')
        await realSwipe(page, '#workspaceDialog .workspace-head', 45, 300)
        assert.equal(await page.locator('#workspaceDialog').count(), 0)
      }
      for (const [name, state] of [
        ['templates', { kind: 'templatePicker' }],
        ['links', { kind: 'linkPicker', noteId: 'n1' }],
        ['move', { kind: 'moveTarget', target: 'note', id: 'n1' }],
        ['notebook-icon', { kind: 'notebookIcon', notebookId: 'b1' }],
        ['notebook-name', { kind: 'notebookName', parentId: null }],
        ['revisions', { kind: 'revisions', noteId: 'n1' }],
        ['ai', { kind: 'ai' }],
      ]) {
        await open(page, state)
        await checkLayout(page, name, size)
        if (name === 'move') {
          await swipe(page, '#workspaceDialog .sheet-handle', 300)
          assert.equal(await page.locator('#workspaceDialog').count(), 0)
          continue
        }
        await page.evaluate(async () => {
          ;(await import('/src/stores/modalStore.ts')).useModalStore().close()
        })
      }
      await page.close()
    }
    console.log('PASS mobile preferences and dialogs')
  } finally {
    await browser.close()
  }
} finally {
  processVite.kill()
}
