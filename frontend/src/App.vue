<script setup lang="ts">
import { defineAsyncComponent } from 'vue'
import AppShell from './layouts/AppShell.vue'

const PlatformProbe = import.meta.env.DEV
  ? defineAsyncComponent(() => import('./views/PlatformProbeView.vue'))
  : null
const probe = import.meta.env.DEV && window.location.hash === '#probe'
</script>

<template>
  <PlatformProbe v-if="probe && PlatformProbe" />
  <AppShell v-else />
</template>
