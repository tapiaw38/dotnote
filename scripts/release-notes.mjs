import { readFileSync } from 'node:fs'

const [requested, file = 'CHANGELOG.md'] = process.argv.slice(2)

function fail(message) {
  console.error(message)
  process.exit(1)
}

if (!requested) fail('Usage: release-notes.mjs <version> [changelog]')

const version = requested.replace(/^v/, '')
const lines = readFileSync(file, 'utf8').split(/\r?\n/)
const heading = (line) => line.match(/^## \[([^\]]+)\]/)?.[1]
const start = lines.findIndex((line) => heading(line) === version)

if (start === -1) fail(`${file} has no section for version ${version}`)

const rest = lines.slice(start + 1)
const end = rest.findIndex((line) => line.startsWith('## ') || /^\[[^\]]+\]:\s/.test(line))
const notes = rest.slice(0, end === -1 ? rest.length : end).join('\n').trim()

if (!notes) fail(`The section for version ${version} in ${file} is empty`)

console.log(notes)
