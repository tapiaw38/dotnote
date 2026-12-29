import type { usePreferences } from './usePreferences'

export function usePreferenceInputs(
  commit: ReturnType<typeof usePreferences>['commit'],
) {
  const clamp = (value: number, min: number, max: number, fallback: number) =>
    Number.isFinite(value) ? Math.max(min, Math.min(max, value)) : fallback

  function toggle(
    key:
      | 'wrap'
      | 'highlightActiveLine'
      | 'statusBars'
      | 'spellcheck'
      | 'inlineImageWidgets'
      | 'vimMode'
      | 'vimRelativeLineNumbers'
      | 'vimSystemClipboard',
    event: Event,
  ) {
    void commit({ [key]: (event.target as HTMLInputElement).checked })
  }

  function number(
    key: 'fontSize' | 'lineHeight' | 'cursorScrollMargin',
    event: Event,
    min: number,
    max: number,
    fallback: number,
  ) {
    const input = event.target as HTMLInputElement
    const value = clamp(input.valueAsNumber, min, max, fallback)
    if (key === 'cursorScrollMargin') {
      const margin = Math.round(value)
      input.value = String(margin)
      void commit({ cursorScrollMargin: margin })
    } else {
      void commit({ [key]: value })
    }
  }

  return { toggle, number }
}
