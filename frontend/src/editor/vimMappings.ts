import type * as VimModule from '@replit/codemirror-vim'

type Mapping = {
  lhs: string
  rhs: string
  context: string | undefined
  recursive: boolean
}

export function parseVimMappings(source: string) {
  const mappings: Mapping[] = []
  const errors: number[] = []
  const lines = source.split(/\r?\n/)
  const keys =
    /^(?:[^\s<>]|<(?:Esc|CR|Tab|Space|BS|Del|Enter|[CMS]-[A-Za-z0-9])>)+$/i
  lines.forEach((raw, index) => {
    const line = raw.trim()
    if (!line) return
    const m =
      /^(imap|nmap|vmap|map|inoremap|nnoremap|vnoremap|noremap)\s+(\S+)\s+(\S+)$/.exec(
        line,
      )
    if (
      index >= 100 ||
      raw.length > 160 ||
      !m ||
      m[2].startsWith(':') ||
      !keys.test(m[2]) ||
      !keys.test(m[3])
    ) {
      errors.push(index + 1)
      return
    }
    const context = m[1].startsWith('i')
      ? 'insert'
      : m[1].startsWith('n') && m[1] !== 'noremap'
        ? 'normal'
        : m[1].startsWith('v')
          ? 'visual'
          : undefined
    mappings.push({
      lhs: m[2],
      rhs: m[3],
      context,
      recursive: !m[1].includes('noremap'),
    })
  })
  return { mappings, errors }
}

export function installVimMappings(vim: typeof VimModule.Vim, source: string) {
  const { mappings } = parseVimMappings(source)
  for (const mapping of mappings) {
    const context = mapping.context as string
    if (mapping.recursive) vim.map(mapping.lhs, mapping.rhs, context)
    else vim.noremap(mapping.lhs, mapping.rhs, context)
  }
  return () => {
    for (const mapping of mappings.reverse())
      vim.unmap(mapping.lhs, mapping.context as string)
  }
}
