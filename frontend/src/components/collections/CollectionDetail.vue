<script setup lang="ts">
import { reactive } from 'vue'
import { useNoteList } from '../../composables/useNoteList'
import { useLibrary } from '../../composables/useLibrary'
import { useModalStore } from '../../stores/modalStore'
import MarkdownView from '../common/MarkdownView.vue'

const store = reactive({ ...useNoteList(), ...useLibrary() })
const modal = useModalStore()
</script>

<template>
  <section
    id="collectionDetail"
    class="collection-detail"
    aria-label="Selected library item"
  >
    <div
      v-if="!store.collectionSelected && store.collection === 'templates'"
      class="template-empty-state"
    >
      <img
        src="../../assets/icons/template-empty.svg"
        alt=""
        aria-hidden="true"
      />
      <h2>
        {{
          store.search
            ? 'No matching template'
            : 'Select a template to preview it'
        }}
      </h2>
      <p>
        {{
          store.search
            ? 'Try another search or clear the filter.'
            : 'Templates are ready-made notes for common tasks — pick one from the list on the left to see its content here. Press Ctrl+N to create a new template.'
        }}
      </p>
    </div>
    <template v-else>
      <div class="collection-head">
        <h2>
          {{ store.collectionSelected?.title || 'No deleted note selected' }}
        </h2>
        <p v-if="!store.collectionSelected" class="dialog-hint">
          Deleted notes can be recovered here.
        </p>
        <template v-else-if="store.collection === 'trash'">
          <p class="dialog-hint">
            Original notebook:
            {{
              store.collectionSelected.notebookId
                ? store.notebookName(store.collectionSelected.notebookId)
                : 'All notes'
            }}
          </p>
          <div class="collection-actions workspace-actions">
            <button
              type="button"
              class="primary"
              @click="store.restoreNote(store.collectionSelected.id)"
            >
              Restore
            </button>
            <button
              type="button"
              class="danger"
              @click="
                modal.open({
                  kind: 'deleteNote',
                  noteId: store.collectionSelected.id,
                })
              "
            >
              Delete…
            </button>
          </div>
        </template>
        <template v-else-if="store.collectionSelected.template">
          <p class="dialog-hint">
            {{
              store.collectionSelected.template.custom
                ? 'Custom template'
                : 'Built-in template'
            }}
          </p>
          <div class="collection-actions workspace-actions">
            <button
              type="button"
              class="primary"
              @click="store.createNote(store.collectionSelected.template)"
            >
              Use template
            </button>
            <template v-if="store.collectionSelected.template.custom">
              <button
                type="button"
                @click="
                  modal.open({
                    kind: 'editTemplate',
                    templateId: store.collectionSelected.id,
                  })
                "
              >
                Edit template
              </button>
              <button
                type="button"
                class="danger"
                @click="
                  modal.open({
                    kind: 'removeTemplate',
                    templateId: store.collectionSelected.id,
                  })
                "
              >
                Remove…
              </button>
            </template>
          </div>
        </template>
      </div>
      <MarkdownView
        v-if="store.collectionSelected"
        class="collection-preview"
        :source="store.collectionSelected.body"
        empty="No Markdown content."
      />
    </template>
  </section>
</template>
