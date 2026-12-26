import { HighlightStyle, syntaxHighlighting } from '@codemirror/language'
import { tags } from '@lezer/highlight'

export { languages as fencedLanguages } from '@codemirror/language-data'

export const palette = syntaxHighlighting(
  HighlightStyle.define([
    { tag: tags.heading, color: 'var(--markdown-heading)', fontWeight: '700' },
    { tag: tags.strong, fontWeight: '700' },
    { tag: tags.emphasis, fontStyle: 'italic' },
    { tag: tags.strikethrough, textDecoration: 'line-through' },
    { tag: tags.monospace, color: 'var(--md-code)' },
    { tag: tags.processingInstruction, color: 'var(--markdown-marker)' },
    { tag: [tags.link, tags.url], color: 'var(--md-link)' },
    { tag: tags.quote, color: 'var(--muted)', fontStyle: 'italic' },
    {
      tag: [tags.keyword, tags.controlKeyword, tags.operatorKeyword],
      color: 'var(--md-keyword)',
    },
    {
      tag: [tags.string, tags.special(tags.string)],
      color: 'var(--md-string)',
    },
    {
      tag: [tags.number, tags.bool, tags.null, tags.atom],
      color: 'var(--md-literal)',
    },
    { tag: tags.comment, color: 'var(--muted)', fontStyle: 'italic' },
    {
      tag: [tags.typeName, tags.definition(tags.function(tags.variableName))],
      color: 'var(--md-link)',
    },
  ]),
)
