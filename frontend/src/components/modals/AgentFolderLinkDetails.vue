<script setup lang="ts">
import { reactive } from 'vue'
import { useLibrary } from '../../composables/useLibrary'
import type { AgentFolderLinkDetailsProps } from './AgentFolderLinkDetails.types'

defineProps<AgentFolderLinkDetailsProps>()
const library = reactive(useLibrary())
</script>

<template>
  <div v-if="link.relink" class="agent-link">
    <p>
      The folder of
      <strong>{{ library.notebookName(notebookId) }}</strong> is missing. Its
      link moves from:
    </p>
    <pre>{{ link.relink.previous }}</pre>
    <p>to:</p>
    <pre>{{ link.folder }}</pre>
    <p>
      <strong>{{ link.relink.matched }}</strong> of
      {{ link.relink.known }} linked files are there.
    </p>
    <p>
      Files to create: {{ link.relink.created }} · files to update:
      {{ link.relink.updated }} · notes to update: {{ link.relink.edited }} ·
      new notes: {{ link.relink.imported }} · conflicts:
      {{ link.relink.conflicts }}
    </p>
    <p
      v-if="link.relink.known && !link.relink.matched"
      role="alert"
      class="danger-text"
    >
      This folder has none of the linked files.
    </p>
    <template v-if="link.subfolders.length">
      <p>
        These subfolders become notebooks, also shared with connected agents:
      </p>
      <pre>{{ link.subfolders.join('\n') }}</pre>
    </template>
  </div>
  <div v-else class="agent-link">
    <p v-if="link.name">
      New notebook <strong>{{ link.name }}</strong> inside
      <strong>{{ library.notebookName(notebookId) }}</strong>, linked to:
    </p>
    <p v-else>
      Notebook <strong>{{ library.notebookName(notebookId) }}</strong>, linked
      to:
    </p>
    <pre>{{ link.folder }}</pre>
    <p>
      Markdown files to import: <strong>{{ link.files }}</strong>
      <template v-if="link.exports">
        · notes to write into the folder: <strong>{{ link.exports }}</strong>
      </template>
    </p>
    <p>
      Synchronization goes both ways: edits in Dotnote change these files, and
      edits to these files change your notes.
    </p>
    <p v-if="link.name">
      <strong>{{ link.name }}</strong> will be shared with connected agents.
      Sharing its parent still does not share the other notebooks inside it.
    </p>
    <template v-if="link.subfolders.length">
      <p>
        These subfolders become notebooks, also shared with connected agents:
      </p>
      <pre>{{ link.subfolders.join('\n') }}</pre>
    </template>
  </div>
</template>
