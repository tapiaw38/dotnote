<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useCapture } from '../composables/useCapture'

const { notebook, status, loadContext, sync, close, discard } = useCapture()

const title = ref('')
const body = ref('')
const bodyInput = ref<HTMLTextAreaElement | null>(null)

watch([title, body], ([nextTitle, nextBody]) => {
  void sync(nextTitle, nextBody)
})

function onKey(event: KeyboardEvent) {
  if (
    event.key === 'Escape' ||
    (event.key === 'Enter' && (event.ctrlKey || event.metaKey))
  ) {
    event.preventDefault()
    void close()
  }
}

onMounted(async () => {
  await nextTick()
  bodyInput.value?.focus()
  await loadContext()
})
onBeforeUnmount(() => {
  void sync(title.value, body.value)
})
</script>

<template>
  <div class="capture-window" @keydown="onKey">
    <header class="capture-head title-drag">
      <strong>Quick note</strong>
      <span class="dialog-hint">{{ notebook }}</span>
      <button
        type="button"
        class="icon-button"
        aria-label="Close capture"
        @click="discard"
      >
        ×
      </button>
    </header>
    <input
      id="captureTitle"
      v-model="title"
      type="text"
      maxlength="180"
      placeholder="Title"
      aria-label="Note title"
      autocomplete="off"
    />
    <textarea
      id="captureBody"
      ref="bodyInput"
      v-model="body"
      placeholder="Write a quick note…"
      aria-label="Note body"
    ></textarea>
    <footer class="capture-foot">
      <span>{{ status }}</span>
      <button id="captureClose" type="button" class="primary" @click="close">
        Save &amp; close
      </button>
    </footer>
  </div>
</template>
