import { capabilities } from '../services/bridge/capabilities'

const isMobile = import.meta.env.MODE === 'mobile'

export function usePlatform() {
  return {
    isMobile,
    has: (api: string) => capabilities.value?.has(api) ?? !isMobile,
  }
}
