import { sourceFiles } from './frontend-sources.mjs'

const maxLines = 200

const oversizedFiles = [
  'components/editor/EditorPane.vue',
  'components/editor/MarkdownPreview.vue',
  'components/modals/CommandPalette.vue',
  'components/modals/NotebookContextModal.vue',
  'components/modals/PathModal.vue',
  'components/notes/NoteListPane.vue',
  'components/preferences/PrefAgentBridge.vue',
  'components/preferences/PrefEditing.vue',
  'components/preferences/PrefIntegrations.vue',
  'components/sidebar/AppSidebar.vue',
  'composables/useLibrary.ts',
  'composables/useMarkdownEditor.ts',
  'composables/useNoteList.ts',
  'composables/useShortcuts.ts',
  'editor/agentChanges.ts',
  'editor/autocomplete.ts',
  'editor/imageWidgets.ts',
  'editor/listKeys.ts',
  'editor/markdownEditor.ts',
  'editor/suggestions.ts',
  'editor/table.ts',
  'editor/urlPaste.ts',
  'services/library/libraryService.ts',
  'stores/libraryStore.ts',
  'styles/app.css',
  'styles/probe.css',
  'styles/shell.css',
  'testing/agentHooks.ts',
  'testing/captureHooks.ts',
  'testing/parityHooks.ts',
]

const sizes = new Map(sourceFiles().map((file) => [file.name, file.text.split('\n').length - 1]))
const violations = []

for (const [name, lines] of sizes) {
  if (lines > maxLines && !oversizedFiles.includes(name)) violations.push(`${name} has ${lines} lines`)
}
for (const name of oversizedFiles) {
  if (!(sizes.get(name) > maxLines)) violations.push(`remove ${name} from oversizedFiles`)
}

for (const violation of violations) console.log(violation)
console.log(`frontend files over ${maxLines} lines: ${violations.length}`)
if (violations.length) process.exit(1)
