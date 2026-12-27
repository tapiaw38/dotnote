<script setup lang="ts">
import { computed } from 'vue'
import type { TextDiffProps } from './TextDiff.types'

const props = defineProps<TextDiffProps>()
const numbered = computed(
  () => props.showLineNumbers || props.sections.length > 1,
)
const labels = { added: 'Added', removed: 'Removed', same: 'Unchanged' }
</script>

<template>
  <div class="text-diff">
    <p v-if="!sections.length" class="dialog-hint">(Empty)</p>
    <section v-for="(section, sectionIndex) in sections" :key="sectionIndex">
      <h3 v-if="numbered">Line {{ section.line }}</h3>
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
