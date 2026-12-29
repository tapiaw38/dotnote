import { useEditorSettings } from './useEditorSettings'

export function useSidebarKeys() {
  const { settings } = useEditorSettings()

  function onVimSidebarKey(event: KeyboardEvent) {
    const target = event.target as HTMLElement | null
    if (
      !settings.value.vimMode ||
      !target ||
      document.querySelector('dialog[open], [role="dialog"], [role="menu"]') ||
      event.ctrlKey ||
      event.altKey ||
      event.metaKey ||
      event.isComposing ||
      target.closest(
        'input,textarea,select,[contenteditable=true],[role=menu],dialog',
      ) ||
      !['h', 'j', 'k', 'l'].includes(event.key)
    )
      return
    const root = event.currentTarget as HTMLElement
    const items = [
      ...root.querySelectorAll<HTMLButtonElement>(
        '.all-nav, .side-filter:not(#leaveWorkspace), .book-select',
      ),
    ].filter((item) => item.getClientRects().length && !item.disabled)
    const current = items.findIndex((item) => item === target)
    if (current < 0) return
    if (event.key === 'j' || event.key === 'k') {
      const next = items[current + (event.key === 'j' ? 1 : -1)]
      if (next) {
        next.focus()
        next.click()
      }
    } else {
      const caret = target
        .closest('.book-row')
        ?.querySelector<HTMLButtonElement>('button.book-caret')
      const expanded = caret?.getAttribute('aria-expanded') === 'true'
      if (
        caret &&
        ((event.key === 'h' && expanded) || (event.key === 'l' && !expanded))
      )
        caret.click()
    }
    event.preventDefault()
  }

  return { onVimSidebarKey }
}
