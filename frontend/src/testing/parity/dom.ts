export const script = (...paths: string[]) => {
  ;(window as unknown as { __dotnoteDialogs: string[] }).__dotnoteDialogs =
    paths
}

export const sleep = (ms: number) =>
  new Promise((resolve) => setTimeout(resolve, ms))

export const q = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)

export const qa = (selector: string) => [
  ...document.querySelectorAll<HTMLElement>(selector),
]

export const text = (selector: string) => q(selector)?.textContent ?? ''

export const style = (selector: string) =>
  getComputedStyle(q(selector) as Element)

export const click = (selector: string | HTMLElement | null | undefined) =>
  (typeof selector === 'string' ? q(selector) : selector)?.click()

export async function until(
  condition: () => boolean | Promise<boolean>,
  ms = 5000,
) {
  const end = Date.now() + ms
  while (Date.now() < end) {
    if (await condition()) return true
    await sleep(100)
  }
  return false
}

export function setValue(selector: string, value: string, type = 'input') {
  const input = q<HTMLInputElement>(selector)
  if (!input) throw new Error(`missing ${selector}`)
  input.value = value
  input.dispatchEvent(new Event(type, { bubbles: true }))
}

export function press(
  target: Element | Document,
  key: string,
  init: KeyboardEventInit = {},
) {
  target.dispatchEvent(
    new KeyboardEvent('keydown', {
      key,
      bubbles: true,
      cancelable: true,
      ...init,
    }),
  )
}

export const byText = (selector: string, label: string) =>
  qa(selector).find((element) => element.textContent?.trim() === label)
