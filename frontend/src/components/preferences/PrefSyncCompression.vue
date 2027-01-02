<script setup lang="ts">
import { ref } from 'vue'
import { useCloudSync } from '../../composables/useCloudSync'
import { usePlatform } from '../../composables/usePlatform'

const sync = useCloudSync()
const { isMobile } = usePlatform()
const error = ref('')

async function change(event: Event) {
  const input = event.target as HTMLInputElement
  error.value = ''
  try {
    await sync.setImageCompression(input.checked)
  } catch {
    input.checked = sync.status.value.compressImages
    error.value = 'Could not update image compression. Try again.'
  }
}
</script>

<template>
  <div class="compression">
    <label class="preference-check">
      <input
        type="checkbox"
        :checked="sync.status.value.compressImages"
        :disabled="sync.busy.value"
        @change="change"
      />
      <span>Compress images before uploading</span>
    </label>
    <p class="dialog-hint">
      Photos are resized to 2000 px before they go to the cloud. The originals
      on this {{ isMobile ? 'device' : 'computer' }} stay unchanged. Other
      devices get the smaller copy.
    </p>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
  </div>
</template>

<style scoped>
.compression {
  margin: 1rem 0;
}
</style>
