import { onBeforeUnmount, onMounted, shallowRef } from 'vue'

export function useOpenDialogHost() {
  const host = shallowRef<HTMLElement | null>(null)

  function follow() {
    const open = document.querySelectorAll<HTMLElement>('dialog[open]')
    host.value = open[open.length - 1] ?? null
  }

  const observer = new MutationObserver(follow)

  onMounted(() => {
    observer.observe(document.body, { childList: true })
    follow()
  })
  onBeforeUnmount(() => observer.disconnect())

  return { host }
}
