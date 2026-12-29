export const wait = (ms: number) =>
  new Promise((resolve) => setTimeout(resolve, ms))

export function click(selector: string) {
  document.querySelector<HTMLElement>(selector)?.click()
}

export function setValue(selector: string, value: string) {
  const input = document.querySelector<HTMLInputElement>(selector)
  if (!input) return
  input.value = value
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

export function contextMenu(selector: string) {
  document
    .querySelector<HTMLElement>(selector)
    ?.dispatchEvent(
      new MouseEvent('contextmenu', { bubbles: true, cancelable: true }),
    )
}

export async function run2(id: string) {
  const { useCommands } = await import('../../composables/useCommands')
  return useCommands().run(id)
}
