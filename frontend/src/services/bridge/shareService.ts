import { Share } from '@capacitor/share'

const shareLimit = 100_000

function shareCanceled(error: unknown) {
  if (!(error instanceof Error)) return false
  return (
    error.name === 'AbortError' ||
    error.message === 'Share canceled' ||
    error.message === 'Abort due to cancellation of share.'
  )
}

export const shareService = {
  tooLong: (text: string) => text.length > shareLimit,
  shareText: async (title: string, text: string) => {
    try {
      await Share.share({ title, text })
    } catch (error) {
      if (!shareCanceled(error)) throw error
    }
  },
}

export type ShareService = typeof shareService
