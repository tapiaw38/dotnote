export function copyText(text: string) {
  void navigator.clipboard
    .writeText(text)
    .then(() => {
      window.dispatchEvent(new Event('dotnote:clipboard-changed'))
    })
    .catch(() => undefined)
}

export function copyMenu(x: number, y: number, label: string, text: string) {
  document.querySelector('.cm-gutter-menu')?.remove()
  const menu = document.createElement('div')
  menu.className = 'cm-gutter-menu'
  menu.setAttribute('role', 'menu')
  const button = document.createElement('button')
  button.type = 'button'
  button.textContent = label
  const close = (event?: Event) => {
    if (event?.type === 'pointerdown' && menu.contains(event.target as Node))
      return
    menu.remove()
    document.removeEventListener('pointerdown', close)
    document.removeEventListener('keydown', onKey)
  }
  const onKey = (event: KeyboardEvent) => {
    if (event.key === 'Escape') close()
  }
  button.addEventListener('click', () => {
    copyText(text)
    close()
  })
  menu.append(button)
  menu.style.left = `${x}px`
  menu.style.top = `${y}px`
  document.body.append(menu)
  document.addEventListener('pointerdown', close)
  document.addEventListener('keydown', onKey)
}
