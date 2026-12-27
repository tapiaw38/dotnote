<script setup lang="ts">
import { computed, watch } from 'vue'
import { useNotebookIcons } from '../../composables/useNotebookIcons'
import { iconBody, lucideName } from '../../utils/notebookIcons'
import UiIcon from './UiIcon.vue'
import type { NotebookIconProps } from './NotebookIcon.types'

const props = defineProps<NotebookIconProps>()
const { catalog, load } = useNotebookIcons()

const name = computed(() => lucideName(props.icon))
const body = computed(() =>
  name.value === null ? null : iconBody(catalog.value, name.value),
)

watch(
  name,
  (value) => {
    if (value !== null) void load()
  },
  { immediate: true },
)
</script>

<template>
  <svg
    v-if="body"
    class="lucide-icon"
    viewBox="0 0 24 24"
    aria-hidden="true"
    :data-lucide="name"
    v-html="body"
  ></svg>
  <span v-else-if="icon && name === null" class="book-icon">{{ icon }}</span>
  <UiIcon v-else name="notebook" />
</template>
