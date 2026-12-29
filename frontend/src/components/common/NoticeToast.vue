<script setup lang="ts">
import { onBeforeUnmount, watch } from 'vue'
import { useOpenDialogHost } from '../../composables/useOpenDialogHost'
import { useProposalNotice } from '../../composables/useProposalNotice'
import { useUiStore } from '../../stores/uiStore'
import UiIcon from './UiIcon.vue'

const ui = useUiStore()
const { host } = useOpenDialogHost()
const {
  message: proposalMessage,
  review,
  dismiss,
  hover,
  focus,
} = useProposalNotice()
let timer: ReturnType<typeof setTimeout> | undefined

function leaveFocus(event: FocusEvent) {
  const notice = event.currentTarget as HTMLElement
  if (!notice.contains(event.relatedTarget as Node | null)) focus(false)
}

watch(
  () => ui.notice,
  (message) => {
    clearTimeout(timer)
    if (message) timer = setTimeout(() => (ui.notice = ''), 4000)
  },
)
onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <Teleport :to="host ?? 'body'" :disabled="!host">
    <div
      v-if="ui.notice || ui.warnings.length || proposalMessage"
      class="notice-stack"
    >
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
      <div
        v-if="proposalMessage"
        id="proposalNotice"
        class="notice-toast notice-info proposal-notice"
        role="status"
        @mouseenter="hover(true)"
        @mouseleave="hover(false)"
        @focusin="focus(true)"
        @focusout="leaveFocus"
        @mousedown.prevent
      >
        <span>{{ proposalMessage }}</span>
        <button type="button" class="proposal-review" @click="review">
          Review
        </button>
        <button
          type="button"
          class="proposal-dismiss"
          aria-label="Dismiss proposal notice"
          @click="dismiss"
        >
          <UiIcon name="x" />
        </button>
      </div>
    </div>
  </Teleport>
</template>
