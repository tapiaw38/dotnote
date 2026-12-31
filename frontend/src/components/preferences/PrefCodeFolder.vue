<script setup lang="ts">
import { computed, watch } from 'vue'
import { useCodeLinks } from '../../composables/useCodeLinks'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'

const { folders, getFolder, chooseFolder, clearFolder } = useCodeLinks()
const { notebookName } = useLibrary()
const { selectedNote } = useNoteList()

const notebookId = computed(() => selectedNote.value?.notebookId ?? '')
const current = computed(() => folders.value[notebookId.value])
const description = computed(() => {
  if (!notebookId.value)
    return 'Open a note that is in a notebook to choose its project folder.'
  const name = `“${notebookName(notebookId.value)}”`
  if (!current.value?.folder)
    return `Not chosen for ${name}. Dotnote asks for it when you open a code link.`
  if (current.value.linked) return `${name} uses its linked folder:`
  if (current.value.inherited)
    return `${name} uses the folder of a parent notebook:`
  return `Code links in ${name} open files from:`
})

watch(
  notebookId,
  (id) => {
    if (id) void getFolder(id).catch(() => undefined)
  },
  { immediate: true },
)

function choose() {
  void chooseFolder(notebookId.value).catch(() => undefined)
}

function clear() {
  void clearFolder(notebookId.value).catch(() => undefined)
}
</script>

<template>
  <div class="preference-row preference-row-wide">
    <div>
      <strong>Project folder</strong>
      <p id="codeFolderDescription">{{ description }}</p>
      <p v-if="current?.folder" id="codeFolderPath">{{ current.folder }}</p>
    </div>
    <div v-if="notebookId && !current?.linked" class="dialog-actions">
      <button
        v-if="current?.folder && !current.inherited"
        id="clearCodeFolder"
        type="button"
        @click="clear"
      >
        Clear
      </button>
      <button id="chooseCodeFolder" type="button" @click="choose">
        {{ current?.folder ? 'Change…' : 'Choose…' }}
      </button>
    </div>
  </div>
</template>

<style scoped>
#codeFolderPath {
  overflow-wrap: anywhere;
}
</style>
