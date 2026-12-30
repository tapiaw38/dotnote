<script setup lang="ts">
import { computed } from 'vue'
import {
  agentAgo,
  agentClientColor,
  agentClientName,
} from '../../utils/agentClients'
import type { NoteOriginLineProps } from './NoteOriginLine.types'

const props = defineProps<NoteOriginLineProps>()
const agent = computed(() => agentClientName(props.origin.client))
const elapsed = computed(() => {
  const age = agentAgo(props.origin.at, Date.now())
  return age === 'now' ? age : `${age} ago`
})
const shortCommit = computed(() => props.origin.commit.slice(0, 7))
const repository = computed(() => {
  if (props.origin.branch) {
    return shortCommit.value
      ? `${props.origin.branch} @ ${shortCommit.value}`
      : props.origin.branch
  }
  return shortCommit.value
})
const repositoryTitle = computed(() => {
  if (props.origin.branch) {
    return props.origin.commit
      ? `${props.origin.branch} @ ${props.origin.commit}`
      : props.origin.branch
  }
  return props.origin.commit
})
const label = computed(() =>
  [agent.value, props.origin.project, repositoryTitle.value, elapsed.value]
    .filter(Boolean)
    .join(' · '),
)
</script>

<template>
  <span
    class="note-origin-line"
    :title="label"
    :style="{
      '--note-origin-agent': agentClientColor(origin.client) ?? 'var(--muted)',
    }"
  >
    <span class="note-origin-agent">{{ agent }}</span>
    <span v-if="origin.project" class="note-origin-project">{{
      origin.project
    }}</span>
    <span v-if="repository" class="note-origin-repository">{{
      repository
    }}</span>
    <span class="note-origin-time">{{ elapsed }}</span>
  </span>
</template>

<style>
.note-origin-line {
  display: flex;
  align-self: stretch;
  gap: 4px;
  min-width: 0;
  overflow: hidden;
  color: var(--muted);
  font-size: 11px;
  line-height: 15px;
  white-space: nowrap;
}
.note-origin-line > span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
}
.note-origin-line > span + span::before {
  content: '·';
  margin-right: 4px;
}
.note-origin-agent {
  color: var(--note-origin-agent);
}
</style>
