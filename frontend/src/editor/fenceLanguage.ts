import { LanguageDescription } from '@codemirror/language'
import { languages } from '@codemirror/language-data'

const identifierShape = /^[\w+#.-]+$/

export function fenceIdentifier(
  { name, alias }: Pick<LanguageDescription, 'name' | 'alias'>,
  typed = '',
) {
  const query = typed.toLowerCase()
  if (query && [name.toLowerCase(), ...alias].includes(query)) return query
  const lower = name.toLowerCase()
  if (identifierShape.test(lower)) return lower
  return alias.find((value) => identifierShape.test(value)) ?? ''
}

export function fileLanguage(filename: string) {
  const description = LanguageDescription.matchFilename(languages, filename)
  if (!description) return 'text'
  const extension = filename.slice(filename.lastIndexOf('.') + 1)
  return fenceIdentifier(description, extension) || 'text'
}
