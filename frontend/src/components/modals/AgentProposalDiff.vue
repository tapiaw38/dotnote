<script setup lang="ts">
import type { AgentProposalDiffProps } from './AgentProposalDiff.types'

defineProps<AgentProposalDiffProps>()
const labels = { added: 'Added', removed: 'Removed', same: 'Unchanged' }
</script>

<template>
  <div class="agent-diff">
    <p v-if="!sections.length" class="dialog-hint">(Empty)</p>
    <section v-for="section in sections" :key="section.line">
      <h3 v-if="sections.length > 1">Line {{ section.line }}</h3>
      <pre
        v-for="(block, index) in section.blocks"
        :key="index"
        :class="`agent-diff-${block.kind}`"
        :aria-label="labels[block.kind]"
        role="group"
        v-text="block.text"
      ></pre>
    </section>
  </div>
</template>
