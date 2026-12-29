export function parsePaletteQuery(query: string) {
  const value = query.trimStart()
  if (value.startsWith('>'))
    return { source: 'commands', text: value.slice(1).trim() }
  if (value.startsWith('[]'))
    return { source: 'todos', text: value.slice(2).trim() }
  if (value.startsWith('#'))
    return { source: 'tags', text: value.slice(1).trim() }
  if (value.startsWith('@'))
    return { source: 'headings', text: value.slice(1).trim() }
  if (value.startsWith('/'))
    return { source: 'notebooks', text: value.slice(1).trim() }
  return { source: 'all', text: value.trim() }
}
