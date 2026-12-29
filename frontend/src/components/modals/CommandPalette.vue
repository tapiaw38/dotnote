<script setup lang="ts">
import { useCommandPaletteEntries } from '../../composables/useCommandPaletteEntries'
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useModalStore } from '../../stores/modalStore'
import NotebookIcon from '../common/NotebookIcon.vue'

const modal = useModalStore()

const dialog = ref<HTMLDialogElement | null>(null)
const input = ref<HTMLInputElement | null>(null)
const query = ref(modal.quickQuery)
const index = ref(0)
const { visible, completeGoal } = useCommandPaletteEntries(query)

watch(
  () => query.value,
  () => {
    index.value = 0
  },
)

function focusAtEnd() {
  const field = input.value
  if (!field) return
  field.focus()
  field.setSelectionRange(field.value.length, field.value.length)
}

watch(
  () => modal.quickSerial,
  () => {
    query.value = modal.quickQuery
    void nextTick(focusAtEnd)
  },
)

function choose(at: number, alternate = false) {
  const entry = visible.value[at]
  if (!entry) return
  if (alternate && entry.alternative) entry.alternative()
  else entry.open()
  void completeGoal('quick')
}

function onKeyDown(event: KeyboardEvent) {
  if (event.isComposing) return
  if (event.key === 'Enter') {
    event.preventDefault()
    choose(index.value, event.ctrlKey || event.metaKey)
  } else if (event.key === 'Escape') {
    event.preventDefault()
    modal.closeQuick()
  } else if (
    visible.value.length &&
    ['ArrowUp', 'ArrowDown'].includes(event.key)
  ) {
    event.preventDefault()
    index.value =
      (index.value +
        (event.key === 'ArrowDown' ? 1 : -1) +
        visible.value.length) %
      visible.value.length
    void nextTick(() =>
      document
        .getElementById(`quickOption${index.value}`)
        ?.scrollIntoView({ block: 'nearest' }),
    )
  }
}

onMounted(() => {
  dialog.value?.showModal()
  focusAtEnd()
})
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <Teleport to="body">
    <dialog
      id="quickDialog"
      ref="dialog"
      aria-labelledby="quickTitle"
      @cancel.prevent="modal.closeQuick()"
    >
      <h2 id="quickTitle">Search and run commands</h2>
      <input
        id="quickQuery"
        ref="input"
        v-model="query"
        type="search"
        placeholder="Search commands, notes, notebooks, tags, or…"
        aria-label="Command palette"
        aria-controls="quickResults"
        aria-expanded="true"
        role="combobox"
        autocomplete="off"
        @keydown="onKeyDown"
      />
      <div id="quickResults" role="listbox" aria-label="Search results">
        <template
          v-for="(entry, at) in visible"
          :key="`${entry.group}-${entry.kind}-${entry.label}-${at}`"
        >
          <div
            v-if="at === 0 || visible[at - 1]?.group !== entry.group"
            class="quick-group"
          >
            {{ entry.group }}
          </div>
          <div
            :id="`quickOption${at}`"
            class="quick-result"
            role="option"
            :aria-selected="at === index"
            @click="choose(at, $event.ctrlKey || $event.metaKey)"
          >
            <span>
              <span class="quick-label">
                <NotebookIcon v-if="entry.icon" :icon="entry.icon" />
                {{ entry.label }}
              </span>
              <small v-if="entry.detail" class="quick-detail">{{
                entry.detail
              }}</small>
              <small v-if="at === index && entry.altHint" class="quick-detail">
                {{ entry.altHint }}
              </small>
            </span>
            <span class="quick-kind">{{ entry.kind }}</span>
          </div>
        </template>
        <p v-if="!visible.length" class="dialog-hint">No matches.</p>
      </div>
      <p class="dialog-hint">
        Try `&gt;` commands · `#` tags · `@` headings · `[]` to-dos · `/`
        notebooks · ↑ ↓ Navigate · Enter Open · Esc Close
      </p>
    </dialog>
  </Teleport>
</template>
