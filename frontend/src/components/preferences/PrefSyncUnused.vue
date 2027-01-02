<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useCloudSync } from '../../composables/useCloudSync'
import type { UnusedImageRef, UnusedImages } from '../../types/cloudSync'
import PrefSyncUnusedItem from './PrefSyncUnusedItem.vue'
import ModalForm from '../modals/ModalForm.vue'

const sync = useCloudSync()
const list = ref<UnusedImages | null>(null)
const loading = ref(false)
const error = ref('')
const notice = ref('')
const selection = ref<UnusedImageRef[] | null>(null)
const selectedBytes = ref(0)

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}
async function load() {
  loading.value = true
  error.value = ''
  try {
    list.value = await sync.listUnusedImages()
  } catch {
    error.value = 'Could not load unused images. Try again.'
  } finally {
    loading.value = false
  }
}
function confirm() {
  if (!list.value?.items.length) return
  selection.value = list.value.items.map(({ entityId, revision }) => ({
    entityId,
    revision,
  }))
  selectedBytes.value = list.value.bytes
  notice.value = ''
}
async function remove() {
  if (!selection.value) return
  error.value = ''
  try {
    const result = await sync.deleteUnusedImages(selection.value)
    selection.value = null
    notice.value = `Deleted ${result.deleted} ${result.deleted === 1 ? 'image' : 'images'}. Skipped ${result.skipped} changed or unavailable ${result.skipped === 1 ? 'image' : 'images'}.`
    await load()
  } catch {
    error.value = 'Could not delete unused images. Try again.'
  }
}
onMounted(() => void load())
</script>

<template>
  <section class="unused-images" aria-labelledby="unused-images-heading">
    <h4 id="unused-images-heading">Unused images</h4>
    <p v-if="loading" class="dialog-hint" role="status">
      Loading unused images…
    </p>
    <p v-else-if="list && !list.count" class="dialog-hint">
      No unused images found.
    </p>
    <template v-else-if="list">
      <p class="dialog-hint">
        {{ list.count }} {{ list.count === 1 ? 'image' : 'images' }} ·
        {{ formatBytes(list.bytes) }}
      </p>
      <ul class="unused-list">
        <PrefSyncUnusedItem
          v-for="item in list.items"
          :key="item.entityId"
          :item="item"
          :size="formatBytes(item.sizeBytes)"
        />
      </ul>
    </template>
    <p v-if="error && !selection" class="error" role="alert">{{ error }}</p>
    <p v-if="notice" class="dialog-hint" role="status">{{ notice }}</p>
    <div class="dialog-actions">
      <button
        type="button"
        :disabled="sync.busy.value || loading"
        @click="load"
      >
        Refresh
      </button>
      <button
        type="button"
        class="danger"
        :disabled="sync.busy.value || loading || !list?.items.length"
        @click="confirm"
      >
        Delete unused images
      </button>
    </div>
    <ModalForm
      v-if="selection"
      title="Delete unused images?"
      :locked="sync.busy.value"
      @close="selection = null"
    >
      <p class="dialog-hint">
        This permanently deletes {{ selection.length }}
        {{ selection.length === 1 ? 'image' : 'images' }} ({{
          formatBytes(selectedBytes)
        }}) from the cloud. This can't be undone.
      </p>
      <p v-if="error" class="error" role="alert">{{ error }}</p>
      <template #actions>
        <button
          type="button"
          class="danger"
          :disabled="sync.busy.value"
          @click="remove"
        >
          Delete images
        </button>
      </template>
    </ModalForm>
  </section>
</template>

<style scoped>
.unused-images {
  margin: 1rem 0;
  min-width: 0;
}
h4 {
  color: var(--ink);
}
.unused-list {
  display: grid;
  gap: 0.5rem;
  margin: 0.5rem 0;
  padding: 0;
  list-style: none;
}
</style>
