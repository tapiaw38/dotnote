export function normalizeCombo(event: KeyboardEvent, allowPlain: boolean) {
  if (event.altKey || event.metaKey || event.repeat) return ''
  if (!event.ctrlKey) {
    if (!allowPlain || event.shiftKey) return ''
    const key = event.key.length === 1 ? event.key.toUpperCase() : ''
    return key.length === 1 && /[A-Z/,]/.test(key) ? key : ''
  }
  const key = event.key.length === 1 ? event.key.toUpperCase() : event.key
  return `Ctrl+${event.shiftKey ? 'Shift+' : ''}${key}`
}

export function splitKeys(keys: string) {
  return keys
    .replace(/\s*\+\s*/g, '+')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
    .map((part) =>
      part.replace(
        /^Ctrl\+(Shift\+)?([a-z,/])$/i,
        (_m, shift: string | undefined, key: string) =>
          `Ctrl+${shift ? 'Shift+' : ''}${key.toUpperCase()}`,
      ),
    )
}
