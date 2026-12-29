import { q } from './dom'

export const sidebarGetStartedAboveAllNotes = {
  name: 'sidebar: Get started above All Notes',
  run: async () =>
    Boolean(
      q('#getStarted')!.compareDocumentPosition(q('#allNotes')!) &
      Node.DOCUMENT_POSITION_FOLLOWING,
    ),
}
