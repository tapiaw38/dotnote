<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import DnDropdown from '../common/DnDropdown.vue'
import type {
  ListFilterMenuEmits,
  ListFilterMenuProps,
} from './ListFilterMenu.types'

const props = defineProps<ListFilterMenuProps>()
const emit = defineEmits<ListFilterMenuEmits>()

const panel = ref<HTMLElement | null>(null)
const style = ref<Record<string, string>>({})

const statusItems = computed(() => [
  { value: '', label: 'All statuses' },
  ...props.statuses.map((value) => ({ value, label: value })),
])
const tagItems = computed(() => [
  { value: '', label: 'All tags' },
  ...props.tags.map((value) => ({ value, label: value })),
])

function place() {
  const rect = props.anchor?.getBoundingClientRect()
  if (!rect) return
  style.value = {
    top: `${rect.bottom}px`,
    right: `${innerWidth - rect.right}px`,
  }
}

function outside(event: PointerEvent) {
  const target = event.target as Element
  if (target.closest('.dn-select-panel')) return
  if (!panel.value?.contains(target) && !props.anchor?.contains(target))
    emit('close')
}

onMounted(() => {
  place()
  document.addEventListener('pointerdown', outside)
})
onBeforeUnmount(() => document.removeEventListener('pointerdown', outside))
</script>

<template>
  <div
    id="listFilterMenu"
    ref="panel"
    class="list-filter-open"
    role="group"
    aria-label="Filter notes"
    :style="style"
  >
    <label>Status</label>
    <DnDropdown
      variant="field"
      label="Status"
      :value="status"
      :items="statusItems"
      :display-label="status || 'All statuses'"
      @change="emit('change', $event, tag)"
    />
    <label>Tag</label>
    <DnDropdown
      variant="field"
      label="Tag"
      :value="tag"
      :items="tagItems"
      :display-label="tag || 'All tags'"
      @change="emit('change', status, $event)"
    />
  </div>
</template>
