<script setup lang="ts">
import { useSettings } from '../../composables/useSettings'
import { useLibrary } from '../../composables/useLibrary'
import { useNoteList } from '../../composables/useNoteList'
import { computed, reactive } from 'vue'
import { usePreferences } from '../../composables/usePreferences'
import { noteOrders } from '../../types/library'
import type { NoteOrder } from '../../types/library'
import DnDropdown from '../common/DnDropdown.vue'
import { notebookMenuItems } from '../../utils/notebookItems'

const { commit } = usePreferences()
const library = reactive({
  ...useSettings(),
  ...useLibrary(),
  ...useNoteList(),
})

const notebooks = computed(() =>
  notebookMenuItems(library.notebooks, { root: 'Unfiled' }),
)
const orders = noteOrders.map(([value, label]) => ({ value, label }))
const home = computed(() =>
  library.notebooks.some((book) => book.id === library.defaultNotebook)
    ? (library.defaultNotebook ?? '')
    : '',
)
</script>

<template>
  <section>
    <h3>Notes</h3>
    <div class="preference-row">
      <div>
        <label>Default Notebook</label>
        <p id="notebookHint">Used when you create a note outside a notebook.</p>
      </div>
      <DnDropdown
        variant="field"
        label="Default notebook"
        :value="home"
        :items="notebooks"
        :display-label="
          notebooks.find((item) => item.value === home)?.label ?? 'Unfiled'
        "
        search-placeholder="Search notebooks..."
        empty-label="No notebooks found"
        @change="commit({ defaultNotebook: $event || null })"
      />
    </div>
    <div class="preference-row">
      <div>
        <label>Sort Notes</label>
        <p id="orderHint">Choose the default order of notes in the list.</p>
      </div>
      <DnDropdown
        variant="field"
        label="Sort notes"
        :value="library.order"
        :items="orders"
        :display-label="
          orders.find((item) => item.value === library.order)?.label ?? ''
        "
        @change="
          (value: string) =>
            commit({ order: value as NoteOrder }).then(() =>
              library.refreshVisible(),
            )
        "
      />
    </div>
  </section>
</template>
