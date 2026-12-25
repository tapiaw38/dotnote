const hex = /^#(?:[0-9a-f]{3}|[0-9a-f]{6}|[0-9a-f]{8})$/i
const rgb =
  /^rgba?\(\s*\d{1,3}%?\s*,\s*\d{1,3}%?\s*,\s*\d{1,3}%?\s*(?:,\s*(?:0|1|0?\.\d+|\d{1,3}%)\s*)?\)$/i
const hsl =
  /^hsla?\(\s*-?\d{1,3}(?:deg)?\s*,\s*\d{1,3}%\s*,\s*\d{1,3}%\s*(?:,\s*(?:0|1|0?\.\d+|\d{1,3}%)\s*)?\)$/i

export function parseColor(value: string): string | null {
  const text = value.trim()
  if (!hex.test(text) && !rgb.test(text) && !hsl.test(text)) return null
  if (
    typeof CSS !== 'undefined' &&
    CSS.supports &&
    !CSS.supports('color', text)
  )
    return null
  return text
}

export function renderSwatches(root: HTMLElement) {
  for (const code of root.querySelectorAll<HTMLElement>('code')) {
    if (code.closest('pre')) continue
    const color = parseColor(code.textContent ?? '')
    if (!color) continue
    const swatch = document.createElement('span')
    swatch.className = 'color-swatch'
    swatch.style.backgroundColor = color
    swatch.title = color
    swatch.setAttribute('aria-label', `Color ${color}`)
    code.after(swatch)
  }
}
