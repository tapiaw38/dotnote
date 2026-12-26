import { useNotices } from './useNotices'

export function useCopyCode() {
  const { fail } = useNotices()

  return async (text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch (error) {
      fail(error)
      return false
    }
  }
}
