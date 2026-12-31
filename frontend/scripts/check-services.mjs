import { spawn } from 'node:child_process'
import { existsSync, readdirSync } from 'node:fs'
import { homedir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { chromium } from 'playwright-core'

const viteBin = fileURLToPath(new URL('../node_modules/vite/bin/vite.js', import.meta.url))

const port = process.env.PORT ?? '5197'
const url = `http://localhost:${port}/`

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

const stub = `
const wrapped=['LoadLibrary','SearchNotes','ListTemplates','GetWorkspaceSettings','GetOnboarding','GetUIState','Status','Get:AgentAPI'];
window.go=new Proxy({},{get:()=>new Proxy({},{get:(_,api)=>new Proxy({},{get:(_,m)=>async(...args)=>(window.requests??=[]).push([m,args])&&wrapped.includes(m)||wrapped.includes(m+':'+api)?{data:null}:null})})});
window.runtime=new Proxy({},{get:()=>()=>{}});
`

const checks = `
async () => {
  const out = []
  const check = (name, ok) => out.push([name, Boolean(ok)])
  const lib = (await import('/src/services/library/libraryService.ts')).libraryService
  const loaded = await lib.load()
  check('library.load null → empty collections', Array.isArray(loaded.notebooks) && Array.isArray(loaded.notes) && Array.isArray(loaded.templates))
  const found = await lib.search({ notebookId: null, search: '', tag: '', status: '', pinnedOnly: false, order: 'updated-desc' })
  check('library.search null → no ids and no terms', found.ids.length === 0 && found.terms.length === 0)
  check('library.backlinks null → []', Array.isArray(await lib.backlinks('n')))
  const origin = { client: 'Codex', project: 'api', branch: 'main', commit: 'abcdef0', at: 42 }
  await lib.bulkRestore([{ id: 'n', notebookId: null, title: 'N', body: '', tags: [], status: 'Active', updatedAt: 1, origin }])
  const restored = window.requests.findLast(([method]) => method === 'BulkRestore')[1][0].notes[0]
  check('library.bulkRestore keeps the agent origin', JSON.stringify(restored.origin) === JSON.stringify(origin))
  check('library.listTemplates null → []', Array.isArray(await lib.listTemplates()))
  const agent = await (await import('/src/services/agent/agentService.ts')).agentService.state()
  check('agent.state null → empty lists', [agent.books, agent.clients, agent.pending, agent.activity].every(Array.isArray))
  check('agent.state null → custom templates remain private', agent.shareCustomTemplates === false)
  const ai = await (await import('/src/services/ai/aiService.ts')).aiService.state()
  check('ai.state null → providers []', Array.isArray(ai.providers))
  const backup = await (await import('/src/services/backup/backupService.ts')).backupService.automatic()
  check('backup.automatic null → status', backup.lastSaved === null && backup.folder === '')
  const settings = (await import('/src/services/settings/settingsService.ts')).settingsService
  const prefs = await settings.get()
  check('settings.get null → defaults', prefs.order === 'updated-desc' && typeof prefs.shortcuts === 'object')
  check('settings.onboarding null → completed []', Array.isArray((await settings.onboarding()).completed))
  check('folderSync.status null → []', Array.isArray(await (await import('/src/services/folderSync/folderSyncService.ts')).folderSyncService.status()))
  check('markdown.outline null → []', Array.isArray(await (await import('/src/services/markdown/markdownService.ts')).markdownService.outline('x')))
  check('uiState.get null → {}', typeof (await (await import('/src/services/uiState/uiStateService.ts')).uiStateService.get()) === 'object')
  const web = (await import('/src/services/webpage/webPageService.ts')).webPageService
  check('webPage.title null → empty', (await web.title('https://example.com')) === '')
  check('webPage.snippet null → null', (await web.snippet('https://github.com/o/r/blob/m/a#L1')) === null)
  const paths = await import('/src/utils/paths.ts')
  const windows = 'C:\\\\Users\\\\a b\\\\notes\\\\Plan.md'
  check('paths.posix name and folder', paths.baseName('/home/a/Plan.md') === 'Plan.md' && paths.directoryName('/home/a/Plan.md') === '/home/a')
  check('paths.posix root', paths.directoryName('/Plan.md') === '/')
  check('paths.posix keeps a backslash in a name', paths.baseName('/home/a/b\\\\c.md') === 'b\\\\c.md')
  check('paths.windows name and folder', paths.baseName(windows) === 'Plan.md' && paths.directoryName(windows) === 'C:\\\\Users\\\\a b\\\\notes')
  check('paths.windows accepts both separators', paths.baseName('C:/a\\\\Plan.md') === 'Plan.md' && paths.directoryName('C:\\\\a/Plan.md') === 'C:\\\\a')
  check('paths.windows drive root', paths.directoryName('C:\\\\Plan.md') === 'C:\\\\')
  check('paths.quoting per system', paths.shellArgument(windows) === '"' + windows + '"' && paths.shellArgument("/home/a'b") === "'/home/a'\\\\''b'")
  return out
}
`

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
  const page = await browser.newPage()
  await page.addInitScript(stub)
  await page.goto(url)
  await page.waitForTimeout(800)
  const results = await page.evaluate(`(${checks})()`)
  for (const [name, ok] of results)
    console.log(`${ok ? 'PASS' : 'FAIL'} ${name}`)
  failed = results.filter(([, ok]) => !ok).length
  await browser.close()
} catch (error) {
  console.error(error)
} finally {
  vite.kill()
}
process.exit(failed ? 1 : 0)
