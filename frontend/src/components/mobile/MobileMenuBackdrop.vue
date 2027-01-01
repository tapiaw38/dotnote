<script setup lang="ts">
import { usePlatform } from '../../composables/usePlatform'
import type { MobileMenuBackdropEmits } from './MobileMenuBackdrop.types'

const emit = defineEmits<MobileMenuBackdropEmits>()
const { isMobile } = usePlatform()
</script>

<template>
  <div
    v-if="isMobile"
    class="mobile-menu-backdrop"
    aria-hidden="true"
    @pointerdown.stop
    @click.stop.prevent="emit('close')"
  ></div>
</template>
