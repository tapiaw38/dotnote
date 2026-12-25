import type { PublishState } from '../../types/publish'
import {
  Connect,
  Disconnect,
  Publish,
  State,
  Unpublish,
} from '../../../wailsjs/go/wailsadapter/PublishAPI'

const toState = (
  value: { configured?: boolean } | null | undefined,
): PublishState => ({
  configured: value?.configured === true,
})

export const publishService = {
  state: async () => toState((await State())?.data),
  connect: async (token: string) => toState((await Connect({ token })).data),
  disconnect: async () => toState((await Disconnect()).data),
  async publish(noteId: string, html: string) {
    const { data } = await Publish({ noteId, html })
    return {
      published: Boolean(data.published),
      url: data.published?.url ?? '',
    }
  },
  async unpublish(noteId: string) {
    await Unpublish({ noteId })
  },
}
export type PublishService = typeof publishService
