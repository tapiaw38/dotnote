<script setup lang="ts">
import { baseName, directoryName } from '../../utils/paths'
import { useLibraryIo } from '../../composables/useLibraryIo'
import { useBackup } from '../../composables/useBackup'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { useFolderSync } from '../../composables/useFolderSync'
import type { PathModalProps } from './PathModal.types'
import { computed, ref, reactive } from 'vue'
import type { RelinkPreview } from '../../types/folderSync'
import { useModalStore } from '../../stores/modalStore'
import { useUiStore } from '../../stores/uiStore'
import { errorMessage } from '../../utils/errors'
import DnDropdown from '../common/DnDropdown.vue'
import ModalForm from './ModalForm.vue'
import { notebookMenuItems } from '../../utils/notebookItems'

const props = defineProps<PathModalProps>()
const store = reactive({ ...useLibrary(), ...useNoteList() })
const modal = useModalStore()
const ui = useUiStore()

const destination = ref(props.notebookId ?? '')
const keepSync = ref(false)
const busy = ref(false)
const failure = ref('')
const restorePath = ref('')
const relink = ref<RelinkPreview | null>(null)
const sync = reactive(useFolderSync())
const io = useLibraryIo()
const backup = useBackup()

const copy = computed(() => {
  switch (props.purpose) {
    case 'importFile':
      return {
        title: 'Import Markdown file',
        icon: 'download',
        hint: 'Import one .md or .markdown file as a note. The source file is not changed.',
        action: 'Choose file…',
      }
    case 'importFolder':
      return {
        title: 'Import Markdown folder',
        icon: 'download',
        hint: 'Import every .md and .markdown file in a folder, including nested folders. Source files are not changed.',
        action: 'Choose folder…',
      }
    case 'importFolderAsNotebook':
      return {
        title: 'Import Markdown folder',
        icon: 'download',
        hint: 'Import a folder of Markdown files as a new notebook. Source files are not changed.',
        action: 'Choose folder…',
      }
    case 'syncFolder':
      return {
        title: 'Folder sync',
        icon: 'folder',
        hint: 'Keep Markdown files in a folder and this notebook synchronized. Conflicts and deletions are preserved.',
        action: relink.value ? 'Change folder' : 'Choose folder…',
      }
    case 'exportNote':
      return {
        title: 'Export Markdown',
        icon: 'download',
        hint: 'Write this note as a Markdown file. Attachments are saved next to it.',
        action: 'Choose destination…',
      }
    case 'backupSave':
      return {
        title: 'Save backup',
        icon: 'folder',
        hint: 'Includes notes, links, metadata, Trash, templates, attachments and note revisions.',
        action: 'Choose destination…',
      }
    case 'backupRestore':
      return {
        title: restorePath.value ? 'Replace the library?' : 'Restore backup',
        icon: 'folder',
        hint: restorePath.value
          ? 'The current library will be replaced by the backup. A recovery copy of your current data is kept in the profile.'
          : 'Replaces the library after confirmation and keeps a recovery copy of your current data.',
        action: restorePath.value ? 'Replace library' : 'Choose backup…',
      }
    default:
      return {
        title: 'Export Markdown',
        icon: 'download',
        hint: 'Exports notes and notebooks into a new folder inside the chosen location.',
        action: 'Choose folder…',
      }
  }
})

const importing = computed(() => props.purpose.startsWith('import'))
const withDestination = computed(
  () => props.purpose === 'importFile' || props.purpose === 'importFolder',
)
const items = computed(() =>
  notebookMenuItems(store.notebooks, { root: 'Top level / unfiled' }),
)
const destinationLabel = computed(
  () =>
    items.value.find((item) => item.value === destination.value)?.label ?? '',
)

function pick() {
  switch (props.purpose) {
    case 'importFile':
      return io.pickMarkdownFile()
    case 'backupRestore':
      return backup.pickBackupFile()
    case 'backupSave':
      return backup.pickBackupDestination()
    case 'exportNote': {
      const note = store.allNotes.find((item) => item.id === props.noteId)
      return io.pickMarkdownDestination(`${note?.title || 'note'}.md`)
    }
    default:
      return io.pickFolder()
  }
}

async function perform(value: string) {
  const book = destination.value || null
  switch (props.purpose) {
    case 'importFile': {
      const id = await io.importFile(value, book)
      if (keepSync.value && book) {
        await sync.enable(directoryName(value), book, [baseName(value)])
      }
      modal.close()
      await store.reload()
      if (id) await store.openNote(id)
      ui.notify('Imported 1 Markdown file.')
      return
    }
    case 'importFolder':
    case 'importFolderAsNotebook': {
      const asNotebook = props.purpose === 'importFolderAsNotebook'
      const count = await io.importFolder(
        value,
        asNotebook ? store.workspaceId : book,
        asNotebook,
      )
      if (!count) {
        failure.value = 'No .md or .markdown files found in that folder.'
        return
      }
      if (keepSync.value && book) await sync.enable(value, book)
      modal.close()
      await store.reload()
      if (book) await store.showNotebook(book)
      ui.notify(`Imported ${count} Markdown ${count === 1 ? 'file' : 'files'}.`)
      return
    }
    case 'syncFolder': {
      if (relink.value) {
        modal.close()
        await sync.relink(props.notebookId ?? '', value)
        await store.reload()
        return
      }
      await sync.enable(value, props.notebookId ?? '')
      modal.close()
      await store.reload()
      ui.notify('Folder sync is on.')
      return
    }
    case 'exportNote': {
      const result = await io.exportFile(value, props.noteId ?? '')
      modal.close()
      ui.notify(`Exported to ${result.file || value}.`)
      return
    }
    case 'backupSave': {
      await backup.create(value)
      modal.close()
      ui.notify(`Backup saved to ${value}`)
      return
    }
    case 'backupRestore': {
      const recovery = await backup.restore(value)
      modal.close()
      await store.reload()
      await store.showAllNotes()
      if (recovery)
        ui.warn(`Library restored. Previous library saved at ${recovery}`)
      else ui.notify('Library restored.')
      return
    }
    default: {
      const result = await io.exportTree(value, props.notebookId ?? null)
      modal.close()
      const extra = result.attachments
        ? ` Included ${result.attachments} attachments.`
        : ''
      const missing = result.missingAttachments
        ? ` ${result.missingAttachments} linked attachments were missing.`
        : ''
      const summary = `Exported ${result.count} notes to ${result.folder}.${extra}${missing}`
      if (missing) ui.warn(summary)
      else ui.notify(summary)
    }
  }
}

async function start() {
  if (busy.value) return
  busy.value = true
  failure.value = ''
  try {
    if (props.purpose === 'backupRestore' && restorePath.value) {
      await perform(restorePath.value)
      return
    }
    if (props.purpose === 'syncFolder' && relink.value) {
      await perform(relink.value.folder)
      return
    }
    const picked = await pick()
    if (!picked) {
      failure.value = 'Cancelled. No changes made.'
      return
    }
    if (props.purpose === 'backupRestore') {
      restorePath.value = picked
      return
    }
    if (props.purpose === 'syncFolder') {
      const current = (await sync.status()).find(
        (item) => item.notebookId === props.notebookId,
      )
      if (current) {
        relink.value = await sync.checkRelink(props.notebookId ?? '', picked)
        return
      }
    }
    await perform(picked)
  } catch (error) {
    failure.value = errorMessage(error)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <ModalForm
    :title="copy.title"
    :icon="copy.icon"
    :locked="busy"
    @close="modal.close()"
  >
    <p class="dialog-hint">{{ copy.hint }}</p>
    <template v-if="withDestination">
      <label>Import into notebook</label>
      <DnDropdown
        variant="field"
        label="Import into notebook"
        :value="destination"
        :items="items"
        :display-label="destinationLabel"
        search-placeholder="Search notebooks..."
        empty-label="No notebooks found"
        @change="destination = $event"
      />
    </template>
    <div v-if="relink" class="agent-link relink-summary">
      <p>From</p>
      <pre>{{ relink.previous }}</pre>
      <p>To</p>
      <pre>{{ relink.folder }}</pre>
      <p>
        <strong>{{ relink.matched }}</strong> of {{ relink.known }} linked files
        are there.
      </p>
      <p>
        Files to create: {{ relink.created }} · files to update:
        {{ relink.updated }} · notes to update: {{ relink.edited }} · new notes:
        {{ relink.imported }} · conflicts: {{ relink.conflicts }}
      </p>
      <p
        v-if="relink.known && !relink.matched"
        role="alert"
        class="danger-text"
      >
        This folder has none of the linked files. All {{ relink.created }} would
        be created in it.
      </p>
    </div>
    <p v-if="restorePath" class="dialog-hint library-status">
      {{ restorePath }}
    </p>
    <label
      v-if="importing && purpose !== 'importFolderAsNotebook'"
      class="workspace-check"
    >
      <input v-model="keepSync" type="checkbox" />
      <span>
        Keep synchronized with the source
        <small>
          Optional and off by default. Without it, the source is only read once
          and never modified.
        </small>
      </span>
    </label>
    <p v-if="failure" class="dialog-hint library-status" role="alert">
      {{ failure }}
    </p>
    <template #actions>
      <button
        type="button"
        class="primary"
        data-autofocus
        :disabled="busy"
        @click="start"
      >
        {{ copy.action }}
      </button>
    </template>
  </ModalForm>
</template>
