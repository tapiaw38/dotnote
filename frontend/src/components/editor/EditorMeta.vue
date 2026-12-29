<script setup lang="ts">
import type { EditorMetaProps } from './EditorMeta.types'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteSave } from '../../composables/useNoteSave'
import { useFolderSync } from '../../composables/useFolderSync'
import { useCommands } from '../../composables/useCommands'
import { reactive } from 'vue'
import type { NoteStatus } from '../../types/library'
import NoteMeta from './NoteMeta.vue'
import NoteNotice from './NoteNotice.vue'

defineProps<EditorMetaProps>()
const store = reactive({ ...useLibrary(), ...useNoteSave() })
const sync = reactive(useFolderSync())
const { run } = useCommands()
</script>

<template>
  <NoteMeta
    :note="note"
    :notebooks="store.notebooks"
    :known-tags="store.tagCounts"
    :backlink-count="backlinkCount"
    @backlinks="run('backlinks')"
    @title="store.editTitle(note.id, $event)"
    @notebook="store.moveNoteKeepingItOpen(note.id, $event)"
    @status="store.setStatusOf(note.id, $event as NoteStatus)"
    @tags="store.setTags(note.id, $event)"
  />
  <NoteNotice
    v-for="file in sync.missingFiles(note.id)"
    :key="file.notebookId"
    class="note-file-missing"
  >
    The linked file “{{ file.path }}” is missing. Your changes stay in Dotnote
    and are not written.
    <template #actions>
      <button
        type="button"
        class="note-recreate-file"
        @click="sync.recreateFile(file.notebookId, note.id)"
      >
        Recreate file
      </button>
      <button
        type="button"
        class="note-skip-sync"
        @click="sync.skipNote(file.notebookId, note.id)"
      >
        Stop syncing this note
      </button>
    </template>
  </NoteNotice>
</template>
