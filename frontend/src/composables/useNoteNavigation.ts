import { useNoteList } from './useNoteList'
import { nextTick, reactive } from 'vue'
import { markdownService } from '../services/markdown/markdownService'
import { useUiStore } from '../stores/uiStore'
import { getEditorBridge } from './useCommands'

export function useNoteNavigation() {
  const library = reactive(useNoteList())
  const ui = useUiStore()

  async function revealHeading(noteId: string, headingId: string) {
    const note = library.selectedNote
    if (!note || note.id !== noteId) return
    const headings = await markdownService.outline(note.body)
    const heading = headings.find((item) => item.id === headingId)
    if (!heading) {
      ui.error = `Heading not found: ${headingId}`
      return
    }
    if (ui.view !== 'preview') getEditorBridge()?.goToLine(heading.line)
    if (ui.view !== 'edit') {
      await nextTick()
      await new Promise((resolve) => setTimeout(resolve, 250))
      document
        .querySelector<HTMLElement>(
          `#preview [data-heading="${CSS.escape(headingId)}"]`,
        )
        ?.scrollIntoView({ block: 'start' })
    }
  }

  async function revealLines(noteId: string, from: number, to: number) {
    const note = library.selectedNote
    if (!note || note.id !== noteId) return
    if (ui.view === 'preview') ui.view = 'edit'
    await nextTick()
    getEditorBridge()?.selectLines(from, to)
  }

  return { revealHeading, revealLines }
}
