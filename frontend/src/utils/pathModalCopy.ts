import type { PathPurpose } from '../types/modal'

export function pathModalCopy(
  purpose: PathPurpose,
  relinking: boolean,
  restoring: boolean,
) {
  switch (purpose) {
    case 'importFile':
      return {
        title: 'Import Markdown file',
        icon: 'download',
        hint: 'Import one .md or .markdown file as a note. The source file is not changed.',
        action: 'Choose file…',
      }
    case 'importFolder':
      return {
        title: 'Import Markdown folder',
        icon: 'download',
        hint: 'Import every .md and .markdown file in a folder, including nested folders. Source files are not changed.',
        action: 'Choose folder…',
      }
    case 'importFolderAsNotebook':
      return {
        title: 'Import Markdown folder',
        icon: 'download',
        hint: 'Import a folder of Markdown files as a new notebook. Source files are not changed.',
        action: 'Choose folder…',
      }
    case 'syncFolder':
      return {
        title: 'Folder sync',
        icon: 'folder',
        hint: 'Keep Markdown files in a folder and this notebook synchronized. Conflicts and deletions are preserved.',
        action: relinking ? 'Change folder' : 'Choose folder…',
      }
    case 'exportNote':
      return {
        title: 'Export Markdown',
        icon: 'download',
        hint: 'Write this note as a Markdown file. Attachments are saved next to it.',
        action: 'Choose destination…',
      }
    case 'backupSave':
      return {
        title: 'Save backup',
        icon: 'folder',
        hint: 'Includes notes, links, metadata, Trash, templates, attachments and note revisions.',
        action: 'Choose destination…',
      }
    case 'backupRestore':
      return {
        title: restoring ? 'Replace the library?' : 'Restore backup',
        icon: 'folder',
        hint: restoring
          ? 'The current library will be replaced by the backup. A recovery copy of your current data is kept in the profile.'
          : 'Replaces the library after confirmation and keeps a recovery copy of your current data.',
        action: restoring ? 'Replace library' : 'Choose backup…',
      }
    default:
      return {
        title: 'Export Markdown',
        icon: 'download',
        hint: 'Exports notes and notebooks into a new folder inside the chosen location.',
        action: 'Choose folder…',
      }
  }
}
