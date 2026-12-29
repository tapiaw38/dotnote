import type { Ref } from 'vue'
import type { EditorView } from '../../types/layout'

export type EditorToolbarEmits = {
  view: [view: EditorView]
}

export type EditorToolbarExpose = {
  toolsButton: Ref<HTMLButtonElement | null>
}
