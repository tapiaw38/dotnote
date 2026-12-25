<script setup lang="ts">
import { computed, ref } from 'vue'
import DnMenu from './DnMenu.vue'
import type { DnDropdownEmits, DnDropdownProps } from './DnDropdown.types'

const props = withDefaults(defineProps<DnDropdownProps>(), { variant: 'menu' })
const emit = defineEmits<DnDropdownEmits>()

const trigger = ref<HTMLButtonElement | null>(null)
const measure = document.createElement('canvas').getContext('2d')
const fit = computed(() => {
  if (props.variant !== 'field' || !measure) return undefined
  measure.font = '700 14px Arial, sans-serif'
  const widest = Math.max(
    0,
    ...props.items.map((item) => measure.measureText(item.label).width),
  )
  return `${Math.ceil(widest + 32 + 24)}px`
})
const open = ref(false)
const items = computed(() =>
  props.items.map((item) => ({
    ...item,
    selected: item.value === props.value,
  })),
)

function pick(value: string) {
  open.value = false
  if (value !== props.value) emit('change', value)
  trigger.value?.focus({ preventScroll: true })
}
</script>

<template>
  <button
    ref="trigger"
    type="button"
    class="dn-select"
    :class="[`dn-select-${variant}`, { open }]"
    :style="[
      bold ? { fontWeight: 700 } : {},
      fit ? { '--dn-select-fit': fit } : {},
    ]"
    role="combobox"
    aria-haspopup="listbox"
    :aria-expanded="open"
    :aria-label="label"
    @click="open = !open"
  >
    <span class="dn-select-value">{{ displayLabel }}</span>
    <span class="dn-select-chevron" aria-hidden="true"></span>
  </button>
  <DnMenu
    v-if="open"
    :anchor="trigger"
    :items="items"
    :search-placeholder="searchPlaceholder"
    :empty-label="emptyLabel"
    :variant="variant"
    @pick="pick"
    @close="open = false"
  />
</template>
