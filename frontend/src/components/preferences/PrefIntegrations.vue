<script setup lang="ts">
import PrefAgentBridge from './PrefAgentBridge.vue'
import PrefPublishing from './PrefPublishing.vue'
import PrefLocalAPI from './PrefLocalAPI.vue'
import PrefAiProvider from './PrefAiProvider.vue'
import PrefTerminal from './PrefTerminal.vue'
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
    <hr class="ai-divider" />
    <PrefTerminal />
  </section>
</template>
