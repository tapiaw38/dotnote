export const sleep = (ms: number) =>
  new Promise((resolve) => setTimeout(resolve, ms))

export const q = <T extends HTMLElement = HTMLElement>(selector: string) =>
  document.querySelector<T>(selector)

export const qa = (selector: string) => [
  ...document.querySelectorAll<HTMLElement>(selector),
]

export const text = (selector: string) => q(selector)?.textContent?.trim() ?? ''

export const click = (target: string | HTMLElement | null | undefined) =>
  (typeof target === 'string' ? q(target) : target)?.click()

export async function until(condition: () => boolean, ms = 8000) {
  const end = Date.now() + ms
  while (Date.now() < end) {
    if (condition()) return true
    await sleep(80)
  }
  return false
}

export function setValue(selector: string, value: string, type = 'input') {
  const input = q<HTMLInputElement | HTMLSelectElement>(selector)
  if (!input) throw new Error(`missing ${selector}`)
  input.value = value
  input.dispatchEvent(new Event(type, { bubbles: true }))
}

export async function pickSetup(label: string) {
  click('#agentCommands .dn-select')
  await until(() => qa('.dn-select-option').length > 0)
  click(
    qa('.dn-select-option').find(
      (option) => option.textContent?.trim() === label,
    ),
  )
  await sleep(150)
}

export const buttonByText = (label: string) =>
  qa('#workspaceContent button').find(
    (button) => button.textContent?.trim() === label,
  )
