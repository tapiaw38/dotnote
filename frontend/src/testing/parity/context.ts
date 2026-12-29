import { reactive } from 'vue'
import { useCommands } from '../../composables/useCommands'
import { useEditorSettings } from '../../composables/useEditorSettings'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useNoteSave } from '../../composables/useNoteSave'
import { useTheme } from '../../composables/useTheme'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { q, text } from './dom'

export function createParityContext() {
  const library = reactive({
    ...useLibrary(),
    ...useNoteList(),
    ...useNoteSave(),
  })
  const ui = useUiStore()
  const { setTheme } = useTheme()
  const modal = useModalStore()
  const editor = reactive(useEditorSettings())
  const { run } = useCommands()
  const firstLine = () => text('.cm-line')
  const cmContent = () => q('.cm-content') as HTMLElement
  const noteByTitle = (title: string) =>
    library.allNotes.find((note) => note.title === title)
  return {
    library,
    ui,
    setTheme,
    modal,
    editor,
    run,
    firstLine,
    cmContent,
    noteByTitle,
  }
}

export type ParityContext = ReturnType<typeof createParityContext>
