<script setup lang="ts">
import { reactive } from 'vue'
import { useAgent } from '../../composables/useAgent'
import { useModalStore } from '../../stores/modalStore'
import ModalForm from './ModalForm.vue'

const agent = reactive(useAgent())
const modal = useModalStore()
const kindLabels = {
  status: 'Change status',
  patch: 'Edit',
  create: 'New note',
  notebook: 'New notebook',
  link: 'Link folder',
  relink: 'Move folder link',
}
</script>

<template>
  <ModalForm
    icon="agent"
    title="Agent proposals"
    :form="false"
    @close="modal.close()"
  >
    <p v-if="!agent.agent.pending.length" class="dialog-hint">
      No pending proposals.
    </p>
    <template v-else>
      <p class="dialog-hint">
        Proposals have not changed anything. Review each one before applying it.
      </p>
      <div
        v-for="entry in agent.agent.pending"
        :key="entry.id"
        class="workspace-row"
      >
        <div>
          <strong>{{ entry.title || 'Untitled note' }}</strong>
          <p class="dialog-hint">
            {{ entry.name }} · {{ kindLabels[entry.kind] }}
          </p>
        </div>
        <div class="workspace-actions">
          <button
            type="button"
            :disabled="entry.busy"
            @click="modal.open({ kind: 'agentReview', proposalId: entry.id })"
          >
            Review
          </button>
        </div>
      </div>
    </template>
  </ModalForm>
</template>
