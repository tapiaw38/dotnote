import {
  HighlightStyle,
  LanguageDescription,
  syntaxHighlighting,
} from '@codemirror/language'
import { css } from '@codemirror/lang-css'
import { javascript } from '@codemirror/lang-javascript'
import { json } from '@codemirror/lang-json'
import { python } from '@codemirror/lang-python'
import { tags } from '@lezer/highlight'

export const fencedLanguages = [
  LanguageDescription.of({
    name: 'JavaScript',
    alias: ['js', 'jsx', 'mjs'],
    support: javascript({ jsx: true }),
  }),
  LanguageDescription.of({
    name: 'TypeScript',
    alias: ['ts', 'tsx'],
    support: javascript({ typescript: true, jsx: true }),
  }),
  LanguageDescription.of({ name: 'Python', alias: ['py'], support: python() }),
  LanguageDescription.of({ name: 'JSON', support: json() }),
  LanguageDescription.of({ name: 'CSS', support: css() }),
]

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
