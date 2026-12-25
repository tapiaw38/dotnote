import type { Note } from '../types/library'
import type { ActionMenuItem } from '../types/menu'

export function noteToolsMenuItems(
  note: Pick<Note, 'pinned'>,
): ActionMenuItem[] {
  return [
    { id: 'outline', label: 'Outline' },
    { id: 'link', label: 'Insert note link' },
    { type: 'separator' },
    { id: 'attachFiles', label: 'Attach files…' },
    { id: 'pasteImage', label: 'Paste image' },
    { type: 'separator' },
    { id: 'revisions', label: 'Revision history' },
    { id: 'saveTemplate', label: 'Save as template' },
    { id: 'inlineAi', label: 'Edit with AI…' },
    { type: 'separator' },
    { id: 'pin', label: note.pinned ? 'Unpin note' : 'Pin note' },
    { id: 'export', label: 'Export Markdown…' },
    { id: 'trashNote', label: 'Move to Trash' },
  ]
}
