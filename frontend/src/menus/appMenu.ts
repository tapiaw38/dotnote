import type { ActionMenuItem } from '../types/menu'

const separator: ActionMenuItem = { type: 'separator' }

export const appMenuItems: ActionMenuItem[] = [
  {
    label: 'File',
    items: [
      { id: 'newNote', label: 'New Note' },
      { id: 'templates', label: 'New Note from Template…' },
      { id: 'newNotebook', label: 'New Notebook…' },
      {
        label: 'Import',
        items: [
          { id: 'importMarkdown', label: 'from Markdown files…' },
          { id: 'importMarkdownFolder', label: 'from Markdown folders…' },
        ],
      },
      separator,
      { id: 'library', label: 'Library & Backups…' },
      { id: 'settings', label: 'Preferences…' },
      { id: 'integrations', label: 'Agent Integrations…' },
      separator,
      { id: 'quit', label: 'Quit', shortcut: 'Ctrl+Q' },
    ],
  },
  {
    label: 'Edit',
    items: [
      { id: 'undo', label: 'Undo', shortcut: 'Ctrl+Z' },
      { id: 'redo', label: 'Redo', shortcut: 'Ctrl+Shift+Z' },
      separator,
      { id: 'cut', label: 'Cut', shortcut: 'Ctrl+X' },
      { id: 'copy', label: 'Copy', shortcut: 'Ctrl+C' },
      { id: 'paste', label: 'Paste', shortcut: 'Ctrl+V' },
      { id: 'delete', label: 'Delete' },
      separator,
      { id: 'selectAll', label: 'Select All', shortcut: 'Ctrl+A' },
    ],
  },
  {
    label: 'Note',
    items: [
      { id: 'noteTools', label: 'Note Tools…' },
      { id: 'inlineAi', label: 'Edit with AI…' },
      { id: 'attachFiles', label: 'Attach Files…' },
      { id: 'pasteImage', label: 'Paste Image' },
      { id: 'outline', label: 'Outline…' },
      { id: 'revisions', label: 'Revision History…' },
      { id: 'duplicate', label: 'Duplicate' },
      { id: 'markAllRead', label: 'Mark All as Read' },
      { id: 'pin', label: 'Pin / Unpin' },
      { id: 'export', label: 'Export Markdown…' },
      separator,
      { id: 'trashNote', label: 'Move to Trash' },
    ],
  },
  {
    label: 'View',
    items: [
      { id: 'edit', label: 'Editor' },
      { id: 'split', label: 'Split Editor and Preview' },
      { id: 'preview', label: 'Preview' },
      separator,
      { id: 'sidebar', label: 'Toggle Sidebar' },
      { id: 'focus', label: 'Toggle Focus Mode' },
      { id: 'distractionFree', label: 'Toggle Distraction Free' },
      separator,
      { id: 'fullscreen', label: 'Toggle Full Screen', shortcut: 'F11' },
    ],
  },
  {
    label: 'Navigate',
    items: [
      { id: 'quick', label: 'Quick Open…' },
      { id: 'goToNotebook', label: 'Go to Notebook…' },
      { id: 'back', label: 'Previous Note' },
      { id: 'forward', label: 'Next Note' },
      separator,
      { id: 'all', label: 'All Notes' },
      { id: 'pinned', label: 'Pinned Notes' },
      { id: 'browseTemplates', label: 'Templates' },
      { id: 'activity', label: 'Activity' },
      { id: 'trash', label: 'Trash' },
    ],
  },
  {
    label: 'Help',
    items: [
      { id: 'gettingStarted', label: 'Get Started' },
      { id: 'shortcuts', label: 'Keyboard Shortcuts…' },
    ],
  },
]
