#!/usr/bin/env node
// Generates frontend/src/editor/data/emoji.json from the public emoji-data
// catalog (short_names -> Unicode). Run with: node scripts/gen-emoji.mjs
import { writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const source =
  process.env.EMOJI_DATA ??
  'https://raw.githubusercontent.com/iamcal/emoji-data/master/emoji.json'
let rows
if (source.startsWith('/') || source.startsWith('file:')) {
  const { readFile } = await import('node:fs/promises')
  rows = JSON.parse(await readFile(source.replace(/^file:\/\//, ''), 'utf8'))
} else {
  const response = await fetch(source)
  if (!response.ok) throw new Error(`emoji-data fetch failed: ${response.status}`)
  rows = await response.json()
}
const out = {}
for (const row of rows) {
  const codepoints = String(row.unified ?? '')
    .split('-')
    .map((part) => parseInt(part, 16))
    .filter(Number.isFinite)
  if (!codepoints.length) continue
  const emoji = String.fromCodePoint(...codepoints)
  for (const name of row.short_names ?? []) {
    if (name && !(name in out)) out[name] = emoji
  }
}
const sorted = Object.fromEntries(
  Object.entries(out).sort(([a], [b]) => a.localeCompare(b)),
)
const here = dirname(fileURLToPath(import.meta.url))
const target = join(here, '..', 'src', 'editor', 'data', 'emoji.json')
writeFileSync(target, JSON.stringify(sorted) + '\n')
console.log(`wrote ${Object.keys(sorted).length} emoji to ${target}`)
