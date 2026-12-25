<script setup lang="ts">
import { useBackup } from '../../composables/useBackup'
import { computed, onMounted, ref } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import { uiLocale } from '../../utils/noteDisplay'
import { errorMessage } from '../../utils/errors'

const modal = useModalStore()
const { status, watchStatus, load, chooseFolder, disable, backupNow } =
  useBackup()
const busy = ref(false)
const message = ref('')

const text = computed(() => {
  const value = status.value
  if (message.value) return message.value
  if (!value) return ''
  if (value.working) return 'Updating backup…'
  if (value.problem) return `Backup paused or unavailable: ${value.problem}`
  if (value.lastSaved) {
    return `Last backup: ${new Date(value.lastSaved).toLocaleString(uiLocale)}`
  }
  return value.enabled
    ? 'Automatic backup enabled.'
    : 'Automatic backup is off.'
})

async function act(action: () => Promise<void>, done = '') {
  if (busy.value) return
  busy.value = true
  message.value = ''
  try {
    await action()
    message.value = done
  } catch (error) {
    message.value = errorMessage(error)
  } finally {
    busy.value = false
  }
}

onMounted(async () => {
  watchStatus()
  try {
    await load()
  } catch (error) {
    message.value = errorMessage(error)
  }
})
</script>

<template>
  <section>
    <h3>Automatic backup</h3>
    <label for="backupLocation">Backup location</label>
    <div class="backup-location">
      <input
        id="backupLocation"
        type="text"
        readonly
        placeholder="No folder selected"
        :value="status?.folder ?? ''"
      />
      <button
        id="backupChoose"
        type="button"
        aria-label="Choose backup folder"
        :disabled="busy"
        @click="act(() => chooseFolder())"
      >
        …
      </button>
      <button id="backupApply" class="primary" type="button" disabled>
        Apply
      </button>
    </div>
    <p class="dialog-hint">
      Dotnote keeps an up-to-date JSON copy in a “Dotnote Backup” subfolder.
      This does not move your live library. The backup is not encrypted; choose
      a private folder.
    </p>
    <p v-if="status?.file" class="dialog-hint">{{ status.file }}</p>
    <p class="dialog-hint" role="status">{{ text }}</p>
    <div class="dialog-actions">
      <button
        v-if="status?.enabled"
        id="backupRunNow"
        type="button"
        :disabled="busy || status.working || status.paused"
        @click="act(() => backupNow())"
      >
        Back up now
      </button>
      <button
        v-if="status?.enabled"
        id="backupDisable"
        type="button"
        :disabled="busy"
        @click="
          act(
            () => disable(),
            'Automatic backup is off. Existing backups were kept.',
          )
        "
      >
        Turn off
      </button>
      <button
        type="button"
        @click="modal.open({ kind: 'path', purpose: 'backupSave' })"
      >
        Save backup…
      </button>
      <button
        id="backupRestoreFolder"
        type="button"
        @click="modal.open({ kind: 'path', purpose: 'backupRestore' })"
      >
        Restore from backup…
      </button>
    </div>
  </section>
</template>
