import {
  Outline,
  Render,
  RenderNote,
} from '../../../wailsjs/go/wailsadapter/MarkdownAPI'

export const markdownService = {
  render: async (source: string) => (await Render({ source }))?.data ?? '',
  renderNote: async (noteId: string, source: string) =>
    (await RenderNote({ noteId, source }))?.data ?? '',
  outline: async (source: string) =>
    ((await Outline({ source }))?.data ?? []).map((heading) => ({
      ...heading,
    })),
}

export type MarkdownService = typeof markdownService
