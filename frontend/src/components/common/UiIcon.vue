<script setup lang="ts">
import type { UiIconProps } from './UiIcon.types'

defineProps<UiIconProps>()
</script>

<template>
  <span class="ui-icon" :data-icon="name" aria-hidden="true"></span>
</template>
