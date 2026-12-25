import { storeToRefs } from 'pinia'
import { renderExportPages } from '../preview/exportRenderer'
import { exportService } from '../services/export/exportService'
import { markdownService } from '../services/markdown/markdownService'
import { publishService } from '../services/publish/publishService'
import { usePublishStore } from '../stores/publishStore'
import { useUiStore } from '../stores/uiStore'
import { useLibrary } from './useLibrary'
import { useNotices } from './useNotices'

export function usePublish() {
  const store = usePublishStore(publishService)()
  const { findNote, reload } = useLibrary()
  const { attempt } = useNotices()
  const ui = useUiStore()
  const { configured } = storeToRefs(store)

  async function publishNote(id: string) {
    const note = findNote(id)
    if (!note) return
    await attempt(async () => {
      const [page] = await renderExportPages([note], markdownService.render)
      const html = await exportService.standaloneNoteHTML(page)
      const result = await store.publish(id, html)
      await reload()
      if (result.url)
        await navigator.clipboard.writeText(result.url).catch(() => undefined)
      ui.notify(
        result.url
          ? 'Published. Public link copied to clipboard.'
          : 'Published.',
      )
    })
  }

  async function unpublishNote(id: string) {
    await attempt(async () => {
      await store.unpublish(id)
      await reload()
      ui.notify('Unpublished. The remote Gist was deleted.')
    })
  }

  return {
    configured,
    load: store.load,
    connect: store.connect,
    disconnect: store.disconnect,
    publishNote,
    unpublishNote,
  }
}
