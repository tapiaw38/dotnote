<script setup lang="ts">
import PrefAgentBridge from './PrefAgentBridge.vue'
import PrefPublishing from './PrefPublishing.vue'
import PrefLocalAPI from './PrefLocalAPI.vue'
import PrefAiProvider from './PrefAiProvider.vue'
</script>

<template>
  <section>
    <PrefAiProvider />
    <hr class="ai-divider" />
    <PrefPublishing />
    <hr class="ai-divider" />
    <PrefLocalAPI />
    <hr class="ai-divider" />
    <PrefAgentBridge />
  </section>
</template>
