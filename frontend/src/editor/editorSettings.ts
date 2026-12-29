import { Compartment } from '@codemirror/state'
import { EditorView } from '@codemirror/view'
import type {
  EditorCallbacks,
  EditorPreferences,
  EditorSession,
} from './editor.types'
import type { createGutterController } from './gutterController'
import { inlineImageWidgets } from './imageWidgets'
import { tableToolbar } from './tableToolbar'
import { wrappingExtensions, type WrapMode } from './wrapping'

export function createEditorSettings(
  session: EditorSession,
  gutter: ReturnType<typeof createGutterController>,
  openImage: EditorCallbacks['openImage'],
) {
  const wrapping = new Compartment()
  const images = new Compartment()
  const tableBar = new Compartment()
  const attributes = new Compartment()
  let wrapMode: WrapMode = 'unwrap-at-cursor'
  let spellcheck = true
  let showImages = true
  let hideTableBar = false

  const contentAttributes = () =>
    EditorView.contentAttributes.of({
      'aria-label': 'Markdown editor',
      spellcheck: String(spellcheck),
    })
  const imageExtension = () =>
    showImages ? inlineImageWidgets(() => session.activeId, openImage) : []
  const wrappingConfig = () =>
    wrappingExtensions({
      wrap: wrapMode !== 'off',
      wrapMode,
      spellcheck,
      highlightActiveLine: gutter.activeLine(),
      cursorScrollMargin: gutter.cursorScrollMargin(),
    })

  function setWidgets(view: EditorView, preferences: EditorPreferences) {
    const nextImages = preferences.inlineImageWidgets !== false
    if (showImages !== nextImages) {
      showImages = nextImages
      view.dispatch({
        effects: images.reconfigure(imageExtension()),
      })
    }
    const nextHidden = preferences.hideTableToolbar === true
    if (hideTableBar !== nextHidden) {
      hideTableBar = nextHidden
      view.dispatch({
        effects: tableBar.reconfigure(hideTableBar ? [] : tableToolbar()),
      })
    }
  }

  return {
    tableBarExtension: () => tableBar.of(hideTableBar ? [] : tableToolbar()),
    imagesExtension: () => images.of(imageExtension()),
    wrappingExtension: () => wrapping.of(wrappingConfig()),
    attributesExtension: () => attributes.of(contentAttributes()),
    apply(view: EditorView, preferences: EditorPreferences) {
      view.requestMeasure()
      setWidgets(view, preferences)
      const nextMode: WrapMode =
        preferences.wrapMode ?? (preferences.wrap ? 'all' : 'off')
      if (
        wrapMode === nextMode &&
        spellcheck === preferences.spellcheck &&
        gutter.activeLine() === preferences.highlightActiveLine
      ) {
        return
      }
      wrapMode = nextMode
      spellcheck = preferences.spellcheck
      gutter.setActiveLine(preferences.highlightActiveLine)
      view.dispatch({
        effects: [
          wrapping.reconfigure(wrappingConfig()),
          attributes.reconfigure(contentAttributes()),
          gutter.reconfigureLineStyle(),
          gutter.reconfigure(),
        ],
      })
    },
    refreshImages(view: EditorView) {
      view.dispatch({ effects: images.reconfigure([]) })
      view.dispatch({ effects: images.reconfigure(imageExtension()) })
    },
  }
}
