import { storeToRefs } from 'pinia'
import { computed } from 'vue'
import { markdownService } from '../services/markdown/markdownService'
import { useEditorStore } from '../stores/editorStore'
import { editorFontFamilyCss } from '../utils/editorTypography'
import { useSettings } from './useSettings'

export function useEditorSettings() {
  const store = useEditorStore(markdownService)()
  const { settings, updateSettings, loadSettings } = useSettings()
  const refs = storeToRefs(store)

  const hostStyle = computed(() => ({
    '--editor-font-size': `${settings.value.fontSize}px`,
    '--editor-font-family': editorFontFamilyCss(settings.value.fontFamily),
    '--editor-font-weight': settings.value.fontWeight,
    '--editor-line-height': String(settings.value.lineHeight),
  }))
  const previewStyle = computed(() => ({
    '--preview-font-size': `${settings.value.previewFontSize}px`,
  }))

  return {
    ...refs,
    settings,
    hostStyle,
    previewStyle,
    updateSettings,
    loadSettings,
    setLineNumbers: store.setLineNumbers,
    renderPreview: store.renderPreview,
    clearPreview: store.clearPreview,
  }
}
