import { sourceFiles } from './frontend-sources.mjs'

const maxLines = 200

const violations = sourceFiles()
  .map((file) => ({ name: file.name, lines: file.text.split('\n').length - 1 }))
  .filter((file) => file.lines > maxLines)
  .map((file) => `${file.name} has ${file.lines} lines`)

for (const violation of violations) console.log(violation)
console.log(`frontend files over ${maxLines} lines: ${violations.length}`)
if (violations.length) process.exit(1)
