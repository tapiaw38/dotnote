import { shallowRef } from 'vue'

export const capabilities = shallowRef<ReadonlySet<string> | null>(null)

export function setCapabilities(names: string[]) {
  capabilities.value = new Set(names)
}
