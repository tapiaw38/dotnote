<script setup lang="ts">
import { watch } from 'vue'
import { useOpenDialogHost } from '../../composables/useOpenDialogHost'
import { useUiStore } from '../../stores/uiStore'
import UiIcon from './UiIcon.vue'

const ui = useUiStore()
const { host } = useOpenDialogHost()
let timer: ReturnType<typeof setTimeout> | undefined

watch(
  () => ui.notice,
  (message) => {
    clearTimeout(timer)
    if (message) timer = setTimeout(() => (ui.notice = ''), 4000)
  },
)
</script>

<template>
  <Teleport :to="host ?? 'body'" :disabled="!host">
    <div v-if="ui.notice || ui.warnings.length" class="notice-stack">
      <div
        v-for="warning in ui.warnings"
        :key="warning"
        class="notice-warning"
        role="alert"
      >
        <span>{{ warning }}</span>
        <button
          type="button"
          aria-label="Dismiss warning"
          @click="ui.dismissWarning(warning)"
        >
          <UiIcon name="x" />
        </button>
      </div>
      <div
        v-if="ui.notice"
        class="notice-toast"
        :class="`notice-${ui.noticeLevel}`"
        role="status"
      >
        {{ ui.notice }}
      </div>
    </div>
  </Teleport>
</template>
