<script setup lang="ts">
import { useAgentReview } from '../../composables/useAgentReview'
import AgentFolderLinkDetails from './AgentFolderLinkDetails.vue'
import ModalForm from './ModalForm.vue'
import type { AgentReviewModalProps } from './AgentReviewModal.types'

const props = defineProps<AgentReviewModalProps>()
const {
  proposal,
  loading,
  status,
  applying,
  finished,
  excerpt,
  kindLabel,
  header,
  back,
  close,
  reject,
  accept,
} = useAgentReview(props.proposalId)
</script>

<template>
  <ModalForm
    icon="agent"
    title="Review agent proposal"
    :form="false"
    @close="close"
  >
    <p v-if="loading" class="dialog-hint">Loading proposal…</p>
    <p v-else-if="!proposal" class="dialog-hint">{{ status }}</p>
    <template v-else>
      <p class="dialog-hint">{{ header }}</p>
      <p class="dialog-hint">{{ kindLabel }}</p>
      <AgentFolderLinkDetails
        v-if="proposal.link"
        :link="proposal.link"
        :notebook-id="proposal.notebookId"
      />
      <div v-else-if="excerpt" class="agent-diff">
        <section>
          <h3>Before</h3>
          <pre>{{ excerpt.before || '(Empty)' }}</pre>
        </section>
        <section>
          <h3>Proposed</h3>
          <pre>{{ excerpt.after || '(Empty)' }}</pre>
        </section>
      </div>
      <div class="workspace-row">
        <div></div>
        <div class="workspace-actions">
          <button type="button" :disabled="applying" @click="back">Back</button>
          <button
            type="button"
            :disabled="applying || finished"
            @click="reject"
          >
            Reject
          </button>
          <button
            type="button"
            class="primary"
            :disabled="applying || finished"
            @click="accept"
          >
            {{
              proposal.kind === 'relink'
                ? 'Move folder link'
                : proposal.link
                  ? 'Link folder'
                  : 'Accept change'
            }}
          </button>
        </div>
      </div>
      <p class="dialog-hint" role="status">{{ status }}</p>
    </template>
  </ModalForm>
</template>
