<script setup lang="ts">
import { useNoteList } from '../../composables/useNoteList'
import { useSettings } from '../../composables/useSettings'
import { useCommands } from '../../composables/useCommands'
import { computed, reactive } from 'vue'

const store = reactive(useNoteList())
const preferences = reactive(useSettings())
const { run } = useCommands()
const emptyReason = computed(() => {
  if (store.search)
    return ['No matching notes', 'Try another search or clear the filter.']
  if (store.unreadOnly)
    return [
      'You’re all caught up',
      'Notes changed by an agent appear here until you read them.',
    ]
  if (store.pinnedOnly)
    return ['No pinned notes', 'Pin a note to keep it at hand here.']
  if (store.status)
    return [
      `No ${store.status} notes`,
      'Set a status below a note’s title to track it here.',
    ]
  if (store.tag)
    return ['No notes with this tag', 'Add the tag to a note to see it here.']
  return null
})
</script>

<template>
  <div id="empty" class="note-empty-state">
    <img src="../../assets/icons/note-empty.svg" alt="" aria-hidden="true" />
    <template v-if="emptyReason">
      <h2>{{ emptyReason[0] }}</h2>
      <p>{{ emptyReason[1] }}</p>
    </template>
    <template v-else>
      <h2>No note selected</h2>
      <p>Choose a note or start writing a new one.</p>
      <div class="note-empty-actions">
        <button type="button" class="primary" @click="run('newNote')">
          New note
          <kbd v-if="preferences.shortcuts.newNote">{{
            preferences.shortcuts.newNote.keys
          }}</kbd>
        </button>
        <button type="button" @click="run('templates')">
          Use a template
          <kbd v-if="preferences.shortcuts.templates">{{
            preferences.shortcuts.templates.keys
          }}</kbd>
        </button>
      </div>
    </template>
  </div>
</template>
