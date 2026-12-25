<script setup lang="ts">
import { statusColor } from '../../utils/noteDisplay'
import type { StatusMarkProps } from './StatusMark.types'

defineProps<StatusMarkProps>()
</script>

<template>
  <span
    class="status-mark"
    aria-hidden="true"
    :data-status="status"
    :style="{ '--label-color': statusColor(status) }"
  ></span>
</template>
