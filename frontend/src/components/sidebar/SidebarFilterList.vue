<script setup lang="ts">
import StatusMark from '../common/StatusMark.vue'
import { tagColor } from '../../utils/noteDisplay'
import { copyMenu } from '../../editor/copyLink'
import type {
  SidebarFilterListEmits,
  SidebarFilterListProps,
} from './SidebarFilterList.types'

const props = defineProps<SidebarFilterListProps>()
const emit = defineEmits<SidebarFilterListEmits>()

function menu(event: MouseEvent, value: string) {
  if (props.kind !== 'tag') return
  event.preventDefault()
  copyMenu(event.clientX, event.clientY, 'Copy tag name', value)
}
</script>

<template>
  <div :id="id" class="sidebar-filter-group">
    <button
      v-for="entry in entries"
      :key="entry.value"
      type="button"
      class="side-filter"
      :class="[`sidebar-${kind}-row`, { active: activeValue === entry.value }]"
      :title="entry.value"
      :aria-label="entry.value"
      :aria-pressed="activeValue === entry.value"
      @click="emit('select', entry.value)"
      @contextmenu="menu($event, entry.value)"
    >
      <StatusMark v-if="kind === 'status'" :status="entry.value" />
      <span
        v-else
        class="status-mark"
        aria-hidden="true"
        :style="{ '--label-color': tagColor(entry.value) }"
      ></span>
      <span class="nav-label">{{ entry.value }}</span>
      <span class="count">{{ entry.count }}</span>
    </button>
    <p v-if="!entries.length && emptyText" class="sidebar-no-results">
      {{ emptyText }}
    </p>
  </div>
</template>
