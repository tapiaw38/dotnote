import { readFileSync, readdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

export const root = join(dirname(fileURLToPath(import.meta.url)), '..')
export const sourceRoot = join(root, 'frontend/src')

const require = createRequire(join(root, 'frontend/package.json'))
export const ts = require('typescript')
export const sfc = require('@vue/compiler-sfc')

function walk(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name)
    return entry.isDirectory() ? walk(path) : [path]
  })
}

export function sourceFiles() {
  return walk(sourceRoot)
    .filter((path) => /\.(ts|vue|css)$/.test(path))
    .sort()
    .map((path) => ({
      path,
      name: relative(sourceRoot, path),
      label: relative(root, path),
      text: readFileSync(path, 'utf8'),
    }))
}

export function lineOf(text, offset) {
  return text.slice(0, offset).split('\n').length
}

export function scriptBlocks(file) {
  if (file.name.endsWith('.ts')) return [{ content: file.text, offset: 0 }]
  if (!file.name.endsWith('.vue')) return []
  const { descriptor } = sfc.parse(file.text)
  return [descriptor.script, descriptor.scriptSetup]
    .filter(Boolean)
    .map((block) => ({ content: block.content, offset: block.loc.start.offset }))
}

export function parseScript(content) {
  return ts.createSourceFile('source.ts', content, ts.ScriptTarget.Latest, true, ts.ScriptKind.TS)
}
