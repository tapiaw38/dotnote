<script setup lang="ts">
import type { TextDiffProps } from './TextDiff.types'

defineProps<TextDiffProps>()
const labels = { added: 'Added', removed: 'Removed', same: 'Unchanged' }
</script>

<template>
  <div class="text-diff">
    <p v-if="!sections.length" class="dialog-hint">(Empty)</p>
    <section v-for="(section, sectionIndex) in sections" :key="sectionIndex">
      <h3>Line {{ section.line }}</h3>
      <pre
        v-for="(block, index) in section.blocks"
        :key="index"
        :class="`text-diff-${block.kind}`"
        :aria-label="labels[block.kind]"
        role="group"
        v-text="block.text"
      ></pre>
    </section>
  </div>
</template>
