import {
  GitHubSnippet,
  PageTitle,
} from '../../../wailsjs/go/wailsadapter/WebPageAPI'
import type { CodeSnippet } from '../../types/webpage'

export const webPageService = {
  title: async (url: string): Promise<string> =>
    (await PageTitle({ url }))?.data?.title ?? '',
  snippet: async (url: string): Promise<CodeSnippet | null> => {
    const data = (await GitHubSnippet({ url }))?.data
    return data ? { ...data } : null
  },
}

export type WebPageService = typeof webPageService
