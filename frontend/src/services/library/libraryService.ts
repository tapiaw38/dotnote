import { noteCalls } from './noteCalls'
import { notebookCalls } from './notebookCalls'
import { templateCalls } from './templateCalls'
import { libraryCalls } from './libraryCalls'

export const libraryService = {
  ...noteCalls,
  ...notebookCalls,
  ...templateCalls,
  ...libraryCalls,
}

export type LibraryService = typeof libraryService
