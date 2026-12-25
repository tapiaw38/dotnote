export function shareDragText(send: (text: string) => unknown) {
  const start = (event: DragEvent) => {
    if (!event.defaultPrevented)
      send(event.dataTransfer?.getData('text/plain') ?? '')
  }
  send('')
  window.addEventListener('dragstart', start)
  return () => window.removeEventListener('dragstart', start)
}
