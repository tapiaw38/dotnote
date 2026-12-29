<script setup lang="ts">
import { usePathModal } from '../../composables/usePathModal'
import type { PathModalProps } from './PathModal.types'
import { useModalStore } from '../../stores/modalStore'
import DnDropdown from '../common/DnDropdown.vue'
import ModalForm from './ModalForm.vue'

const props = defineProps<PathModalProps>()
const modal = useModalStore()
const {
  destination,
  keepSync,
  busy,
  failure,
  restorePath,
  relink,
  copy,
  importing,
  withDestination,
  items,
  destinationLabel,
  start,
} = usePathModal(props)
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
