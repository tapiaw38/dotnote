export function linkAt(event: Event) {
  return event.target instanceof Element ? event.target.closest('a') : null
}

export function holdLink(event: Event) {
  if (linkAt(event)) event.preventDefault()
}

export function opensOutside(href: string) {
  return /^(https?|mailto):/i.test(href)
}

export function holdMiddleClick(event: MouseEvent) {
  if (event.button !== 1) return
  if (event.target instanceof Element && event.target.closest('input')) return
  event.preventDefault()
}
